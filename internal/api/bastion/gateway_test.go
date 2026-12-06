package bastion

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"net"
	"testing"
)

// 无第三方依赖的 RFC6455 帧实现需要自证：客户端掩码帧、扩展长度、分片与 close/ping。
func TestWSFrameRoundTrip(t *testing.T) {
	server, client := net.Pipe()
	defer server.Close()
	defer client.Close()

	br := bufio.NewReader(server)
	bw := bufio.NewWriter(server)
	ws := &wsConn{conn: server, r: br, w: bw}

	// 手工构造一个客户端掩码文本帧 "hello"
	payload := []byte("hello")
	frame := []byte{0x81, 0x80 | byte(len(payload)), 1, 2, 3, 4}
	mask := []byte{1, 2, 3, 4}
	for i, b := range payload {
		frame = append(frame, b^mask[i%4])
	}
	go func() { _, _ = client.Write(frame) }()

	op, data, err := ws.readFrame()
	if err != nil {
		t.Fatalf("readFrame: %v", err)
	}
	if op != 1 || string(data) != "hello" {
		t.Fatalf("op=%d data=%q", op, string(data))
	}
	// net.Pipe 无缓冲：读写必须并发，否则 Flush 会等不到对端读取而死锁。
	readCh := make(chan []byte, 1)
	go func() {
		b := make([]byte, 7)
		_, _ = client.Read(b)
		readCh <- b
	}()
	if err := ws.text("world"); err != nil {
		t.Fatalf("write text frame: %v", err)
	}
	got := <-readCh
	if got[0] != 0x81 || got[1] != 5 || string(got[2:]) != "world" {
		t.Fatalf("server frame mismatch: %v", got)
	}
}

func TestWSFrameExtendedLengthAndFragment(t *testing.T) {
	server, client := net.Pipe()
	defer server.Close()
	defer client.Close()
	ws := &wsConn{conn: server, r: bufio.NewReader(server), w: bufio.NewWriter(server)}

	// ① 扩展长度（126 + uint16）：一个 FIN=true 的 300 字节文本帧
	long := bytes.Repeat([]byte("x"), 300)
	frame := []byte{0x81, 126, 0, 0}
	binary.BigEndian.PutUint16(frame[2:], uint16(len(long)))
	frame = append(frame, long...)
	// ② 分片：FIN=false 的 text + FIN=true 的 continuation
	frame = append(frame, 0x01, 3, 'a', 'b', 'c', 0x80, 3, 'd', 'e', 'f')
	// ③ close 帧
	frame = append(frame, 0x88, 0x02, 0x03, 0xE8)
	go func() { _, _ = client.Write(frame) }()

	op, data, err := ws.readFrame()
	if err != nil || op != 1 || len(data) != 300 {
		t.Fatalf("extended frame: op=%d len=%d err=%v", op, len(data), err)
	}
	op2, data2, err := ws.readFrame()
	if err != nil || op2 != 1 || string(data2) != "abcdef" {
		t.Fatalf("fragmented frame: op=%d data=%q err=%v", op2, string(data2), err)
	}
	op3, _, err := ws.readFrame()
	if err != nil || op3 != 8 {
		t.Fatalf("close frame: op=%d err=%v", op3, err)
	}
}

func TestExportSessionMatchesOfficialShape(t *testing.T) {
	asset := map[string]any{"id": "a-1", "name": "probe", "protocol": "ssh", "attrs": map[string]any{}}
	got := exportSession("SN_1", asset, nil)
	want := []string{"id", "protocol", "accessMode", "assetName", "strategy", "watermark",
		"readonly", "idle", "fileSystem", "width", "height", "attrs", "url"}
	for _, k := range want {
		if _, ok := got[k]; !ok {
			t.Errorf("ExportSession missing key %q (official session_create.json)", k)
		}
	}
	if got["accessMode"] != "terminal" || got["protocol"] != "ssh" {
		t.Errorf("unexpected session values: %v", got)
	}
	strategy, _ := got["strategy"].(map[string]any)
	if len(strategy) != 9 {
		t.Errorf("strategy should have 9 permissions, got %d", len(strategy))
	}
}
