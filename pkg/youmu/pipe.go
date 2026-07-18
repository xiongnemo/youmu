package youmu

import (
	"fmt"
	"net"
	"sync"

	"youmu/pkg/protocol"
)

// TCPBeacon is experimental TCP peer-helper scaffolding.
// Incoming frame dispatch and operator command wiring are incomplete.
//
// Modes:
//   - Bind: Listen on a port, wait for parent beacon to connect
//   - Reverse: Connect to a parent beacon's listening port
type TCPBeacon struct {
	mu       sync.Mutex
	listener net.Listener
	conn     net.Conn
	codec    *protocol.FrameCodec
	beaconID uint32
	active   bool
	mode     string // "bind" or "reverse"
}

// NewTCPBeacon creates a new experimental TCP helper.
func NewTCPBeacon(beaconID uint32, codec *protocol.FrameCodec) *TCPBeacon {
	return &TCPBeacon{
		codec:    codec,
		beaconID: beaconID,
	}
}

// Bind starts listening on the specified port for incoming connections.
func (tb *TCPBeacon) Bind(port int) error {
	tb.mu.Lock()
	defer tb.mu.Unlock()

	ln, err := net.Listen("tcp", fmt.Sprintf("0.0.0.0:%d", port))
	if err != nil {
		return fmt.Errorf("bind listen: %w", err)
	}

	tb.listener = ln
	tb.mode = "bind"
	tb.active = true

	go tb.acceptLoop()
	return nil
}

// Reverse connects to a parent beacon at the specified address.
func (tb *TCPBeacon) Reverse(addr string) error {
	tb.mu.Lock()
	defer tb.mu.Unlock()

	conn, err := net.Dial("tcp", addr)
	if err != nil {
		return fmt.Errorf("reverse connect: %w", err)
	}

	tb.conn = conn
	tb.mode = "reverse"
	tb.active = true

	go tb.readLoop(conn)
	return nil
}

// acceptLoop accepts incoming connections (bind mode).
func (tb *TCPBeacon) acceptLoop() {
	for tb.active {
		conn, err := tb.listener.Accept()
		if err != nil {
			if !tb.active {
				return
			}
			continue
		}

		tb.mu.Lock()
		tb.conn = conn
		tb.mu.Unlock()

		go tb.readLoop(conn)
	}
}

// readLoop reads frames from the connection.
func (tb *TCPBeacon) readLoop(conn net.Conn) {
	buf := make([]byte, 65536)
	for {
		n, err := conn.Read(buf)
		if err != nil {
			tb.mu.Lock()
			tb.active = false
			tb.mu.Unlock()
			return
		}

		if tb.codec != nil {
			replyType, data, err := tb.codec.Decode(buf[:n])
			if err == nil {
				tb.handleFrame(replyType, data)
			}
		}
	}
}

// handleFrame is a placeholder for future incoming frame dispatch.
func (tb *TCPBeacon) handleFrame(replyType uint32, data []byte) {
	// TODO: dispatch to command handler
}

// Send sends a frame through the TCP connection.
func (tb *TCPBeacon) Send(replyType uint32, data []byte) error {
	tb.mu.Lock()
	defer tb.mu.Unlock()

	if tb.conn == nil {
		return fmt.Errorf("no active connection")
	}

	frame, err := tb.codec.Encode(replyType, data)
	if err != nil {
		return fmt.Errorf("encode frame: %w", err)
	}

	_, err = tb.conn.Write(frame)
	return err
}

// Close closes the TCP beacon.
func (tb *TCPBeacon) Close() error {
	tb.mu.Lock()
	defer tb.mu.Unlock()

	tb.active = false
	if tb.conn != nil {
		tb.conn.Close()
	}
	if tb.listener != nil {
		tb.listener.Close()
	}
	return nil
}

// IsActive returns whether the TCP beacon has an active connection.
func (tb *TCPBeacon) IsActive() bool {
	tb.mu.Lock()
	defer tb.mu.Unlock()
	return tb.active && tb.conn != nil
}
