package proxy

import (
	"io"
	"log"
	"net"
	"sync"
)

type Tunnel struct {
	ClientConn net.Conn
	ServerConn net.Conn
}

func NewTunnel(clientConn, serverConn net.Conn) *Tunnel {
	return &Tunnel{
		ClientConn: clientConn,
		ServerConn: serverConn,
	}
}

func (t *Tunnel) Start() {
	var wg sync.WaitGroup
	wg.Add(2)

	go func() {
		defer wg.Done()
		t.forward(t.ClientConn, t.ServerConn)
	}()

	go func() {
		defer wg.Done()
		t.forward(t.ServerConn, t.ClientConn)
	}()

	wg.Wait()
}

func (t *Tunnel) forward(dst, src net.Conn) {
	defer dst.Close()
	defer src.Close()

	buf := make([]byte, 32*1024)
	for {
		n, err := src.Read(buf)
		if err != nil {
			if err != io.EOF {
				log.Printf("Read error from %s: %v", src.RemoteAddr(), err)
			}
			return
		}

		_, err = dst.Write(buf[:n])
		if err != nil {
			log.Printf("Write error to %s: %v", dst.RemoteAddr(), err)
			return
		}
	}
}
