package bastion

// 真实 SSH 协议网关（E002 收口）。
// 前端契约：
//   POST /portal/sessions {assetId} -> ExportSession（参照 v3.10.3 语料 session_create.json）
//   GET  /portal/sessions/:id       -> ExportSession
//   WS   /access/terminal?sessionId=&cols=&rows=
//        消息格式 "<type><content>"（frontend/bastion/src/pages/access/Terminal.ts）：
//        1=终端数据 2=resize "cols,rows" 6=base64 二进制 9=ping 0=服务端错误
// 认证沿用 /api/bastion 的 Cookie/Bearer 会话（Dispatch 已统一守卫）。
// 不引入第三方 WebSocket 依赖：RFC6455 服务端帧用标准库实现，避免生产镜像构建期
// 新增模块下载；SSH 客户端用项目已有的 golang.org/x/crypto/ssh。

import (
	"bufio"
	"crypto/sha1"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/ssh"

	"gitcode.com/opic-ontology/opic-techbase/internal/store"
)

const wsMagic = "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"

func str(v any) string {
	switch x := v.(type) {
	case string:
		return x
	case nil:
		return ""
	case json.Number:
		return x.String()
	case float64:
		return strconv.FormatInt(int64(x), 10)
	case int64:
		return strconv.FormatInt(x, 10)
	case int:
		return strconv.Itoa(x)
	default:
		return fmt.Sprint(x)
	}
}

func intOf(v any, fallback int) int {
	switch x := v.(type) {
	case int:
		return x
	case int64:
		return int(x)
	case float64:
		return int(x)
	case string:
		if n, err := strconv.Atoi(x); err == nil {
			return n
		}
	}
	return fallback
}

// exportSession 形状来自官方实例 POST /portal/sessions 与 GET /portal/sessions/:id
// 的真实响应（corpus-bastion/reference-v3.10.3/session_create.json）。
func exportSession(id string, asset, sess map[string]any) map[string]any {
	attrs := asset["attrs"]
	if attrs == nil {
		attrs = map[string]any{}
	}
	return map[string]any{
		"id":         id,
		"protocol":   str(asset["protocol"]),
		"accessMode": "terminal",
		"assetName":  str(asset["name"]),
		"strategy": map[string]any{
			"upload": true, "download": true, "delete": true, "edit": true,
			"copy": true, "paste": true, "rename": true, "createDir": true, "createFile": true,
		},
		"watermark":  map[string]any{"enabled": false, "content": []any{}, "color": "", "size": 1},
		"readonly":   false,
		"idle":       -1,
		"fileSystem": true,
		"width":      0,
		"height":     0,
		"attrs":      attrs,
		"url":        "",
	}
}

// sessionRow 把会话写进真实表 bastion.session（49 列），供 WebSocket 关联资产与审计。
func sessionRow(id string, asset, sess map[string]any) map[string]any {
	now := time.Now().UnixMilli()
	if sess == nil {
		sess = map[string]any{}
	}
	return map[string]any{
		"id":             id,
		"assetId":        str(asset["id"]),
		"assetName":      str(asset["name"]),
		"userId":         "admin",
		"userAccount":    sessionUserOf(sess),
		"clientIp":       str(sess["clientIp"]),
		"protocol":       str(asset["protocol"]),
		"accessMode":     "terminal",
		"ip":             str(asset["ip"]),
		"port":           intOf(asset["port"], 22),
		"username":       str(asset["username"]),
		"password":       str(asset["password"]),
		"privateKey":     str(asset["privateKey"]),
		"passphrase":     str(asset["passphrase"]),
		"usePrivateKey":  str(asset["privateKey"]) != "",
		"attrs":          asset["attrs"],
		"status":         "connected",
		"connectedAt":    now,
		"fileSystem":     true,
		"connectionMode": "direct",
	}
}

func sessionUserOf(sess map[string]any) string {
	if v := str(sess["userAccount"]); v != "" {
		return v
	}
	return "admin"
}

func handleCreateSession(c *gin.Context) {
	b := body(c)
	assetID := str(b["assetId"])
	if assetID == "" {
		fail(c, http.StatusBadRequest, 10000, "assetId 必填")
		return
	}
	asset, found := getEntity("admin/assets", assetID)
	if !found {
		fail(c, http.StatusNotFound, 10000, "")
		return
	}
	if p := strings.ToLower(str(asset["protocol"])); p != "ssh" && p != "telnet" {
		fail(c, http.StatusBadRequest, 10017, "仅 SSH/Telnet 资产走终端通道")
		return
	}
	id := "SN_" + randomToken(16)
	row := sessionRow(id, asset, map[string]any{"clientIp": c.ClientIP(), "userAccount": sessionUser(c)})
	upsertEntity("admin/sessions", id, row)
	created(c, exportSession(id, asset, row))
}

func handleGetSessionByPath(c *gin.Context) {
	id := strings.TrimPrefix(c.Param("path"), "/portal/sessions/")
	id = strings.Trim(id, "/")
	if id == "" || strings.Contains(id, "/") {
		fail(c, http.StatusNotFound, 40400, "端点未在参照契约中注册")
		return
	}
	sess, found := getEntity("admin/sessions", id)
	if !found {
		fail(c, http.StatusNotFound, 10000, "")
		return
	}
	asset, _ := getEntity("admin/assets", str(sess["assetId"]))
	if asset == nil {
		asset = map[string]any{}
	}
	ok(c, exportSession(id, asset, sess))
}

// ---- RFC6455 最小服务端实现（文本帧 / ping / pong / close，支持分片与扩展长度） ----

type wsConn struct {
	conn   net.Conn
	r      *bufio.Reader
	w      *bufio.Writer
	mu     sync.Mutex
	closed bool
}

func wsAccept(r *http.Request) (string, error) {
	key := r.Header.Get("Sec-WebSocket-Key")
	if key == "" || !strings.EqualFold(r.Header.Get("Upgrade"), "websocket") {
		return "", fmt.Errorf("not a websocket handshake")
	}
	h := sha1.Sum([]byte(key + wsMagic))
	return base64.StdEncoding.EncodeToString(h[:]), nil
}

func newWSConn(c *gin.Context) (*wsConn, error) {
	accept, err := wsAccept(c.Request)
	if err != nil {
		return nil, err
	}
	ctl := http.NewResponseController(c.Writer)
	conn, buf, err := ctl.Hijack()
	if err != nil {
		return nil, err
	}
	_, err = buf.Writer.WriteString("HTTP/1.1 101 Switching Protocols\r\n" +
		"Upgrade: websocket\r\nConnection: Upgrade\r\n" +
		"Sec-WebSocket-Accept: " + accept + "\r\n\r\n")
	if err != nil {
		conn.Close()
		return nil, err
	}
	if err = buf.Writer.Flush(); err != nil {
		conn.Close()
		return nil, err
	}
	return &wsConn{conn: conn, r: buf.Reader, w: buf.Writer}, nil
}

func (ws *wsConn) writeFrame(opcode byte, payload []byte) error {
	ws.mu.Lock()
	defer ws.mu.Unlock()
	if ws.closed {
		return io.ErrClosedPipe
	}
	head := []byte{0x80 | opcode}
	n := len(payload)
	switch {
	case n < 126:
		head = append(head, byte(n))
	case n < 65536:
		head = append(head, 126, byte(n>>8), byte(n))
	default:
		b := make([]byte, 8)
		binary.BigEndian.PutUint64(b, uint64(n))
		head = append(head, 127)
		head = append(head, b...)
	}
	if _, err := ws.w.Write(head); err != nil {
		return err
	}
	if _, err := ws.w.Write(payload); err != nil {
		return err
	}
	return ws.w.Flush()
}

func (ws *wsConn) text(s string) error { return ws.writeFrame(1, []byte(s)) }

// readFrame 返回一条完整文本消息（自动拼接分片）。
func (ws *wsConn) readFrame() (byte, []byte, error) {
	var assembled []byte
	var firstOp byte
	for {
		h := make([]byte, 2)
		if _, err := io.ReadFull(ws.r, h); err != nil {
			return 0, nil, err
		}
		fin := h[0]&0x80 != 0
		op := h[0] & 0x0f
		masked := h[1]&0x80 != 0
		n := uint64(h[1] & 0x7f)
		switch n {
		case 126:
			ext := make([]byte, 2)
			if _, err := io.ReadFull(ws.r, ext); err != nil {
				return 0, nil, err
			}
			n = uint64(binary.BigEndian.Uint16(ext))
		case 127:
			ext := make([]byte, 8)
			if _, err := io.ReadFull(ws.r, ext); err != nil {
				return 0, nil, err
			}
			n = binary.BigEndian.Uint64(ext)
		}
		var mask []byte
		if masked {
			mask = make([]byte, 4)
			if _, err := io.ReadFull(ws.r, mask); err != nil {
				return 0, nil, err
			}
		}
		if n > 8<<20 {
			return 0, nil, fmt.Errorf("websocket frame too large: %d", n)
		}
		payload := make([]byte, n)
		if _, err := io.ReadFull(ws.r, payload); err != nil {
			return 0, nil, err
		}
		if masked {
			for i := range payload {
				payload[i] ^= mask[i%4]
			}
		}
		if op == 8 {
			return 8, payload, nil
		}
		if op == 9 { // ping -> pong
			_ = ws.writeFrame(10, payload)
			continue
		}
		if op == 10 {
			continue
		}
		if firstOp == 0 {
			firstOp = op
		}
		assembled = append(assembled, payload...)
		if fin {
			return firstOp, assembled, nil
		}
	}
}

func (ws *wsConn) close() {
	ws.mu.Lock()
	if ws.closed {
		ws.mu.Unlock()
		return
	}
	ws.closed = true
	// 直接写 close 帧，不复用 writeFrame（后者会再次加锁）。
	_, _ = ws.w.Write([]byte{0x88, 0x02, 0x03, 0xE8})
	_ = ws.w.Flush()
	ws.mu.Unlock()
	_ = ws.conn.Close()
}

// ---- SSH 会话桥接 ----

func dialSSH(asset map[string]any) (*ssh.Client, *ssh.Session, error) {
	host := str(asset["ip"])
	port := intOf(asset["port"], 22)
	if host == "" {
		return nil, nil, fmt.Errorf("资产缺少 IP 地址")
	}
	user := str(asset["username"])
	if user == "" {
		user = "root"
	}
	authMethods := make([]ssh.AuthMethod, 0, 2)
	if pk := str(asset["privateKey"]); pk != "" {
		signer, err := ssh.ParsePrivateKey([]byte(pk))
		if err != nil {
			return nil, nil, fmt.Errorf("私钥解析失败: %w", err)
		}
		authMethods = append(authMethods, ssh.PublicKeys(signer))
	}
	if pw := str(asset["password"]); pw != "" && pw != "******" {
		authMethods = append(authMethods, ssh.Password(pw))
	}
	if len(authMethods) == 0 {
		return nil, nil, fmt.Errorf("资产没有可用凭据（密码或私钥）")
	}
	cfg := &ssh.ClientConfig{
		User: user,
		Auth: authMethods,
		// 内网受控目标机；生产接入公网资产时应改为 known_hosts 校验（台账登记）。
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
		Timeout:         10 * time.Second,
	}
	client, err := ssh.Dial("tcp", net.JoinHostPort(host, strconv.Itoa(port)), cfg)
	if err != nil {
		return nil, nil, fmt.Errorf("连接 %s:%d 失败: %w", host, port, err)
	}
	sess, err := client.NewSession()
	if err != nil {
		client.Close()
		return nil, nil, err
	}
	return client, sess, nil
}

func handleTerminalWS(c *gin.Context) {
	sessionID := c.Query("sessionId")
	if sessionID == "" {
		fail(c, http.StatusBadRequest, 10000, "sessionId 必填")
		return
	}
	sess, found := getEntity("admin/sessions", sessionID)
	if !found {
		fail(c, http.StatusNotFound, 10000, "")
		return
	}
	asset, found := getEntity("admin/assets", str(sess["assetId"]))
	if !found {
		fail(c, http.StatusNotFound, 10000, "会话关联资产不存在")
		return
	}
	cols := intOf(c.Query("cols"), 80)
	rows := intOf(c.Query("rows"), 24)
	if cols < 1 || cols > 500 {
		cols = 80
	}
	if rows < 1 || rows > 200 {
		rows = 24
	}

	ws, err := newWSConn(c)
	if err != nil {
		return
	}
	defer ws.close()

	client, sshSess, err := dialSSH(asset)
	if err != nil {
		_ = ws.text("0" + err.Error() + "\r\n")
		return
	}
	defer client.Close()
	defer sshSess.Close()

	modes := ssh.TerminalModes{
		ssh.ECHO: 1, ssh.TTY_OP_ISPEED: 14400, ssh.TTY_OP_OSPEED: 14400,
	}
	if err := sshSess.RequestPty("xterm-256color", rows, cols, modes); err != nil {
		_ = ws.text("0申请 PTY 失败: " + err.Error() + "\r\n")
		return
	}
	stdin, err := sshSess.StdinPipe()
	if err != nil {
		_ = ws.text("0建立输入通道失败: " + err.Error() + "\r\n")
		return
	}
	stdout, err := sshSess.StdoutPipe()
	if err != nil {
		_ = ws.text("0建立输出通道失败: " + err.Error() + "\r\n")
		return
	}
	if err := sshSess.Shell(); err != nil {
		_ = ws.text("0启动 Shell 失败: " + err.Error() + "\r\n")
		return
	}

	done := make(chan struct{})
	go func() {
		buf := make([]byte, 8192)
		for {
			n, err := stdout.Read(buf)
			if n > 0 {
				if ws.text("1"+string(buf[:n])) != nil {
					break
				}
			}
			if err != nil {
				break
			}
		}
		close(done)
	}()

	go func() {
		<-done
		ws.close()
	}()

	for {
		_, payload, err := ws.readFrame()
		if err != nil {
			break
		}
		msg := string(payload)
		if msg == "" {
			continue
		}
		content := msg[1:]
		switch msg[0] {
		case '1': // 终端输入
			_, _ = io.WriteString(stdin, content)
		case '6': // base64 二进制输入（zmodem 等）
			if b, err := base64.StdEncoding.DecodeString(content); err == nil {
				_, _ = stdin.Write(b)
			}
		case '2': // "cols,rows"
			parts := strings.Split(content, ",")
			if len(parts) == 2 {
				w, h := intOf(parts[0], 0), intOf(parts[1], 0)
				if w > 0 && h > 0 {
					_ = sshSess.WindowChange(h, w)
				}
			}
		case '9': // ping 回显，前端据此计算 RTT
			_ = ws.text("9" + content)
		case '0', '3', '4', '7', '8':
			// 控制/认证类消息：当前网关不提供交互式二次认证，忽略不影响终端主链路。
		}
	}
	_ = stdin.Close()
	markSessionDisconnected(sessionID)
}

func markSessionDisconnected(id string) {
	if !useDB() {
		return
	}
	_, _ = store.Exec(nil, "UPDATE bastion.session SET status='disconnected', disconnected_at=$1 WHERE id=$2",
		time.Now().UnixMilli(), id)
}
