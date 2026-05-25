// Package mcp provides MCP (Model Context Protocol) server support for TrainingPeaks.
package mcp

import (
	"context"
	"log/slog"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/robinvdvleuten/trainingpeaks-mcp/api"
)

// Option configures a Server.
type Option func(*config)

type config struct {
	logger *slog.Logger
}

// WithLogger sets the logger for the MCP server.
func WithLogger(logger *slog.Logger) Option {
	return func(c *config) {
		c.logger = logger
	}
}

// NewServer creates a new MCP server with all TrainingPeaks tools registered.
func NewServer(client *api.Client, opts ...Option) *mcp.Server {
	cfg := &config{
		logger: slog.Default(),
	}

	for _, opt := range opts {
		opt(cfg)
	}

	serverOpts := &mcp.ServerOptions{
		Logger: cfg.logger,
		// Explicitly set capabilities - disable logging, enable tools
		Capabilities: &mcp.ServerCapabilities{
			Tools: &mcp.ToolCapabilities{ListChanged: true},
		},
	}

	server := mcp.NewServer(&mcp.Implementation{
		Name:    "trainingpeaks-mcp",
		Version: "1.0.0",
	}, serverOpts)

	// Register all tools
	registerTools(server, client, cfg.logger)

	return server
}

// NewStdioHandler creates a handler for serving MCP via stdio transport.
func NewStdioHandler(server *mcp.Server) *StdioHandler {
	return &StdioHandler{server: server}
}

// StdioHandler serves MCP protocol via stdin/stdout.
type StdioHandler struct {
	server *mcp.Server
}

// Run starts the MCP server on the stdio transport.
func (h *StdioHandler) Run(ctx context.Context) error {
	return h.server.Run(ctx, &mcp.StdioTransport{})
}
