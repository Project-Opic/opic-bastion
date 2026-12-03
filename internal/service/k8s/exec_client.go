// Package k8s —— Pod exec 直连客户端（Kubernetes WebSocket exec 协议）。
//
// 为什么不走 SSH 跳板：参照站用 kubeconfig 直连 API Server 的 exec 子资源
// （connect_get_namespaced_pod_exec），不依赖机器台账托管 SSH 密码。此前移植侧因
// 本地模块缓存无 SPDY 客户端而退化为「SSH 登录节点再 kubectl exec」，导致未托管
// 密码的集群无法进入容器。K8s 自 1.20 起 exec 子资源同时支持 WebSocket 子协议，
// 因此这里用标准库 + 自研最小 RFC6455 客户端直连，绕开 SPDY 依赖，与参照站同口径。
//
// 线路形状（v4.channel.k8s.io）：每条 WebSocket 消息首字节是 channel id，其后是载荷。
//
//	channel 0 = stdin（客户端→服务端），1 = stdout，2 = stderr，
//	3 = error/status（JSON Status，"status":"Success" 表示正常结束），4 = resize。
//
// 客户端发帧必须掩码（RFC 6455 强制），服务端发帧不掩码。
package k8s

import (
	"bufio"
	"crypto/rand"
	"crypto/sha1"
	"crypto/tls"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/url"
	"strings"
	"sync"
	"time"
)

// 导出给 API 层使用的通道常量与工具函数。
const (
	ChanStdin  = chanStdin
	ChanStdout = chanStdout
	ChanStderr = chanStderr
	ChanStatus = chanStatus
	ChanResize = chanResize
)

// DialPodExec 是 dialPodExec 的导出入口。
func DialPodExec(clusterID int64, namespace, pod, container string) (*ExecConn, error) {
	return dialPodExec(clusterID, namespace, pod, container)
}

// ExecPreflight 是 execPreflight 的导出入口。
func ExecPreflight(clusterID int64) error { return execPreflight(clusterID) }

// StatusIsSuccess 是 statusIsSuccess 的导出入口。
func StatusIsSuccess(payload []byte) bool { return statusIsSuccess(payload) }

// StatusMessage 是 statusMessage 的导出入口。
func StatusMessage(payload []byte) string { return statusMessage(payload) }

const (
	execSubprotocol = "v4.channel.k8s.io"
	execWSGUID      = "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"
	chanStdin       = byte(0)
	chanStdout      = byte(1)
	chanStderr      = byte(2)
	chanStatus      = byte(3)
	chanResize      = byte(4)
	execFrameLimit  = 4 << 20 // 终端单帧上限 4 MiB，足够 TTY 输出
	execDialTimeout = 10 * time.Second
	execProbeWait   = 400 * time.Millisecond
)

// 交互 shell 候选，顺序对齐参照站：bash 的 readline 才支持上箭头历史；
// /bin/sh 在很多镜像里是 dash，没有行编辑，按上箭头只会回显 ^[[A。
// 最后保留裸 /bin/sh 作为极端精简镜像的兜底。
var execShellCandidates = [][]string{
	{"/bin/bash", "-i"},
	{"/bin/sh", "-i"},
	{"sh", "-i"},
	{"/bin/sh"},
}

// execConn 是到 API Server exec 子资源的一条 WebSocket 连接（客户端模式）。
type ExecConn struct {
	raw     net.Conn
	rw      *bufio.ReadWriter
	mu      sync.Mutex // 客户端帧写入必须串行（掩码帧头与载荷不能交错）
	pending []ExecMessage // probeStartup 预读到的首屏输出，交给 ReadMessage 继续消费
}

// dialPodExec 用集群 kubeconfig 直连指定 Pod 的 exec 子资源。返回的连接在调用方 Close。
// 按 execShellCandidates 顺序尝试交互式 shell：第一个可用的即返回，避免 dash 无历史的问题。
func dialPodExec(clusterID int64, namespace, pod, container string) (*ExecConn, error) {
	info, err := newK8sConnInfo(clusterID)
	if err != nil {
		return nil, err
	}
	server, err := url.Parse(info.server)
	if err != nil || server.Host == "" {
		return nil, errors.New("kubeconfig 中的 API Server 地址不合法")
	}
	var lastErr error
	for _, args := range execShellCandidates {
		conn, err := dialPodExecWithCommand(info, server, namespace, pod, container, args)
		if err == nil {
			return conn, nil
		}
		lastErr = err
	}
	if lastErr == nil {
		lastErr = errors.New("没有可用的交互式 shell")
	}
	return nil, fmt.Errorf("建立 Pod exec 连接失败：%w", lastErr)
}

// dialPodExecWithCommand 用一组 command 参数建立 exec 连接，并探测 shell 是否立即可用。
func dialPodExecWithCommand(info *k8sConnInfo, server *url.URL, namespace, pod, container string, command []string) (*ExecConn, error) {
	query := url.Values{}
	query.Set("stdin", "true")
	query.Set("stdout", "true")
	query.Set("stderr", "true")
	query.Set("tty", "true")
	// Kubernetes exec 的 command 是重复 query 参数，每个元素是一个 argv 元素。
	for _, arg := range command {
		query.Add("command", arg)
	}
	if container != "" {
		query.Set("container", container)
	}
	path := fmt.Sprintf("/api/v1/namespaces/%s/pods/%s/exec?%s",
		url.PathEscape(namespace), url.PathEscape(pod), query.Encode())

	dialer := &net.Dialer{Timeout: execDialTimeout}
	rawConn, err := tlsDial(dialer, server, info.tlsConfig)
	if err != nil {
		return nil, fmt.Errorf("连接 K8s API Server 失败：%w", err)
	}
	conn := &ExecConn{raw: rawConn, rw: bufio.NewReadWriter(bufio.NewReader(rawConn), bufio.NewWriter(rawConn))}
	fail := func(err error) (*ExecConn, error) {
		_ = rawConn.Close()
		return nil, err
	}

	keyBytes := make([]byte, 16)
	if _, err := rand.Read(keyBytes); err != nil {
		return fail(err)
	}
	key := base64.StdEncoding.EncodeToString(keyBytes)
	var req strings.Builder
	fmt.Fprintf(&req, "GET %s HTTP/1.1\r\n", path)
	fmt.Fprintf(&req, "Host: %s\r\n", server.Host)
	req.WriteString("Upgrade: websocket\r\nConnection: Upgrade\r\n")
	fmt.Fprintf(&req, "Sec-WebSocket-Key: %s\r\n", key)
	req.WriteString("Sec-WebSocket-Version: 13\r\n")
	fmt.Fprintf(&req, "Sec-WebSocket-Protocol: %s\r\n", execSubprotocol)
	if info.token != "" {
		fmt.Fprintf(&req, "Authorization: Bearer %s\r\n", info.token)
	}
	req.WriteString("\r\n")
	if _, err := conn.rw.WriteString(req.String()); err != nil {
		return fail(err)
	}
	if err := conn.rw.Flush(); err != nil {
		return fail(err)
	}
	if err := conn.verifyHandshake(key); err != nil {
		return fail(err)
	}
	// 命令不存在时握手仍可能成功，随后 status 通道立刻返回 Failure；
	// 短暂预读一帧才能正确回退到下一个 shell 候选。
	if err := conn.probeStartup(execProbeWait); err != nil {
		return fail(err)
	}
	return conn, nil
}

// probeStartup 在握手后短暂等待首帧：status=Failure 说明该 shell 不可用；
// 正常 stdout/stderr（提示符、bash 的 job control 警告）缓存下来，避免丢首屏。
func (c *ExecConn) probeStartup(timeout time.Duration) error {
	if c.raw == nil {
		return nil
	}
	_ = c.raw.SetReadDeadline(time.Now().Add(timeout))
	defer func() { _ = c.raw.SetReadDeadline(time.Time{}) }()
	for {
		msg, err := c.ReadMessage()
		if err != nil {
			if ne, ok := err.(net.Error); ok && ne.Timeout() {
				return nil
			}
			return err
		}
		if msg.Channel == ChanStatus {
			if statusIsSuccess(msg.Payload) {
				return nil
			}
			return errors.New(statusMessage(msg.Payload))
		}
		c.pending = append(c.pending, msg)
		return nil
	}
}

// verifyHandshake 读取升级响应，校验 101、Accept 与子协议。非 101 时把响应体作为错误文案返回。
func (c *ExecConn) verifyHandshake(key string) error {
	br := c.rw.Reader
	statusLine, err := br.ReadString('\n')
	if err != nil {
		return fmt.Errorf("读取 exec 升级响应失败：%w", err)
	}
	statusLine = strings.TrimRight(statusLine, "\r\n")
	if !strings.Contains(statusLine, " 101 ") {
		// 读掉响应头与正文，尽量带出 K8s 的错误说明。
		var headers strings.Builder
		for i := 0; i < 40; i++ {
			line, err := br.ReadString('\n')
			if err != nil {
				break
			}
			headers.WriteString(line)
			if line == "\r\n" || line == "\n" {
				break
			}
		}
		body, _ := io.ReadAll(io.LimitReader(br, 4096))
		return fmt.Errorf("K8s exec 升级失败（%s）：%s", statusLine, strings.TrimSpace(headers.String()+string(body)))
	}
	accept := ""
	protocol := ""
	for i := 0; i < 40; i++ {
		line, err := br.ReadString('\n')
		if err != nil {
			return err
		}
		line = strings.TrimRight(line, "\r\n")
		if line == "" {
			break
		}
		lower := strings.ToLower(line)
		switch {
		case strings.HasPrefix(lower, "sec-websocket-accept:"):
			accept = strings.TrimSpace(line[len("sec-websocket-accept:"):])
		case strings.HasPrefix(lower, "sec-websocket-protocol:"):
			protocol = strings.TrimSpace(line[len("sec-websocket-protocol:"):])
		}
	}
	sum := sha1.Sum([]byte(key + execWSGUID))
	want := base64.StdEncoding.EncodeToString(sum[:])
	if accept != want {
		return errors.New("K8s exec WebSocket 握手校验失败：Accept 不匹配")
	}
	if protocol != execSubprotocol {
		return fmt.Errorf("K8s exec 子协议不匹配：期望 %s，实际 %s", execSubprotocol, protocol)
	}
	return nil
}

// writeFrame 以客户端模式写一帧（必须掩码）。opcode 可传 0x1 文本 / 0x2 二进制 / 0x8 关闭。
func (c *ExecConn) WriteFrame(opcode byte, payload []byte) error {
	frame := make([]byte, 0, len(payload)+14)
	frame = append(frame, 0x80|opcode)
	maskedLen := byte(0x80)
	switch {
	case len(payload) < 126:
		frame = append(frame, maskedLen|byte(len(payload)))
	case len(payload) < 1<<16:
		frame = append(frame, maskedLen|126, byte(len(payload)>>8), byte(len(payload)))
	case len(payload) < execFrameLimit:
		frame = append(frame, maskedLen|127)
		var ext [8]byte
		binary.BigEndian.PutUint64(ext[:], uint64(len(payload)))
		frame = append(frame, ext[:]...)
	default:
		return errors.New("exec 帧超过 4 MiB 上限")
	}
	var mask [4]byte
	if _, err := rand.Read(mask[:]); err != nil {
		return err
	}
	frame = append(frame, mask[:]...)
	for i, b := range payload {
		frame = append(frame, b^mask[i%4])
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if _, err := c.rw.Write(frame); err != nil {
		return err
	}
	return c.rw.Flush()
}

// readFrame 读一帧（服务端帧无掩码）。返回 opcode 与载荷。
func (c *ExecConn) ReadFrame() (byte, []byte, error) {
	header := make([]byte, 2)
	if _, err := io.ReadFull(c.rw, header); err != nil {
		return 0, nil, err
	}
	fin := header[0]&0x80 != 0
	opcode := header[0] & 0x0f
	masked := header[1]&0x80 != 0
	length := uint64(header[1] & 0x7f)
	switch length {
	case 126:
		var ext [2]byte
		if _, err := io.ReadFull(c.rw, ext[:]); err != nil {
			return 0, nil, err
		}
		length = uint64(binary.BigEndian.Uint16(ext[:]))
	case 127:
		var ext [8]byte
		if _, err := io.ReadFull(c.rw, ext[:]); err != nil {
			return 0, nil, err
		}
		length = binary.BigEndian.Uint64(ext[:])
	}
	if length > execFrameLimit {
		return 0, nil, errors.New("exec 响应帧超过 4 MiB 上限")
	}
	var mask [4]byte
	if masked {
		if _, err := io.ReadFull(c.rw, mask[:]); err != nil {
			return 0, nil, err
		}
	}
	payload := make([]byte, length)
	if _, err := io.ReadFull(c.rw, payload); err != nil {
		return 0, nil, err
	}
	if masked {
		for i := range payload {
			payload[i] ^= mask[i%4]
		}
	}
	if !fin {
		// 分片延续帧：逐帧读取直到 FIN，拼回载荷。终端输出不会跨类型分片。
		for {
			h := make([]byte, 2)
			if _, err := io.ReadFull(c.rw, h); err != nil {
				return 0, nil, err
			}
			partFin := h[0]&0x80 != 0
			partMasked := h[1]&0x80 != 0
			n := uint64(h[1] & 0x7f)
			if n == 126 {
				var e [2]byte
				if _, err := io.ReadFull(c.rw, e[:]); err != nil {
					return 0, nil, err
				}
				n = uint64(binary.BigEndian.Uint16(e[:]))
			} else if n == 127 {
				var e [8]byte
				if _, err := io.ReadFull(c.rw, e[:]); err != nil {
					return 0, nil, err
				}
				n = binary.BigEndian.Uint64(e[:])
			}
			if n > execFrameLimit || uint64(len(payload))+n > execFrameLimit {
				return 0, nil, errors.New("exec 分片帧超过上限")
			}
			var pm [4]byte
			if partMasked {
				if _, err := io.ReadFull(c.rw, pm[:]); err != nil {
					return 0, nil, err
				}
			}
			chunk := make([]byte, n)
			if _, err := io.ReadFull(c.rw, chunk); err != nil {
				return 0, nil, err
			}
			if partMasked {
				for i := range chunk {
					chunk[i] ^= pm[i%4]
				}
			}
			payload = append(payload, chunk...)
			if partFin {
				break
			}
		}
	}
	return opcode, payload, nil
}

// execMessage 是一条带 channel 的 exec 消息。
type ExecMessage struct {
	Channel byte
	Payload []byte
}

// readMessage 读下一条 exec 消息，跳过 ping/pong 控制帧。
func (c *ExecConn) ReadMessage() (ExecMessage, error) {
	if len(c.pending) > 0 {
		msg := c.pending[0]
		c.pending = c.pending[1:]
		return msg, nil
	}
	for {
		opcode, payload, err := c.ReadFrame()
		if err != nil {
			return ExecMessage{}, err
		}
		switch opcode {
		case 0x1, 0x2:
			if len(payload) == 0 {
				continue
			}
			return ExecMessage{Channel: payload[0], Payload: payload[1:]}, nil
		case 0x9: // ping → pong
			_ = c.WriteFrame(0xa, payload)
			continue
		case 0xa: // pong
			continue
		case 0x8:
			return ExecMessage{}, io.EOF
		default:
			continue
		}
	}
}

// sendStdin 把一段终端输入写入 stdin channel。
func (c *ExecConn) SendStdin(data []byte) error {
	frame := make([]byte, 1+len(data))
	frame[0] = chanStdin
	copy(frame[1:], data)
	return c.WriteFrame(0x2, frame)
}

// sendResize 发送终端尺寸变更（JSON: {"width":列,"height":行}）。
func (c *ExecConn) SendResize(cols, rows int) error {
	body, err := json.Marshal(map[string]int{"width": cols, "height": rows})
	if err != nil {
		return err
	}
	frame := make([]byte, 1+len(body))
	frame[0] = chanResize
	copy(frame[1:], body)
	return c.WriteFrame(0x2, frame)
}

// sendClose 发送 WebSocket 关闭帧，通知 API Server 结束 exec 会话。
func (c *ExecConn) SendClose() {
	_ = c.WriteFrame(0x8, nil)
}

// Close 关闭底层连接。
func (c *ExecConn) Close() error {
	if c == nil || c.raw == nil {
		return nil
	}
	return c.raw.Close()
}

// statusIsSuccess 判断 status channel 的 JSON 是否表示正常结束。
func statusIsSuccess(payload []byte) bool {
	var st struct {
		Status string `json:"status"`
	}
	if json.Unmarshal(payload, &st) != nil {
		return false
	}
	return strings.EqualFold(st.Status, "Success")
}

// statusMessage 从 status channel 的 JSON 提取可读错误说明。
func statusMessage(payload []byte) string {
	var st struct {
		Status  string `json:"status"`
		Message string `json:"message"`
		Reason  string `json:"reason"`
		Code    int    `json:"code"`
	}
	if json.Unmarshal(payload, &st) != nil {
		return string(payload)
	}
	if st.Message != "" {
		return st.Message
	}
	if st.Reason != "" {
		return fmt.Sprintf("%s(%d)", st.Reason, st.Code)
	}
	return st.Status
}

// execPreflight 检查集群是否具备直连 exec 的前提（集群存在/启用、kubeconfig 有效）。
// 不建立 WebSocket 连接——握手失败的具体原因由终端首帧给出。
func execPreflight(clusterID int64) error {
	if _, err := newK8sConnInfo(clusterID); err != nil {
		return err
	}
	return nil
}

// tlsDial 按 kubeconfig 的 CA / 客户端证书 / tls-server-name 建 TLS 连接。
func tlsDial(dialer *net.Dialer, server *url.URL, tlsConfig *tls.Config) (net.Conn, error) {
	port := server.Port()
	if port == "" {
		if strings.EqualFold(server.Scheme, "https") {
			port = "443"
		} else {
			port = "80"
		}
	}
	address := net.JoinHostPort(server.Hostname(), port)
	if strings.EqualFold(server.Scheme, "https") {
		return tls.DialWithDialer(dialer, "tcp", address, tlsConfig)
	}
	return dialer.Dial("tcp", address)
}
