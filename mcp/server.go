// Package mcp provides MCP (Model Context Protocol) server support for TrainingPeaks.
package mcp

import (
	"log/slog"
	"runtime/debug"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/robinvdvleuten/trainingpeaks-mcp/api"
)

// Option configures a Server.
type Option func(*config)

type config struct {
	logger   *slog.Logger
	readOnly bool
	version  string
}

// WithLogger sets the logger for the MCP server.
func WithLogger(logger *slog.Logger) Option {
	return func(c *config) {
		if logger != nil {
			c.logger = logger
		}
	}
}

// WithReadOnly leaves out every tool that can change TrainingPeaks data, so
// clients cannot list or call them.
func WithReadOnly(readOnly bool) Option {
	return func(c *config) {
		c.readOnly = readOnly
	}
}

// WithVersion overrides the server implementation version reported in MCP initialize.
func WithVersion(version string) Option {
	return func(c *config) {
		if version != "" {
			c.version = version
		}
	}
}

// BuildVersion returns the module version stamped by the Go toolchain (e.g.
// from a GoReleaser tag), or "dev" for local builds.
func BuildVersion() string {
	if bi, ok := debug.ReadBuildInfo(); ok && bi.Main.Version != "" && bi.Main.Version != "(devel)" {
		return bi.Main.Version
	}
	return "dev"
}

// NewServer creates a new MCP server with all TrainingPeaks tools registered.
func NewServer(client *api.Client, opts ...Option) *mcp.Server {
	cfg := &config{
		logger:  slog.Default(),
		version: BuildVersion(),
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
		Version: cfg.version,
	}, serverOpts)

	registerTools(server, client, cfg.logger, cfg.readOnly)

	return server
}
