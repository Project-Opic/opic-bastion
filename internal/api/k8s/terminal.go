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

func (ws *wsConn) writeText(text string) error {
	return ws.writeFrame(0x1, []byte(text))
}

// MachineSSH GET /api/v1/machines/servers/:id/ssh?token=<jwt>
// 浏览器原生 WebSocket 不能设置 Authorization 头，故由 WSQueryToken 把 token 转成头。
func MachineSSH(c *gin.Context) {
	id := common.PathID(c, "id")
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
		_ = ws.writeText("\r\n[提示] 该机器未托管 SSH 密码，终端不可用。请先在机器台账登记密码。\r\n")
	}
	cfg := &ssh.ClientConfig{
		User: user, Auth: []ssh.AuthMethod{ssh.Password(password)},
		HostKeyCallback: ssh.InsecureIgnoreHostKey(), Timeout: 10 * time.Second,
	}
	client, err := ssh.Dial("tcp", net.JoinHostPort(host, fmt.Sprint(port)), cfg)
	if err != nil {
		_ = ws.writeText("\r\n[连接失败] " + err.Error() + "\r\n")
		return
	}
	defer client.Close()
	session, err := client.NewSession()
	if err != nil {
		_ = ws.writeText("\r\n[会话失败] " + err.Error() + "\r\n")
		return
	}
	defer session.Close()
	modes := ssh.TerminalModes{ssh.ECHO: 1, ssh.TTY_OP_ISPEED: 14400, ssh.TTY_OP_OSPEED: 14400}
	if err := session.RequestPty("xterm-256color", 40, 120, modes); err != nil {
		_ = ws.writeText("\r\n[PTY 失败] " + err.Error() + "\r\n")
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
		_ = ws.writeText("\r\n[Shell 失败] " + err.Error() + "\r\n")
		return
	}
	_ = ws.writeText(fmt.Sprintf("\r\n已连接 %s@%s:%d，输入 exit 退出。\r\n", user, host, port))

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
				if writeErr := ws.writeText(string(buffer[:n])); writeErr != nil {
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
				if writeErr := ws.writeText(string(buffer[:n])); writeErr != nil {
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
// 只能看到笼统的 400；返回节点/密码是否具备及不可用的具体原因。
func PodExecPreflight(c *gin.Context) {
	clusterID, _ := strconv.ParseInt(strings.TrimSpace(c.Query("cluster")), 10, 64)
	_, _, _, _, err := svc.PodExecTarget(clusterID)
	if err != nil {
		common.OKJSON(c, map[string]any{"available": false, "reason": err.Error()}, "")
		return
	}
	common.OKJSON(c, map[string]any{"available": true, "reason": ""}, "")
}

// PodExec GET /api/v1/k8s/pods/exec?cluster=&namespace=&pod=&container=&token=
// 与上游 WebSocket exec 的区别见 04-k8s-parity.md P07：本机无 SPDY 客户端，
// 改为在集群节点上执行 kubectl exec，再把 SSH 流桥接到 WebSocket。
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
	host, port, user, password, err := svc.PodExecTarget(clusterID)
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

	parts := []string{"kubectl", "-n", namespace, "exec", "-it", pod}
	if container != "" {
		parts = append(parts, "-c", container)
	}
	parts = append(parts, "--", "sh")
	command := strings.Join(parts, " ")
	cfg := &ssh.ClientConfig{
		User: user, Auth: []ssh.AuthMethod{ssh.Password(password)},
		HostKeyCallback: ssh.InsecureIgnoreHostKey(), Timeout: 10 * time.Second,
	}
	client, err := ssh.Dial("tcp", net.JoinHostPort(host, fmt.Sprint(port)), cfg)
	if err != nil {
		_ = ws.writeText("\r\n[连接节点失败] " + err.Error() + "\r\n")
		return
	}
	defer client.Close()
	session, err := client.NewSession()
	if err != nil {
		_ = ws.writeText("\r\n[会话失败] " + err.Error() + "\r\n")
		return
	}
	defer session.Close()
	modes := ssh.TerminalModes{ssh.ECHO: 1, ssh.TTY_OP_ISPEED: 14400, ssh.TTY_OP_OSPEED: 14400}
	if err := session.RequestPty("xterm-256color", 40, 120, modes); err != nil {
		_ = ws.writeText("\r\n[PTY 失败] " + err.Error() + "\r\n")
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
	if err := session.Start(command); err != nil {
		_ = ws.writeText("\r\n[kubectl exec 启动失败] " + err.Error() + "\r\n")
		return
	}
	_ = ws.writeText(fmt.Sprintf("\r\n已通过节点 %s 连接 %s/%s，输入 exit 退出。\r\n", host, namespace, pod))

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
			if n > 0 && ws.writeText(string(buffer[:n])) != nil {
				closeAll()
				return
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
			if n > 0 && ws.writeText(string(buffer[:n])) != nil {
				closeAll()
				return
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
			_ = session.Wait()
			return
		}
		switch opcode {
		case 0x1, 0x2:
			if _, err := stdin.Write(payload); err != nil {
				closeAll()
				return
			}
		case 0x8:
			closeAll()
			_ = session.Wait()
			return
		case 0x9:
			_ = ws.writeFrame(0xa, payload)
		}
	}
}
