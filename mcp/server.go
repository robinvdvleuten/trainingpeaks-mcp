// Package mcp provides MCP (Model Context Protocol) server support for TrainingPeaks.
package mcp

import (
	"log/slog"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/robinvdvleuten/trainingpeaks-mcp/api"
)

// Option configures a Server.
type Option func(*config)

type config struct {
	logger   *slog.Logger
	readOnly bool
}

// WithLogger sets the logger for the MCP server.
func WithLogger(logger *slog.Logger) Option {
	return func(c *config) {
		c.logger = logger
	}
}

// WithReadOnly leaves out every tool that can change TrainingPeaks data, so
// clients cannot list or call them.
func WithReadOnly(readOnly bool) Option {
	return func(c *config) {
		c.readOnly = readOnly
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
		Capabilities: &mcp.ServerCapabilities{
			Tools: &mcp.ToolCapabilities{ListChanged: true},
		},
	}

	server := mcp.NewServer(&mcp.Implementation{
		Name:    "trainingpeaks-mcp",
		Version: "1.0.0",
	}, serverOpts)

	registerTools(server, client, cfg.logger, cfg.readOnly)

	return server
}
