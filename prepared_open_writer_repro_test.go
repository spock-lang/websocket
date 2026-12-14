package websocket

import (
	"bytes"
	"net"
	"testing"
)

func TestWritePreparedMessageClosesOpenWriter(t *testing.T) {
	c1, c2 := net.Pipe()
	defer c1.Close()
	defer c2.Close()

	// Use a small write buffer so NextWriter flushes a non-final (FIN=0) frame.
	client := newConn(c1, false, 1024, 32, nil, nil, nil)
	server := newConn(c2, true, 1024, 1024, nil, nil, nil)

	errCh := make(chan error, 1)
	go func() {
		mt1, p1, err := server.ReadMessage()
		if err != nil {
			errCh <- err
			return
		}
		if mt1 != TextMessage || len(p1) != 128 {
			errCh <- errUnexpectedEOF
			return
		}
		mt2, p2, err := server.ReadMessage()
		if err != nil {
			errCh <- err
			return
		}
		if mt2 != TextMessage || string(p2) != "prepared" {
			errCh <- errUnexpectedEOF
			return
		}
		errCh <- nil
	}()

	w, err := client.NextWriter(TextMessage)
	if err != nil {
		t.Fatalf("NextWriter: %v", err)
	}
	if _, err := w.Write(bytes.Repeat([]byte("A"), 128)); err != nil {
		t.Fatalf("Write: %v", err)
	}

	pm, err := NewPreparedMessage(TextMessage, []byte("prepared"))
	if err != nil {
		t.Fatalf("NewPreparedMessage: %v", err)
	}
	if err := client.WritePreparedMessage(pm); err != nil {
		t.Fatalf("WritePreparedMessage: %v", err)
	}

	if err := <-errCh; err != nil {
		t.Fatalf("server failed to read messages after WritePreparedMessage with open writer: %v", err)
	}
}
