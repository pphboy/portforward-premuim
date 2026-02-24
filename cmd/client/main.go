package main

import (
	"flag"
	"io"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"
)

var (
	serverAddr = flag.String("server", "localhost:8080", "Server address to connect")
)

func main() {
	flag.Parse()

	conn, err := net.Dial("tcp", *serverAddr)
	if err != nil {
		log.Fatalf("Failed to connect to server %s: %v", *serverAddr, err)
	}
	defer conn.Close()

	log.Printf("Connected to server %s", *serverAddr)

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)

	go func() {
		<-sigCh
		log.Println("Disconnecting from server...")
		conn.Close()
	}()

	go func() {
		_, err := io.Copy(conn, os.Stdin)
		if err != nil {
			log.Printf("Stdin error: %v", err)
		}
	}()

	buf := make([]byte, 1024)
	for {
		n, err := conn.Read(buf)
		if err != nil {
			if err != io.EOF {
				log.Printf("Read error: %v", err)
			}
			return
		}
		os.Stdout.Write(buf[:n])
	}
}
