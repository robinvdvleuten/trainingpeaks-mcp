// Package server provides HTTP server support for the TrainingPeaks MCP application.
package server

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	gomcp "github.com/modelcontextprotocol/go-sdk/mcp"
)

// Server wraps an HTTP server serving MCP endpoints.
type Server struct {
	httpServer *http.Server
	logger     *slog.Logger
}

// config holds server configuration.
type config struct {
	addr           string
	logger         *slog.Logger
	sessionTimeout time.Duration
}

// Option configures the Server.
type Option func(*config)

// WithAddr sets the address for the HTTP server to listen on.
func WithAddr(addr string) Option {
	return func(c *config) { c.addr = addr }
}

// WithLogger sets the logger for the server.
func WithLogger(logger *slog.Logger) Option {
	return func(c *config) { c.logger = logger }
}

// WithSessionTimeout sets the session timeout for MCP connections.
func WithSessionTimeout(timeout time.Duration) Option {
	return func(c *config) { c.sessionTimeout = timeout }
}

// NewServer creates a new HTTP server with MCP endpoints registered.
func NewServer(mcpServer *gomcp.Server, opts ...Option) *Server {
	cfg := &config{
		addr:           ":8080",
		logger:         slog.Default(),
		sessionTimeout: 5 * time.Minute,
	}

	for _, opt := range opts {
		opt(cfg)
	}

	// Create MCP handler
	handler := gomcp.NewStreamableHTTPHandler(func(r *http.Request) *gomcp.Server {
		return mcpServer
	}, &gomcp.StreamableHTTPOptions{
		SessionTimeout: cfg.sessionTimeout,
		Logger:         cfg.logger,
	})

	// Register endpoints
	mux := http.NewServeMux()
	mux.Handle("/mcp", handler)

	return &Server{
		httpServer: &http.Server{
			Addr:    cfg.addr,
			Handler: mux,
		},
		logger: cfg.logger,
	}
}

// ListenAndServe starts the HTTP server.
func (s *Server) ListenAndServe() error {
	return s.httpServer.ListenAndServe()
}

// Shutdown gracefully shuts down the server without interrupting active connections.
func (s *Server) Shutdown(ctx context.Context) error {
	return s.httpServer.Shutdown(ctx)
}

// Close immediately closes the server.
func (s *Server) Close() error {
	return s.httpServer.Close()
}
