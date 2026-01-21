package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	gomcp "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/robinvdvleuten/trainingpeaks-mcp/api"
	"github.com/robinvdvleuten/trainingpeaks-mcp/auth"
	"github.com/robinvdvleuten/trainingpeaks-mcp/mcp"
)

func main() {
	// Initialize logger to stderr - stdout is reserved for JSON-RPC
	logger := slog.New(slog.NewTextHandler(os.Stderr, nil))

	username := os.Getenv("TP_USERNAME")
	password := os.Getenv("TP_PASSWORD")

	if username == "" || password == "" {
		logger.Error("missing required environment variables", "required", "TP_USERNAME, TP_PASSWORD")
		os.Exit(1)
	}

	// Create context with cancellation for graceful shutdown
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Handle graceful shutdown
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sigCh
		logger.Info("shutdown signal received")
		cancel()
	}()

	// Create token source for authentication
	tokenSource := auth.NewSessionSource(
		auth.Credentials{Username: username, Password: password},
		auth.WithHeadless(true),
	)

	// Create API client
	client, err := api.NewClient(
		api.WithTokenSource(tokenSource),
		api.WithLogger(logger),
	)
	if err != nil {
		logger.Error("failed to create API client", "error", err)
		os.Exit(1)
	}

	// Create MCP server with all tools
	server := mcp.NewServer(client, mcp.WithLogger(logger))

	// Run over stdio - blocks until client disconnects
	logger.Info("TrainingPeaks MCP server starting")
	if err := server.Run(ctx, &gomcp.StdioTransport{}); err != nil {
		// Context cancellation is expected on shutdown
		if ctx.Err() == nil {
			logger.Error("server error", "error", err)
			os.Exit(1)
		}
	}
	logger.Info("TrainingPeaks MCP server stopped")
}
