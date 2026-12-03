package k8s

import (
	"bufio"
	"bytes"
	"testing"
)

// 终端输出必须走二进制帧：PTY 可能输出任意字节，文本帧会被浏览器按 UTF-8 解码替换非法字节。
func TestWriteTerminalUsesBinaryFrame(t *testing.T) {
	var buf bytes.Buffer
	ws := &wsConn{rw: bufio.NewReadWriter(bufio.NewReader(&buf), bufio.NewWriter(&buf))}
	payload := []byte{'h', 'i', 0xff, 0xfe, '\r', '\n'}
	if err := ws.writeTerminal(string(payload)); err != nil {
		t.Fatalf("writeTerminal: %v", err)
	}
	frame := buf.Bytes()
	if len(frame) != len(payload)+2 {
		t.Fatalf("frame length=%d, want %d", len(frame), len(payload)+2)
	}
	if frame[0] != 0x82 {
		t.Fatalf("first byte=0x%02x, want 0x82 (binary frame)", frame[0])
	}
	if frame[1] != byte(len(payload)) {
		t.Fatalf("length byte=%d, want %d", frame[1], len(payload))
	}
	if !bytes.Equal(frame[2:], payload) {
		t.Fatalf("payload=%v, want %v", frame[2:], payload)
	}
}

func TestWriteTerminalLargeFrameLengthEncoding(t *testing.T) {
	var buf bytes.Buffer
	ws := &wsConn{rw: bufio.NewReadWriter(bufio.NewReader(&buf), bufio.NewWriter(&buf))}
	payload := bytes.Repeat([]byte{'x'}, 200)
	if err := ws.writeTerminal(string(payload)); err != nil {
		t.Fatalf("writeTerminal: %v", err)
	}
	frame := buf.Bytes()
	if frame[0] != 0x82 || frame[1] != 126 {
		t.Fatalf("header=%v, want 0x82 0x126 for 16-bit length", frame[:2])
	}
	if got := int(frame[2])<<8 | int(frame[3]); got != 200 {
		t.Fatalf("decoded length=%d, want 200", got)
	}
	if !bytes.Equal(frame[4:], payload) {
		t.Fatal("payload mismatch")
	}
}
