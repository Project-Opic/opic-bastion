package k8s

import (
	"bufio"
	"bytes"
	"crypto/sha1"
	"encoding/base64"
	"testing"
)

// newTestExecConn 用内存缓冲构造 execConn：in 为服务端发来的字节，out 收集客户端发出的帧。
func newTestExecConn(in []byte) (*ExecConn, *bytes.Buffer) {
	out := &bytes.Buffer{}
	c := &ExecConn{rw: bufio.NewReadWriter(bufio.NewReader(bytes.NewReader(in)), bufio.NewWriter(out))}
	return c, out
}

func frameHeader(t *testing.T, out *bytes.Buffer) (byte, byte, []byte) {
	t.Helper()
	var head [2]byte
	if _, err := out.Read(head[:]); err != nil {
		t.Fatal(err)
	}
	if head[1]&0x80 == 0 {
		t.Fatal("客户端帧未置掩码位")
	}
	n := int(head[1] & 0x7f)
	var mask [4]byte
	if _, err := out.Read(mask[:]); err != nil {
		t.Fatal(err)
	}
	body := make([]byte, n)
	if _, err := out.Read(body); err != nil {
		t.Fatal(err)
	}
	for i := range body {
		body[i] ^= mask[i%4]
	}
	return head[0], head[1], body
}

func TestExecConnWriteFrameIsMasked(t *testing.T) {
	c, out := newTestExecConn(nil)
	payload := []byte("hello terminal")
	if err := c.WriteFrame(0x2, payload); err != nil {
		t.Fatalf("writeFrame: %v", err)
	}
	opcode, _, body := frameHeader(t, out)
	if opcode != 0x82 {
		t.Fatalf("opcode 字节 = %x, 期望 82", opcode)
	}
	if !bytes.Equal(body, payload) {
		t.Fatalf("解掩码后 = %q, 期望 %q", body, payload)
	}
}

func TestExecConnReadFrameServerUnmasked(t *testing.T) {
	payload := []byte{chanStdout, 'o', 'k'}
	c, _ := newTestExecConn(append([]byte{0x82, byte(len(payload))}, payload...))
	opcode, got, err := c.ReadFrame()
	if err != nil {
		t.Fatal(err)
	}
	if opcode != 0x2 {
		t.Fatalf("opcode = %x", opcode)
	}
	if !bytes.Equal(got, payload) {
		t.Fatalf("载荷 = %v, 期望 %v", got, payload)
	}
}

func TestExecConnReadMessageSkipsPing(t *testing.T) {
	in := []byte{0x89, 0x01, 'x'}
	msg := []byte{chanStdout, 'h', 'i'}
	in = append(in, append([]byte{0x82, byte(len(msg))}, msg...)...)
	c, out := newTestExecConn(in)
	got, err := c.ReadMessage()
	if err != nil {
		t.Fatal(err)
	}
	if got.Channel != chanStdout || string(got.Payload) != "hi" {
		t.Fatalf("消息 = %v/%q", got.Channel, got.Payload)
	}
	// ping 应触发 pong（opcode 0xa）。
	if out.Len() == 0 {
		t.Fatal("ping 未触发 pong")
	}
	opcode, _, _ := frameHeader(t, out)
	if opcode != 0x8a {
		t.Fatalf("pong opcode = %x, 期望 8a", opcode)
	}
}

func TestExecConnFragmentedFrame(t *testing.T) {
	in := []byte{0x02, 0x02, 'a', 'b', 0x80, 0x02, 'c', 'd'}
	c, _ := newTestExecConn(in)
	_, got, err := c.ReadFrame()
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "abcd" {
		t.Fatalf("重组载荷 = %q, 期望 abcd", got)
	}
}

func TestVerifyHandshake(t *testing.T) {
	key := "dGhlIHNhbXBsZSBub25jZQ=="
	sum := sha1.Sum([]byte(key + execWSGUID))
	accept := base64.StdEncoding.EncodeToString(sum[:])
	resp := "HTTP/1.1 101 Switching Protocols\r\n" +
		"Upgrade: websocket\r\nConnection: Upgrade\r\n" +
		"Sec-WebSocket-Accept: " + accept + "\r\n" +
		"Sec-WebSocket-Protocol: v4.channel.k8s.io\r\n\r\n"
	c, _ := newTestExecConn([]byte(resp))
	if err := c.verifyHandshake(key); err != nil {
		t.Fatalf("verifyHandshake: %v", err)
	}
}

func TestVerifyHandshakeRejectsBadProtocol(t *testing.T) {
	key := "dGhlIHNhbXBsZSBub25jZQ=="
	sum := sha1.Sum([]byte(key + execWSGUID))
	accept := base64.StdEncoding.EncodeToString(sum[:])
	resp := "HTTP/1.1 101 Switching Protocols\r\n" +
		"Sec-WebSocket-Accept: " + accept + "\r\n" +
		"Sec-WebSocket-Protocol: v3.channel.k8s.io\r\n\r\n"
	c, _ := newTestExecConn([]byte(resp))
	if err := c.verifyHandshake(key); err == nil {
		t.Fatal("期望子协议不匹配时报错")
	}
}

func TestVerifyHandshakeRejectsBadAccept(t *testing.T) {
	resp := "HTTP/1.1 101 Switching Protocols\r\n" +
		"Sec-WebSocket-Accept: wrong\r\n" +
		"Sec-WebSocket-Protocol: v4.channel.k8s.io\r\n\r\n"
	c, _ := newTestExecConn([]byte(resp))
	if err := c.verifyHandshake("dGhlIHNhbXBsZSBub25jZQ=="); err == nil {
		t.Fatal("期望 Accept 不匹配时报错")
	}
}

func TestStatusHelpers(t *testing.T) {
	if !statusIsSuccess([]byte(`{"status":"Success"}`)) {
		t.Fatal("Success 应判为正常结束")
	}
	if statusIsSuccess([]byte(`{"status":"Failure","message":"container not found","reason":"NotFound","code":404}`)) {
		t.Fatal("Failure 不应判为正常结束")
	}
	if got := statusMessage([]byte(`{"status":"Failure","message":"container not found"}`)); got != "container not found" {
		t.Fatalf("statusMessage = %q", got)
	}
	if got := statusMessage([]byte(`{"status":"Failure","reason":"NotFound","code":404}`)); got != "NotFound(404)" {
		t.Fatalf("statusMessage = %q", got)
	}
}

func TestSendStdinAndResize(t *testing.T) {
	c, out := newTestExecConn(nil)
	if err := c.SendStdin([]byte("ls\n")); err != nil {
		t.Fatal(err)
	}
	opcode, _, body := frameHeader(t, out)
	if opcode != 0x82 || body[0] != chanStdin || string(body[1:]) != "ls\n" {
		t.Fatalf("stdin 帧 = %x/%v/%q", opcode, body[0], body[1:])
	}
	if err := c.SendResize(120, 40); err != nil {
		t.Fatal(err)
	}
	opcode, _, body = frameHeader(t, out)
	if opcode != 0x82 || body[0] != chanResize {
		t.Fatalf("resize 帧 = %x/%v", opcode, body[0])
	}
	if !bytes.Contains(body, []byte(`"width":120`)) || !bytes.Contains(body, []byte(`"height":40`)) {
		t.Fatalf("resize 载荷 = %q", body[1:])
	}
}

func TestInteractiveShellCandidates(t *testing.T) {
	if len(execShellCandidates) == 0 {
		t.Fatal("交互 shell 候选不能为空")
	}
	first := execShellCandidates[0]
	if len(first) != 2 || first[0] != "/bin/bash" || first[1] != "-i" {
		t.Fatalf("首选必须是 bash 交互 shell，实际 %v", first)
	}
}

func TestReadMessageDrainsPending(t *testing.T) {
	c, _ := newTestExecConn(nil)
	c.pending = []ExecMessage{
		{Channel: chanStdout, Payload: []byte("prompt")},
		{Channel: chanStdout, Payload: []byte("tail")},
	}
	first, err := c.ReadMessage()
	if err != nil || string(first.Payload) != "prompt" {
		t.Fatalf("预读首帧 = %q/%v", first.Payload, err)
	}
	second, err := c.ReadMessage()
	if err != nil || string(second.Payload) != "tail" {
		t.Fatalf("预读次帧 = %q/%v", second.Payload, err)
	}
	if len(c.pending) != 0 {
		t.Fatalf("pending 未清空: %v", c.pending)
	}
}
