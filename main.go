package main

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/alecthomas/kong"
	gomcp "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/robinvdvleuten/trainingpeaks-mcp/api"
	"github.com/robinvdvleuten/trainingpeaks-mcp/mcp"
	"github.com/robinvdvleuten/trainingpeaks-mcp/session"
)

var cli struct {
	Host string `default:"localhost" env:"HOST" help:"Host to bind the server to." short:"H"`
	Port int    `default:"8080" env:"PORT" help:"Port to bind the server to." short:"p"`
}

func main() {
	kong.Parse(&cli,
		kong.Name("trainingpeaks-mcp"),
		kong.Description("MCP server for TrainingPeaks fitness data"),
	)

	// Logger can now use stdout (no JSON-RPC conflict with HTTP transport)
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	username := os.Getenv("TP_USERNAME")
	password := os.Getenv("TP_PASSWORD")

	if username == "" || password == "" {
		logger.Error("missing required environment variables", "required", "TP_USERNAME, TP_PASSWORD")
		os.Exit(1)
	}

	// Create token source for authentication (uses oauth2.ReuseTokenSource for caching)
	tokenSource := session.NewTokenSource(
		session.Credentials{Username: username, Password: password},
		session.WithHeadless(true),
		session.WithLogger(logger),
	)

	// Warm token cache and validate credentials at startup
	if _, err := tokenSource.Token(); err != nil {
		logger.Error("authentication failed", "error", err)
		os.Exit(1)
	}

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

	addr := net.JoinHostPort(cli.Host, strconv.Itoa(cli.Port))

	// Create HTTP server for graceful shutdown
	srv := &http.Server{
		Addr:    addr,
		Handler: mux,
	}

	// Start server in goroutine
	go func() {
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("server error", "error", err)
			os.Exit(1)
		}
	}()

	logger.Info("MCP server started", "addr", addr, "endpoint", "/mcp")

	// Wait for shutdown signal
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	<-ctx.Done()

	// Graceful shutdown with fallback to force-close
	logger.Info("shutting down...")

	// Short timeout - SSE connections won't close gracefully anyway
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		// Timeout expected with active SSE connections - force close
		logger.Debug("graceful shutdown timed out, forcing close", "error", err)
		srv.Close()
	}
	logger.Info("MCP server stopped")
}
