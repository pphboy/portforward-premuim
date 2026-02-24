package proxy

import (
	"fmt"
	"log"
	"net"
	"sync"
)

type PortMapper struct {
	mu       sync.RWMutex
	mappings map[uint16]*mapping
}

type mapping struct {
	localPort  uint16
	targetHost string
	targetPort uint16
}

func NewPortMapper() *PortMapper {
	return &PortMapper{
		mappings: make(map[uint16]*mapping),
	}
}

func (m *PortMapper) AddMapping(localPort uint16, targetHost string, targetPort uint16) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, exists := m.mappings[localPort]; exists {
		return fmt.Errorf("port %d already mapped", localPort)
	}

	m.mappings[localPort] = &mapping{
		localPort:  localPort,
		targetHost: targetHost,
		targetPort: targetPort,
	}

	log.Printf("Added mapping: :%d -> %s:%d", localPort, targetHost, targetPort)
	return nil
}

func (m *PortMapper) RemoveMapping(localPort uint16) {
	m.mu.Lock()
	defer m.mu.Unlock()

	delete(m.mappings, localPort)
	log.Printf("Removed mapping for port %d", localPort)
}

func (m *PortMapper) GetMapping(localPort uint16) (*mapping, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	mapping, ok := m.mappings[localPort]
	return mapping, ok
}

func (m *PortMapper) StartAll() {
	m.mu.RLock()
	defer m.mu.RUnlock()

	for port, mapping := range m.mappings {
		go m.startListener(port, mapping.targetHost, mapping.targetPort)
	}
}

func (m *PortMapper) startListener(localPort uint16, targetHost string, targetPort uint16) {
	addr := fmt.Sprintf(":%d", localPort)
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		log.Printf("Failed to listen on %s: %v", addr, err)
		return
	}
	defer listener.Close()

	log.Printf("Listening on %s, forwarding to %s:%d", addr, targetHost, targetPort)

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Printf("Accept error on %s: %v", addr, err)
			return
		}
		go m.handleConnection(conn, targetHost, targetPort)
	}
}

func (m *PortMapper) handleConnection(clientConn net.Conn, targetHost string, targetPort uint16) {
	defer clientConn.Close()

	targetAddr := fmt.Sprintf("%s:%d", targetHost, targetPort)
	targetConn, err := net.Dial("tcp", targetAddr)
	if err != nil {
		log.Printf("Failed to connect to target %s: %v", targetAddr, err)
		return
	}
	defer targetConn.Close()

	tunnel := NewTunnel(clientConn, targetConn)
	tunnel.Start()
}
