package commands

import (
	"encoding/binary"
	"fmt"
	"io"
	"net"
	"strconv"
	"strings"
	"sync"

	"youmu/shared"
)

// SocksProxy implements a limited local SOCKS4/5 helper.
// Connections are made directly from the Youmu process; this is not a team-server multiplexed tunnel.
type SocksProxy struct {
	mu       sync.Mutex
	listener net.Listener
	port     int
	version  int // 4 or 5
	active   bool
}

// NewSocksProxy creates a new SOCKS proxy.
func NewSocksProxy(port, version int) *SocksProxy {
	return &SocksProxy{
		port:    port,
		version: version,
	}
}

// Start starts the SOCKS proxy listener.
func (sp *SocksProxy) Start() error {
	sp.mu.Lock()
	defer sp.mu.Unlock()

	if sp.active {
		return fmt.Errorf("socks proxy already active")
	}

	ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", sp.port))
	if err != nil {
		return fmt.Errorf("listen socks: %w", err)
	}

	sp.listener = ln
	sp.active = true

	go sp.acceptLoop()
	return nil
}

// Stop stops the SOCKS proxy.
func (sp *SocksProxy) Stop() error {
	sp.mu.Lock()
	defer sp.mu.Unlock()

	if !sp.active {
		return nil
	}

	sp.active = false
	return sp.listener.Close()
}

// acceptLoop accepts incoming SOCKS connections.
func (sp *SocksProxy) acceptLoop() {
	for sp.active {
		conn, err := sp.listener.Accept()
		if err != nil {
			if !sp.active {
				return // Stopped
			}
			continue
		}
		go sp.handleConn(conn)
	}
}

// handleConn handles a single SOCKS connection.
func (sp *SocksProxy) handleConn(client net.Conn) {
	defer client.Close()

	if sp.version == 4 {
		sp.handleSocks4(client)
	} else {
		sp.handleSocks5(client)
	}
}

// handleSocks4 handles a SOCKS4 connection.
func (sp *SocksProxy) handleSocks4(client net.Conn) {
	// Read SOCKS4 request
	buf := make([]byte, 256)
	n, err := client.Read(buf)
	if err != nil || n < 9 {
		return
	}

	if buf[0] != 0x04 { // SOCKS4
		return
	}
	if buf[1] != 0x01 { // CONNECT command
		client.Write([]byte{0x00, 0x5B, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00}) // REJECTED
		return
	}

	port := binary.BigEndian.Uint16(buf[2:4])
	ip := net.IP(buf[4:8])

	// Connect to target
	target, err := net.Dial("tcp", net.JoinHostPort(ip.String(), strconv.Itoa(int(port))))
	if err != nil {
		client.Write([]byte{0x00, 0x5B, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00}) // REJECTED
		return
	}
	defer target.Close()

	// Send success response
	client.Write([]byte{0x00, 0x5A, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00}) // GRANTED

	// Tunnel data
	sp.tunnel(client, target)
}

// handleSocks5 handles a SOCKS5 connection.
func (sp *SocksProxy) handleSocks5(client net.Conn) {
	// Read greeting
	buf := make([]byte, 256)
	n, err := client.Read(buf)
	if err != nil || n < 3 {
		return
	}

	if buf[0] != 0x05 { // SOCKS5
		return
	}

	// Reply: no authentication required
	client.Write([]byte{0x05, 0x00})

	// Read request
	n, err = client.Read(buf)
	if err != nil || n < 7 {
		return
	}

	if buf[1] != 0x01 { // CONNECT command
		client.Write([]byte{0x05, 0x07, 0x00, 0x01, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00}) // Command not supported
		return
	}

	var targetAddr string
	switch buf[3] {
	case 0x01: // IPv4
		ip := net.IP(buf[4:8])
		port := binary.BigEndian.Uint16(buf[8:10])
		targetAddr = fmt.Sprintf("%s:%d", ip, port)
	case 0x03: // Domain
		domainLen := int(buf[4])
		domain := string(buf[5 : 5+domainLen])
		port := binary.BigEndian.Uint16(buf[5+domainLen : 7+domainLen])
		targetAddr = fmt.Sprintf("%s:%d", domain, port)
	case 0x04: // IPv6
		ip := net.IP(buf[4:20])
		port := binary.BigEndian.Uint16(buf[20:22])
		targetAddr = fmt.Sprintf("[%s]:%d", ip, port)
	default:
		client.Write([]byte{0x05, 0x08, 0x00, 0x01, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00}) // Address type not supported
		return
	}

	// Connect to target
	target, err := net.Dial("tcp", targetAddr)
	if err != nil {
		client.Write([]byte{0x05, 0x05, 0x00, 0x01, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00}) // Connection refused
		return
	}
	defer target.Close()

	// Send success response
	client.Write([]byte{0x05, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00})

	// Tunnel data
	sp.tunnel(client, target)
}

// tunnel bidirectionally copies data between client and target.
func (sp *SocksProxy) tunnel(client, target net.Conn) {
	var wg sync.WaitGroup
	wg.Add(2)

	go func() {
		defer wg.Done()
		io.Copy(target, client)
		target.Close()
	}()
	go func() {
		defer wg.Done()
		io.Copy(client, target)
		client.Close()
	}()

	wg.Wait()
}

// handleSocksStart starts a SOCKS proxy.
// Args format: [port string] [version: "4" or "5"]
func handleSocksStart(proxy **SocksProxy) Handler {
	return func(args []byte) *shared.TaskResult {
		parts := strings.Fields(string(args))
		if len(parts) < 1 {
			return errResult("socks: port required")
		}

		port, err := strconv.Atoi(parts[0])
		if err != nil {
			return errResult(fmt.Sprintf("socks: invalid port: %v", err))
		}

		version := 4
		if len(parts) >= 2 {
			if parts[1] == "5" {
				version = 5
			}
		}

		sp := NewSocksProxy(port, version)
		if err := sp.Start(); err != nil {
			return errResult(fmt.Sprintf("socks: %v", err))
		}

		*proxy = sp
		return okResult(fmt.Appendf(nil, "SOCKS%d proxy started on port %d", version, port))
	}
}

// handleSocksStop stops the SOCKS proxy.
func handleSocksStop(proxy **SocksProxy) Handler {
	return func(args []byte) *shared.TaskResult {
		if *proxy == nil {
			return errResult("socks: no active proxy")
		}
		if err := (*proxy).Stop(); err != nil {
			return errResult(fmt.Sprintf("socks: %v", err))
		}
		*proxy = nil
		return okResult([]byte("SOCKS proxy stopped"))
	}
}

// RegisterSocksCommands registers SOCKS proxy handlers.
func RegisterSocksCommands(d *Dispatcher) {
	var proxy *SocksProxy
	d.Register(shared.CMD_TYPE_SOCKS_START, handleSocksStart(&proxy))
	d.Register(shared.CMD_TYPE_SOCKS_STOP, handleSocksStop(&proxy))
}
