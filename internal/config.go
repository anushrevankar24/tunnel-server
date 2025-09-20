package internal

import (
	"log"
	"os"
	"strconv"
	"strings"
)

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
	return protocol + "://" + c.DomainName + "/agent/connect?id="
}

// GetTunnelURL returns the tunnel URL for clients
func (c *Config) GetTunnelURL() string {
	protocol := "http"
	if c.UseHTTPS {
		protocol = "https"
	}
	return protocol + "://" + c.DomainName + "/tunnel/"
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

