package websocket

import (
	"errors"
	"net"
	"strings"
	"sync"
	"testing"
	"time"
)

type failWriteConn struct {
	err error
}

func (c *failWriteConn) Read(b []byte) (int, error)         { return 0, c.err }
func (c *failWriteConn) Write(b []byte) (int, error)        { return 0, c.err }
func (c *failWriteConn) Close() error                       { return nil }
func (c *failWriteConn) LocalAddr() net.Addr                { return nil }
func (c *failWriteConn) RemoteAddr() net.Addr               { return nil }
func (c *failWriteConn) SetDeadline(t time.Time) error      { return nil }
func (c *failWriteConn) SetReadDeadline(t time.Time) error  { return nil }
func (c *failWriteConn) SetWriteDeadline(t time.Time) error { return nil }

func TestFlateWriteWrapperCloseReturnsUnderlyingErrorAndReleasesBuffer(t *testing.T) {
	sentinel := errors.New("injected write error")
	var pool sync.Pool
	conn := newConn(&failWriteConn{err: sentinel}, false, 1024, 32, &pool, nil, nil)
	conn.newCompressionWriter = compressNoContextTakeover
	conn.enableWriteCompression = true

	w, err := conn.NextWriter(BinaryMessage)
	if err != nil {
		t.Fatalf("NextWriter: %v", err)
	}

	payload := make([]byte, 256)
	for i := range payload {
		payload[i] = byte(i*37 + 13)
	}
	_, _ = w.Write(payload)
	err = w.Close()
	if !errors.Is(err, sentinel) {
		t.Fatalf("Close() returned %v (contains internal error=%v), want underlying %v",
			err, err != nil && strings.Contains(err.Error(), "internal error"), sentinel)
	}
	if conn.writer != nil {
		t.Fatal("conn.writer was not cleared after failed compressed writer Close()")
	}
	if conn.writeBuf != nil {
		t.Fatal("conn.writeBuf was not returned to writePool after failed compressed writer Close()")
	}
}
