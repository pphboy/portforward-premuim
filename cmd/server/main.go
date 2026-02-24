package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"

	"github.com/portforward-premium-go/internal/config"
	"github.com/portforward-premium-go/internal/proxy"
)

var (
	configPath = flag.String("config", "config.json", "Configuration file path")
)

func main() {
	flag.Parse()

	cfg, err := config.LoadConfig(*configPath)
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	log.Printf("Loaded %d port mappings", len(cfg.Mappings))

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)

	ctx, cancel := func() (context.Context, context.CancelFunc) {
		return context.WithCancel(context.Background())
	}()

	for _, mapping := range cfg.Mappings {
		if !mapping.Enabled {
			continue
		}
		addr := fmt.Sprintf(":%d", mapping.LocalPort)
		listener, err := net.Listen("tcp", addr)
		if err != nil {
			log.Printf("Failed to listen on %s: %v", addr, err)
			continue
		}
		log.Printf("Listening on %s, forwarding to %s:%d", addr, mapping.RemoteHost, mapping.RemotePort)

		go func(m config.PortMapping) {
			for {
				conn, err := listener.Accept()
				if err != nil {
					if netErr, ok := err.(net.Error); ok && netErr.Temporary() {
						log.Printf("Temporary error: %v", netErr)
						continue
					}
					log.Printf("Accept error: %v", err)
					break
				}
				log.Printf("Accepted connection from %s", conn.RemoteAddr())
				go handleConnection(conn, m.RemoteHost, m.RemotePort)
			}
		}(mapping)
	}

	go func() {
		<-sigCh
		log.Println("Shutting down server...")
		cancel()
	}()

	<-ctx.Done()
}

func handleConnection(clientConn net.Conn, remoteHost string, remotePort uint16) {
	defer clientConn.Close()

	targetAddr := fmt.Sprintf("%s:%d", remoteHost, remotePort)
	serverConn, err := net.Dial("tcp", targetAddr)
	if err != nil {
		log.Printf("Failed to connect to target %s: %v", targetAddr, err)
		return
	}
	defer serverConn.Close()

	log.Printf("Connected to target %s", targetAddr)

	tunnel := proxy.NewTunnel(clientConn, serverConn)
	tunnel.Start()

	log.Printf("Tunnel closed between %s and %s", clientConn.RemoteAddr(), targetAddr)
}
