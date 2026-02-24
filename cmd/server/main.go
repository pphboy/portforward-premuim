package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/portforward-premium-go/internal/config"
	"github.com/portforward-premium-go/internal/proxy"
)

var (
	configPath = flag.String("config", "config.json", "Configuration file path")
	httpPort   = flag.Int("http", 8081, "HTTP API server port")
	tunnelPort = flag.Int("tunnel", 8080, "Tunnel server port")
)

type Server struct {
	cfg        *config.Config
	mux        *http.ServeMux
	tunnelAddr string
	mapper     *proxy.PortMapper
}

func NewServer(cfgPath string, tunnelPort int) (*Server, error) {
	cfg, err := config.LoadConfig(cfgPath)
	if err != nil {
		return nil, err
	}

	return &Server{
		cfg:        cfg,
		tunnelAddr: fmt.Sprintf(":%d", tunnelPort),
		mapper:     proxy.NewPortMapper(),
	}, nil
}

func (s *Server) Run() error {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	if err := s.startTunnelServer(ctx); err != nil {
		log.Printf("Tunnel server error: %v", err)
	}

	if err := s.startHTTPServer(ctx); err != nil {
		log.Printf("HTTP server error: %v", err)
	}

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)

	select {
	case <-sigCh:
		log.Println("Shutting down...")
	case <-ctx.Done():
	}

	return nil
}

func (s *Server) startTunnelServer(ctx context.Context) error {
	listener, err := net.Listen("tcp", s.tunnelAddr)
	if err != nil {
		return fmt.Errorf("failed to listen on %s: %w", s.tunnelAddr, err)
	}

	log.Printf("Tunnel server listening on %s", s.tunnelAddr)

	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			go s.handleTunnelConnection(conn)
		}
	}()

	return nil
}

func (s *Server) handleTunnelConnection(conn net.Conn) {
	defer conn.Close()

	buf := make([]byte, 1024)
	n, err := conn.Read(buf)
	if err != nil {
		return
	}

	fmt.Printf("Received connection request: %s", string(buf[:n]))
}

func (s *Server) startHTTPServer(ctx context.Context) error {
	r := gin.Default()

	r.GET("/api/mappings", s.listMappings)
	r.POST("/api/mappings", s.addMapping)
	r.DELETE("/api/mappings/:id", s.deleteMapping)
	r.PUT("/api/mappings/:id", s.updateMapping)
	r.GET("/api/config", s.getConfig)
	r.PUT("/api/config", s.updateConfig)
	r.POST("/api/test-connection", s.testConnection)

	addr := fmt.Sprintf(":%d", *httpPort)
	go func() {
		log.Printf("HTTP API server listening on %s", addr)
		r.Run(addr)
	}()

	return nil
}

func (s *Server) listMappings(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"mappings": s.cfg.Mappings})
}

func (s *Server) addMapping(c *gin.Context) {
	var m config.PortMapping
	if err := c.ShouldBindJSON(&m); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	s.cfg.AddMapping(m)
	if err := config.SaveConfig(*configPath, s.cfg); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"mapping": m})
}

func (s *Server) deleteMapping(c *gin.Context) {
	id := c.Param("id")
	s.cfg.RemoveMapping(id)
	if err := config.SaveConfig(*configPath, s.cfg); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"success": true})
}

func (s *Server) updateMapping(c *gin.Context) {
	id := c.Param("id")
	var m config.PortMapping
	if err := c.ShouldBindJSON(&m); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	m.ID = id
	existing := s.cfg.GetMapping(id)
	if existing == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "mapping not found"})
		return
	}
	*existing = m
	if err := config.SaveConfig(*configPath, s.cfg); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"mapping": m})
}

func (s *Server) getConfig(c *gin.Context) {
	c.JSON(http.StatusOK, s.cfg)
}

func (s *Server) updateConfig(c *gin.Context) {
	var cfg config.Config
	if err := c.ShouldBindJSON(&cfg); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	s.cfg = &cfg
	if err := config.SaveConfig(*configPath, s.cfg); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"success": true})
}

type TestConnectionRequest struct {
	Host string `json:"host"`
	Port int    `json:"port"`
}

func (s *Server) testConnection(c *gin.Context) {
	var req TestConnectionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	addr := fmt.Sprintf("%s:%d", req.Host, req.Port)
	conn, err := net.DialTimeout("tcp", addr, 3*time.Second)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"success": false, "error": err.Error()})
		return
	}
	conn.Close()

	c.JSON(http.StatusOK, gin.H{"success": true})
}

func main() {
	flag.Parse()

	srv, err := NewServer(*configPath, *tunnelPort)
	if err != nil {
		log.Fatalf("Failed to create server: %v", err)
	}

	log.Printf("Loaded %d port mappings", len(srv.cfg.Mappings))

	if err := srv.Run(); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}
