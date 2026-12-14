package websocket

import (
	"bytes"
	"io"
	"net"
	"testing"
	"time"
)

type sliceReadConn struct {
	r *bytes.Reader
	w bytes.Buffer
}

func (c *sliceReadConn) Read(b []byte) (int, error)         { return c.r.Read(b) }
func (c *sliceReadConn) Write(b []byte) (int, error)        { return c.w.Write(b) }
func (c *sliceReadConn) Close() error                       { return nil }
func (c *sliceReadConn) LocalAddr() net.Addr                { return nil }
func (c *sliceReadConn) RemoteAddr() net.Addr               { return nil }
func (c *sliceReadConn) SetDeadline(t time.Time) error      { return nil }
func (c *sliceReadConn) SetReadDeadline(t time.Time) error  { return nil }
func (c *sliceReadConn) SetWriteDeadline(t time.Time) error { return nil }

func TestRFC6455CloseOneBytePayloadRejected(t *testing.T) {
	// Masked client Close frame: FIN=1, opcode=8 (0x88), MASK=1, len=1 (0x81), mask=0..0, payload=0x03
	raw := []byte{0x88, 0x81, 0x00, 0x00, 0x00, 0x00, 0x03}
	nc := &sliceReadConn{r: bytes.NewReader(raw)}
	srv := newConn(nc, true, 1024, 1024, nil, nil, nil)

	_, _, err := srv.ReadMessage()
	if err == nil {
		t.Fatal("expected protocol error for 1-byte close payload, got nil")
	}
	if IsCloseError(err, CloseNoStatusReceived) {
		t.Fatalf("1-byte close payload must be rejected as protocol error, not CloseNoStatusReceived: %v", err)
	}
}

func TestRFC7692RSV1RejectedOnControlAndContinuationFrames(t *testing.T) {
	t.Run("control_ping_rsv1", func(t *testing.T) {
		// Ping frame with RSV1=1 (0xc9), followed by valid Text frame ('x')
		raw := []byte{
			0xc9, 0x80, 0x00, 0x00, 0x00, 0x00,
			0x81, 0x81, 0x00, 0x00, 0x00, 0x00, 'x',
		}
		nc := &sliceReadConn{r: bytes.NewReader(raw)}
		srv := newConn(nc, true, 1024, 1024, nil, nil, nil)
		srv.newDecompressionReader = decompressNoContextTakeover

		_, _, err := srv.ReadMessage()
		if err == nil {
			t.Fatal("expected protocol error for control frame with RSV1 set, got nil")
		}
	})

	t.Run("continuation_rsv1", func(t *testing.T) {
		// Text FIN=0 ('a'), followed by Continuation FIN=1 with RSV1=1 (0xc0) ('b')
		raw := []byte{
			0x01, 0x81, 0x00, 0x00, 0x00, 0x00, 'a',
			0xc0, 0x81, 0x00, 0x00, 0x00, 0x00, 'b',
		}
		nc := &sliceReadConn{r: bytes.NewReader(raw)}
		srv := newConn(nc, true, 1024, 1024, nil, nil, nil)
		srv.newDecompressionReader = decompressNoContextTakeover

		_, _, err := srv.ReadMessage()
		if err == nil {
			t.Fatal("expected protocol error for continuation frame with RSV1 set, got nil")
		}
		if err == io.EOF {
			t.Fatal("expected protocol error, got io.EOF")
		}
	})
}
