// Package k8s —— 最小 WebSocket 终端实现（RFC 6455）。
//
// 环境约束：本机模块缓存无 gorilla/websocket，外网代理不可用，故自实现握手与帧编解码。
// 只支持服务端需要的子集：文本帧、ping/pong、close；客户端掩码帧按规范解码。
// 终端数据经 SSH 渠道加密传输，WS 层不重复加密。
package k8s

import (
	"bufio"
	"crypto/sha1"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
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

	"gitcode.com/opic-ontology/opic-techbase/internal/api/common"
	"gitcode.com/opic-ontology/opic-techbase/internal/middleware"
	svc "gitcode.com/opic-ontology/opic-techbase/internal/service/k8s"
)

const wsGUID = "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"

// WSQueryToken 把 ?token= 注入 Authorization，使浏览器原生 WebSocket 能复用既有登录校验。
func WSQueryToken() gin.HandlerFunc {
	return func(c *gin.Context) {
		if token := strings.TrimSpace(c.Query("token")); token != "" && c.GetHeader("Authorization") == "" {
			c.Request.Header.Set("Authorization", "Bearer "+token)
		}
		c.Next()
	}
}

type wsConn struct {
	raw net.Conn
	rw  *bufio.ReadWriter
	mu  sync.Mutex // 多个 goroutine 同时写帧时必须串行，否则帧头与载荷交错
}

func upgradeWebSocket(w http.ResponseWriter, r *http.Request) (*wsConn, error) {
	if !strings.EqualFold(r.Header.Get("Upgrade"), "websocket") ||
		!strings.Contains(strings.ToLower(r.Header.Get("Connection")), "upgrade") {
		return nil, errors.New("不是 WebSocket 升级请求")
	}
	key := strings.TrimSpace(r.Header.Get("Sec-WebSocket-Key"))
	if key == "" {
		return nil, errors.New("缺少 Sec-WebSocket-Key")
	}
	hijacker, ok := w.(http.Hijacker)
	if !ok {
		return nil, errors.New("当前响应器不支持连接劫持")
	}
	conn, rw, err := hijacker.Hijack()
	if err != nil {
		return nil, err
	}
	sum := sha1.Sum([]byte(key + wsGUID))
	accept := base64.StdEncoding.EncodeToString(sum[:])
	_, err = fmt.Fprintf(rw, "HTTP/1.1 101 Switching Protocols\r\n"+
		"Upgrade: websocket\r\nConnection: Upgrade\r\n"+
		"Sec-WebSocket-Accept: %s\r\n\r\n", accept)
	if err != nil {
		_ = conn.Close()
		return nil, err
	}
	if err := rw.Flush(); err != nil {
		_ = conn.Close()
		return nil, err
	}
	return &wsConn{raw: conn, rw: rw}, nil
}

// readFrame 读一帧。终端输入是单帧文本；分片帧在此实现里按单帧处理（浏览器终端不会分片）。
func (ws *wsConn) readFrame() (byte, []byte, error) {
	header := make([]byte, 2)
	if _, err := io.ReadFull(ws.rw, header); err != nil {
		return 0, nil, err
	}
	opcode := header[0] & 0x0f
	masked := header[1]&0x80 != 0
	length := uint64(header[1] & 0x7f)
	switch length {
	case 126:
		var ext [2]byte
		if _, err := io.ReadFull(ws.rw, ext[:]); err != nil {
			return 0, nil, err
		}
		length = uint64(binary.BigEndian.Uint16(ext[:]))
	case 127:
		var ext [8]byte
		if _, err := io.ReadFull(ws.rw, ext[:]); err != nil {
			return 0, nil, err
		}
		length = binary.BigEndian.Uint64(ext[:])
	}
	if length > 1<<20 {
		return 0, nil, errors.New("WebSocket 帧过大")
	}
	var mask [4]byte
	if masked {
		if _, err := io.ReadFull(ws.rw, mask[:]); err != nil {
			return 0, nil, err
		}
	}
	payload := make([]byte, length)
	if _, err := io.ReadFull(ws.rw, payload); err != nil {
		return 0, nil, err
	}
	if masked {
		for i := range payload {
			payload[i] ^= mask[i%4]
		}
	}
	return opcode, payload, nil
}

// writeFrame 发送一帧；服务端帧不打掩码（RFC 6455 强制要求）。
func (ws *wsConn) writeFrame(opcode byte, payload []byte) error {
	frame := make([]byte, 0, len(payload)+10)
	frame = append(frame, 0x80|opcode)
	switch {
	case len(payload) < 126:
		frame = append(frame, byte(len(payload)))
	case len(payload) < 1<<16:
		frame = append(frame, 126, byte(len(payload)>>8), byte(len(payload)))
	default:
		var ext [8]byte
		binary.BigEndian.PutUint64(ext[:], uint64(len(payload)))
		frame = append(frame, 127)
		frame = append(frame, ext[:]...)
	}
	frame = append(frame, payload...)
	ws.mu.Lock()
	defer ws.mu.Unlock()
	_, err := ws.rw.Write(frame)
	if err == nil {
		err = ws.rw.Flush()
	}
	return err
}

// writeTerminal 把终端字节流以二进制帧发给浏览器。
// 不用文本帧：PTY 可能输出任意字节（非 UTF-8 locale 的目录名、二进制文件内容），
// 文本帧会被浏览器按 UTF-8 解码并替换非法字节，终端画面就会错乱。
func (ws *wsConn) writeTerminal(text string) error {
	return ws.writeFrame(0x2, []byte(text))
}

// MachineSSH GET /api/v1/machines/servers/:id/ssh?token=<jwt>
// 浏览器原生 WebSocket 不能设置 Authorization 头，故由 WSQueryToken 把 token 转成头。
func MachineSSH(c *gin.Context) {
	id := common.PathID(c, "id")
	// 首屏 PTY 尺寸由前端按 xterm 容器测量后带入；连上后还会再同步一次。
	cols, _ := strconv.Atoi(strings.TrimSpace(c.Query("cols")))
	rows, _ := strconv.Atoi(strings.TrimSpace(c.Query("rows")))
	if cols <= 0 || cols > 500 {
		cols = 120
	}
	if rows <= 0 || rows > 200 {
		rows = 40
	}
	host, port, user, password, err := svc.SSHCredentialsForMachine(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	ws, err := upgradeWebSocket(c.Writer, c.Request)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	defer ws.raw.Close()

	if password == "" {
		_ = ws.writeTerminal("\r\n[提示] 该机器未托管 SSH 密码，终端不可用。请先在机器台账登记密码。\r\n")
	}
	cfg := &ssh.ClientConfig{
		User: user, Auth: []ssh.AuthMethod{ssh.Password(password)},
		HostKeyCallback: ssh.InsecureIgnoreHostKey(), Timeout: 10 * time.Second,
	}
	client, err := ssh.Dial("tcp", net.JoinHostPort(host, fmt.Sprint(port)), cfg)
	if err != nil {
		_ = ws.writeTerminal("\r\n[连接失败] " + err.Error() + "\r\n")
		return
	}
	defer client.Close()
	session, err := client.NewSession()
	if err != nil {
		_ = ws.writeTerminal("\r\n[会话失败] " + err.Error() + "\r\n")
		return
	}
	defer session.Close()
	modes := ssh.TerminalModes{ssh.ECHO: 1, ssh.TTY_OP_ISPEED: 14400, ssh.TTY_OP_OSPEED: 14400}
	if err := session.RequestPty("xterm-256color", rows, cols, modes); err != nil {
		_ = ws.writeTerminal("\r\n[PTY 失败] " + err.Error() + "\r\n")
		return
	}
	stdin, err := session.StdinPipe()
	if err != nil {
		return
	}
	stdout, err := session.StdoutPipe()
	if err != nil {
		return
	}
	stderr, err := session.StderrPipe()
	if err != nil {
		return
	}
	if err := session.Shell(); err != nil {
		_ = ws.writeTerminal("\r\n[Shell 失败] " + err.Error() + "\r\n")
		return
	}
	_ = ws.writeTerminal(fmt.Sprintf("\r\n已连接 %s@%s:%d，输入 exit 退出。\r\n", user, host, port))

	var once sync.Once
	closeAll := func() {
		once.Do(func() {
			_ = stdin.Close()
			_ = ws.writeFrame(0x8, []byte{})
		})
	}
	go func() {
		buffer := make([]byte, 4096)
		for {
			n, err := stdout.Read(buffer)
			if n > 0 {
				if writeErr := ws.writeTerminal(string(buffer[:n])); writeErr != nil {
					closeAll()
					return
				}
			}
			if err != nil {
				closeAll()
				return
			}
		}
	}()
	go func() {
		buffer := make([]byte, 4096)
		for {
			n, err := stderr.Read(buffer)
			if n > 0 {
				if writeErr := ws.writeTerminal(string(buffer[:n])); writeErr != nil {
					closeAll()
					return
				}
			}
			if err != nil {
				closeAll()
				return
			}
		}
	}()
	for {
		opcode, payload, err := ws.readFrame()
		if err != nil {
			closeAll()
			return
		}
		switch opcode {
		case 0x1, 0x2:
			if len(payload) == 0 {
				continue
			}
			// 浏览器 xterm 上报的 resize 控制消息（{"cols":N,"rows":M}）转成 SIGWINCH；
			// 其余字节一律原样写入 PTY，不做本地回显或按键「翻译」。
			if payload[0] == '{' {
				var ctl struct {
					Type string `json:"type"`
					Cols int    `json:"cols"`
					Rows int    `json:"rows"`
				}
				if json.Unmarshal(payload, &ctl) == nil && ctl.Type == "resize" && ctl.Cols > 0 && ctl.Rows > 0 {
					_ = session.WindowChange(ctl.Rows, ctl.Cols)
					continue
				}
			}
			if _, err := stdin.Write(payload); err != nil {
				closeAll()
				return
			}
		case 0x8:
			closeAll()
			return
		case 0x9:
			_ = ws.writeFrame(0xa, payload)
		}
	}
}

// RegisterTerminalRoutes 单独注册，避免把 WS 路由混进普通 authed 组。
func RegisterTerminalRoutes(v1 *gin.RouterGroup) {
	v1.GET("/machines/servers/:id/ssh", WSQueryToken(), middleware.LoginRequired(), MachineSSH)
	// 浏览器原生 WebSocket 不能设置 Authorization 头，必须走 WSQueryToken 注入。
	v1.GET("/k8s/pods/exec", WSQueryToken(), middleware.LoginRequired(), PodExec)
}

// PodExecPreflight 在进入容器弹窗确认前调用，避免浏览器 WebSocket 握手失败后
// 只能看到笼统的 400。改用 kubeconfig 直连后，前置条件仅为集群启用且凭据有效，
// 不再要求机器台账节点托管 SSH 密码。
func PodExecPreflight(c *gin.Context) {
	clusterID, _ := strconv.ParseInt(strings.TrimSpace(c.Query("cluster")), 10, 64)
	if err := svc.ExecPreflight(clusterID); err != nil {
		common.OKJSON(c, map[string]any{"available": false, "reason": err.Error()}, "")
		return
	}
	common.OKJSON(c, map[string]any{"available": true, "reason": ""}, "")
}

// PodExec GET /api/v1/k8s/pods/exec?cluster=&namespace=&pod=&container=&token=
// 与参照站一致：用集群 kubeconfig 直连 API Server 的 exec 子资源（WebSocket
// v4.channel.k8s.io），把 K8s 的 stdin/stdout/stderr/status 通道桥接到浏览器 WS。
// 不再经 SSH 跳板，因此不依赖机器台账是否托管 SSH 密码。
func PodExec(c *gin.Context) {
	clusterID, _ := strconv.ParseInt(strings.TrimSpace(c.Query("cluster")), 10, 64)
	namespace := strings.TrimSpace(c.Query("namespace"))
	pod := strings.TrimSpace(c.Query("pod"))
	container := strings.TrimSpace(c.Query("container"))
	if clusterID <= 0 || namespace == "" || pod == "" ||
		strings.ContainsAny(namespace, "/?'\"") || strings.ContainsAny(pod, "/?'\"") {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请指定合法的 cluster / namespace / pod"})
		return
	}
	if strings.ContainsAny(container, "/?'\"") {
		c.JSON(http.StatusBadRequest, gin.H{"error": "container 参数包含非法字符"})
		return
	}
	// 先直连 exec 子资源，握手成功后才升级浏览器 WS：失败时可用普通 JSON 返回具体原因。
	exec, err := svc.DialPodExec(clusterID, namespace, pod, container)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	defer exec.Close()

	ws, err := upgradeWebSocket(c.Writer, c.Request)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	defer ws.raw.Close()

	_ = ws.writeTerminal(fmt.Sprintf("\r\n已进入 %s/%s，输入 exit 退出。\r\n", namespace, pod))

	var once sync.Once
	closeAll := func() {
		once.Do(func() {
			exec.SendClose()
			_ = exec.Close()
			_ = ws.writeFrame(0x8, nil)
		})
	}
	// K8s exec → 浏览器：把 stdout/stderr 通道写成终端文本帧；status 通道判定正常/异常结束。
	go func() {
		for {
			msg, err := exec.ReadMessage()
			if err != nil {
				if err != io.EOF && !strings.Contains(err.Error(), "closed") {
					_ = ws.writeTerminal("\r\n[Pod 连接断开] " + err.Error() + "\r\n")
				}
				closeAll()
				return
			}
			switch msg.Channel {
			case svc.ChanStdout, svc.ChanStderr:
				if len(msg.Payload) > 0 && ws.writeTerminal(string(msg.Payload)) != nil {
					closeAll()
					return
				}
			case svc.ChanStatus:
				if svc.StatusIsSuccess(msg.Payload) {
					_ = ws.writeTerminal("\r\n[会话已结束]\r\n")
				} else {
					_ = ws.writeTerminal("\r\n[Pod exec 失败] " + svc.StatusMessage(msg.Payload) + "\r\n")
				}
				closeAll()
				return
			}
		}
	}()
	// 浏览器 → K8s exec：文本帧写入 stdin；JSON 控制消息（xterm 尺寸）转 resize。
	for {
		opcode, payload, err := ws.readFrame()
		if err != nil {
			closeAll()
			return
		}
		switch opcode {
		case 0x1, 0x2:
			if len(payload) == 0 {
				continue
			}
			if payload[0] == '{' {
				var ctl struct {
					Type string `json:"type"`
					Cols int    `json:"cols"`
					Rows int    `json:"rows"`
				}
				if json.Unmarshal(payload, &ctl) == nil && ctl.Type == "resize" && ctl.Cols > 0 && ctl.Rows > 0 {
					_ = exec.SendResize(ctl.Cols, ctl.Rows)
					continue
				}
			}
			if err := exec.SendStdin(payload); err != nil {
				closeAll()
				return
			}
		case 0x8:
			closeAll()
			return
		case 0x9:
			_ = ws.writeFrame(0xa, payload)
		}
	}
}
