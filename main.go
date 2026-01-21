package main

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	gomcp "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/robinvdvleuten/trainingpeaks-mcp/api"
	"github.com/robinvdvleuten/trainingpeaks-mcp/auth"
	"github.com/robinvdvleuten/trainingpeaks-mcp/mcp"
)

func main() {
	// Logger can now use stdout (no JSON-RPC conflict with HTTP transport)
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	username := os.Getenv("TP_USERNAME")
	password := os.Getenv("TP_PASSWORD")

	if username == "" || password == "" {
		logger.Error("missing required environment variables", "required", "TP_USERNAME, TP_PASSWORD")
		os.Exit(1)
	}

	// Create token source for authentication
	tokenSource := auth.NewSessionSource(
		auth.Credentials{Username: username, Password: password},
		auth.WithHeadless(true),
		auth.WithLogger(logger),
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
	mcpServer := mcp.NewServer(client, mcp.WithLogger(logger))

	// Create Streamable HTTP handler - use same logger for consistency
	handler := gomcp.NewStreamableHTTPHandler(func(r *http.Request) *gomcp.Server {
		return mcpServer
	}, &gomcp.StreamableHTTPOptions{
		SessionTimeout: 5 * time.Minute,
		Logger:         logger,
	})

	mux := http.NewServeMux()
	mux.Handle("/mcp", handler)

	// Get host/port from env with defaults
	host := os.Getenv("HOST")
	if host == "" {
		host = "localhost"
	}
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	addr := net.JoinHostPort(host, port)

	// Create HTTP server for graceful shutdown
	srv := &http.Server{
		Addr:    addr,
		Handler: mux,
	}

	// Start server in goroutine
	go func() {
		logger.Info("TrainingPeaks MCP server starting", "addr", addr, "endpoint", "/mcp")
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("server error", "error", err)
			os.Exit(1)
		}
	}()

	// Wait for shutdown signal
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	<-ctx.Done()

	// Graceful shutdown
	logger.Info("shutdown signal received")

	// IMPORTANT: Use a FRESH context for Shutdown, not the cancelled signal context
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("shutdown error", "error", err)
	}
	logger.Info("TrainingPeaks MCP server stopped")
}
