package main

import (
	"encoding/base64"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
)

// Request message sent from server to agent
type RequestMsg struct {
	Type    string            `json:"type"`
	ReqID   string            `json:"req_id"`
	Method  string            `json:"method"`
	Path    string            `json:"path"`
	Query   string            `json:"query"`
	Headers map[string]string `json:"headers"`
	Body    string            `json:"body"` // base64 encoded
}

// Response message sent from agent to server
type RespMsg struct {
	Type    string            `json:"type"`
	ReqID   string            `json:"req_id"`
	Status  int               `json:"status"`
	Headers map[string]string `json:"headers"`
	Body    string            `json:"body"` // base64 encoded
	Error   string            `json:"error,omitempty"`
}

// AgentConnection represents a connected agent
type AgentConnection struct {
	conn     *websocket.Conn
	tunnelID string
	mu       sync.Mutex
	writeMu  sync.Mutex
}

// Server manages all tunnel connections
type Server struct {
	agents    map[string]*AgentConnection
	agentsMu  sync.RWMutex
	upgrader  websocket.Upgrader
	pending   map[string]chan *RespMsg
	pendingMu sync.RWMutex
}

// NewServer creates a new tunnel server
func NewServer() *Server {
	return &Server{
		agents:  make(map[string]*AgentConnection),
		pending: make(map[string]chan *RespMsg),
		upgrader: websocket.Upgrader{
			CheckOrigin: func(r *http.Request) bool {
				return true // Allow all origins for development
			},
		},
	}
}

// handleAgentConnect handles WebSocket connections from agents
func (s *Server) handleAgentConnect(w http.ResponseWriter, r *http.Request) {
	tunnelID := r.URL.Query().Get("id")
	if tunnelID == "" {
		http.Error(w, "Missing tunnel ID", http.StatusBadRequest)
		return
	}

	// Upgrade HTTP connection to WebSocket
	conn, err := s.upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("Failed to upgrade connection: %v", err)
		return
	}

	agent := &AgentConnection{
		conn:     conn,
		tunnelID: tunnelID,
	}

	// Register the agent
	s.agentsMu.Lock()
	if existing, exists := s.agents[tunnelID]; exists {
		log.Printf("Agent %s reconnecting, closing old connection", tunnelID)
		existing.conn.Close()
	}
	s.agents[tunnelID] = agent
	s.agentsMu.Unlock()

	log.Printf("Agent connected for tunnel: %s", tunnelID)

	// Handle agent disconnection
	defer func() {
		s.agentsMu.Lock()
		delete(s.agents, tunnelID)
		s.agentsMu.Unlock()
		conn.Close()
		log.Printf("Agent disconnected for tunnel: %s", tunnelID)
	}()

	// Keep connection alive and handle incoming messages
	for {
		_, message, err := conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("WebSocket error: %v", err)
			}
			break
		}

		// Parse response message from agent
		var respMsg RespMsg
		if err := json.Unmarshal(message, &respMsg); err != nil {
			log.Printf("Failed to parse message from agent %s: %v", tunnelID, err)
			continue
		}

		// Check if this is a response message
		if respMsg.Type == "response" {
			// Find the pending request and send response
			s.pendingMu.RLock()
			respChan, exists := s.pending[respMsg.ReqID]
			s.pendingMu.RUnlock()

			if exists {
				select {
				case respChan <- &respMsg:
					// Response sent successfully
				default:
					log.Printf("Response channel for req %s is full or closed", respMsg.ReqID)
				}
			} else {
				log.Printf("No pending request found for response %s", respMsg.ReqID)
			}
		}
	}
}

// handleTunnelRequest handles HTTP requests to tunnel endpoints
func (s *Server) handleTunnelRequest(w http.ResponseWriter, r *http.Request) {
	// Parse tunnel ID and path from URL
	// Expected format: /tunnel/{tunnel-id}/{path...}
	pathParts := strings.SplitN(r.URL.Path, "/", 4)
	if len(pathParts) < 3 {
		http.Error(w, "Invalid tunnel path", http.StatusBadRequest)
		return
	}

	tunnelID := pathParts[2]
	path := "/"
	if len(pathParts) > 3 {
		path = "/" + pathParts[3]
	}

	// Find the agent for this tunnel
	s.agentsMu.RLock()
	agent, exists := s.agents[tunnelID]
	s.agentsMu.RUnlock()

	if !exists {
		http.Error(w, "Tunnel offline", http.StatusBadGateway)
		return
	}

	// Read request body (limit to 5MB)
	r.Body = http.MaxBytesReader(w, r.Body, 5*1024*1024)
	bodyBytes, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Failed to read request body", http.StatusInternalServerError)
		return
	}

	// Create request message
	reqMsg := RequestMsg{
		Type:    "request",
		ReqID:   uuid.New().String(),
		Method:  r.Method,
		Path:    path,
		Query:   r.URL.RawQuery,
		Headers: make(map[string]string),
		Body:    base64.StdEncoding.EncodeToString(bodyBytes),
	}

	// Copy headers
	for name, values := range r.Header {
		reqMsg.Headers[name] = values[0] // Take first value for simplicity
	}

	// Create response channel and store it
	respChan := make(chan *RespMsg, 1)
	s.pendingMu.Lock()
	s.pending[reqMsg.ReqID] = respChan
	s.pendingMu.Unlock()

	// Clean up pending request after function returns
	defer func() {
		s.pendingMu.Lock()
		delete(s.pending, reqMsg.ReqID)
		s.pendingMu.Unlock()
	}()

	// Send request to agent
	agent.writeMu.Lock()
	err = agent.conn.WriteJSON(reqMsg)
	agent.writeMu.Unlock()

	if err != nil {
		log.Printf("Failed to send request to agent: %v", err)
		http.Error(w, "Failed to forward request", http.StatusInternalServerError)
		return
	}

	// Wait for response with timeout
	select {
	case resp := <-respChan:
		// Set response headers
		for name, value := range resp.Headers {
			w.Header().Set(name, value)
		}

		// Set status
		w.WriteHeader(resp.Status)

		// Write response body
		if resp.Body != "" {
			bodyBytes, err := base64.StdEncoding.DecodeString(resp.Body)
			if err != nil {
				log.Printf("Failed to decode response body: %v", err)
				http.Error(w, "Invalid response", http.StatusInternalServerError)
				return
			}
			w.Write(bodyBytes)
		}

	case <-time.After(30 * time.Second):
		http.Error(w, "Gateway Timeout", http.StatusGatewayTimeout)
	}
}

// Config holds all configuration for the tunnel server
type Config struct {
	// Server Configuration
	ServerPort string
	ServerHost string
	LogLevel   string

	// Domain Configuration
	DomainName string
	UseHTTPS   bool

	// Security Configuration
	EnableAuth         bool
	AuthToken          string
	RateLimitPerMinute int

	// Development Configuration
	DebugMode  bool
	EnableCORS bool
}

// LoadConfig loads configuration from environment variables
func LoadConfig() *Config {
	config := &Config{
		// Default values
		ServerPort:         "8080",
		ServerHost:         "0.0.0.0",
		LogLevel:           "info",
		DomainName:         "localhost",
		UseHTTPS:           false,
		EnableAuth:         false,
		AuthToken:          "",
		RateLimitPerMinute: 100,
		DebugMode:          false,
		EnableCORS:         true,
	}

	// Load from environment variables
	if port := os.Getenv("SERVER_PORT"); port != "" {
		config.ServerPort = port
	}

	if host := os.Getenv("SERVER_HOST"); host != "" {
		config.ServerHost = host
	}

	if logLevel := os.Getenv("LOG_LEVEL"); logLevel != "" {
		config.LogLevel = logLevel
	}

	if domain := os.Getenv("DOMAIN_NAME"); domain != "" {
		config.DomainName = domain
	}

	if useHTTPS := os.Getenv("USE_HTTPS"); useHTTPS != "" {
		config.UseHTTPS = strings.ToLower(useHTTPS) == "true"
	}

	if enableAuth := os.Getenv("ENABLE_AUTH"); enableAuth != "" {
		config.EnableAuth = strings.ToLower(enableAuth) == "true"
	}

	if authToken := os.Getenv("AUTH_TOKEN"); authToken != "" {
		config.AuthToken = authToken
	}

	if rateLimit := os.Getenv("RATE_LIMIT_PER_MINUTE"); rateLimit != "" {
		if parsed, err := strconv.Atoi(rateLimit); err == nil {
			config.RateLimitPerMinute = parsed
		}
	}

	if debugMode := os.Getenv("DEBUG_MODE"); debugMode != "" {
		config.DebugMode = strings.ToLower(debugMode) == "true"
	}

	if enableCORS := os.Getenv("ENABLE_CORS"); enableCORS != "" {
		config.EnableCORS = strings.ToLower(enableCORS) == "true"
	}

	// Special handling for Render
	if renderPort := os.Getenv("PORT"); renderPort != "" {
		config.ServerPort = renderPort
		log.Printf("Using Render PORT: %s", renderPort)
	}

	return config
}

// GetServerAddress returns the full server address
func (c *Config) GetServerAddress() string {
	return c.ServerHost + ":" + c.ServerPort
}

// GetWebSocketURL returns the WebSocket URL for agents
func (c *Config) GetWebSocketURL() string {
	protocol := "ws"
	if c.UseHTTPS {
		protocol = "wss"
	}
	// Remove protocol from domain name if it exists
	domain := c.DomainName
	if strings.HasPrefix(domain, "http://") {
		domain = strings.TrimPrefix(domain, "http://")
	} else if strings.HasPrefix(domain, "https://") {
		domain = strings.TrimPrefix(domain, "https://")
	}
	return protocol + "://" + domain + "/agent/connect?id="
}

// GetTunnelURL returns the tunnel URL for clients
func (c *Config) GetTunnelURL() string {
	protocol := "http"
	if c.UseHTTPS {
		protocol = "https"
	}
	// Remove protocol from domain name if it exists
	domain := c.DomainName
	if strings.HasPrefix(domain, "http://") {
		domain = strings.TrimPrefix(domain, "http://")
	} else if strings.HasPrefix(domain, "https://") {
		domain = strings.TrimPrefix(domain, "https://")
	}
	return protocol + "://" + domain + "/tunnel/"
}

// PrintConfig prints the current configuration
func (c *Config) PrintConfig() {
	log.Printf("=== Tunnel Server Configuration ===")
	log.Printf("Server Address: %s", c.GetServerAddress())
	log.Printf("Domain Name: %s", c.DomainName)
	log.Printf("Use HTTPS: %t", c.UseHTTPS)
	log.Printf("WebSocket URL: %s", c.GetWebSocketURL())
	log.Printf("Tunnel URL: %s", c.GetTunnelURL())
	log.Printf("Log Level: %s", c.LogLevel)
	log.Printf("Debug Mode: %t", c.DebugMode)
	log.Printf("Enable CORS: %t", c.EnableCORS)
	log.Printf("Enable Auth: %t", c.EnableAuth)
	log.Printf("Rate Limit: %d/min", c.RateLimitPerMinute)
	log.Printf("=====================================")
}

func main() {
	// Load configuration from environment variables
	config := LoadConfig()
	config.PrintConfig()

	server := NewServer()

	// Health check endpoint for Render
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	// WebSocket endpoint for agents
	http.HandleFunc("/agent/connect", server.handleAgentConnect)

	// HTTP endpoint for tunnel requests
	http.HandleFunc("/tunnel/", server.handleTunnelRequest)

	// Get server address from configuration
	serverAddr := config.GetServerAddress()

	log.Printf("Starting tunnel server on %s", serverAddr)
	log.Printf("WebSocket endpoint: %s<tunnel-id>", config.GetWebSocketURL())
	log.Printf("Tunnel endpoint: %s<tunnel-id>/<path>", config.GetTunnelURL())

	if err := http.ListenAndServe(serverAddr, nil); err != nil {
		log.Fatal("Server failed to start:", err)
	}
}
