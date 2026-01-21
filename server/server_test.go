package server

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// createTestMCPServer creates a minimal MCP server for testing.
func createTestMCPServer() *mcp.Server {
	return mcp.NewServer(&mcp.Implementation{
		Name:    "test-server",
		Version: "1.0.0",
	}, nil)
}

func TestNewServer_Defaults(t *testing.T) {
	t.Parallel()

	mcpServer := createTestMCPServer()
	srv := NewServer(mcpServer)

	if srv == nil {
		t.Fatal("New() returned nil")
	}
	if srv.httpServer == nil {
		t.Fatal("httpServer is nil")
	}
	if srv.httpServer.Addr != ":8080" {
		t.Errorf("default addr = %q, want %q", srv.httpServer.Addr, ":8080")
	}
	if srv.logger == nil {
		t.Error("logger is nil")
	}
}

func TestNewServer_WithOptions(t *testing.T) {
	t.Parallel()

	mcpServer := createTestMCPServer()
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))

	srv := NewServer(mcpServer,
		WithAddr("localhost:9090"),
		WithLogger(logger),
		WithSessionTimeout(10*time.Minute),
	)

	if srv.httpServer.Addr != "localhost:9090" {
		t.Errorf("addr = %q, want %q", srv.httpServer.Addr, "localhost:9090")
	}
	if srv.logger != logger {
		t.Error("logger not set correctly")
	}
}

func TestServer_MCPEndpoint(t *testing.T) {
	t.Parallel()

	mcpServer := createTestMCPServer()
	srv := NewServer(mcpServer)

	// Create a test request to /mcp with required Accept headers
	req := httptest.NewRequest(http.MethodPost, "/mcp", strings.NewReader(`{
		"jsonrpc": "2.0",
		"id": 1,
		"method": "initialize",
		"params": {
			"protocolVersion": "2025-06-18",
			"capabilities": {},
			"clientInfo": {"name": "test", "version": "1.0.0"}
		}
	}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")

	rec := httptest.NewRecorder()
	srv.httpServer.Handler.ServeHTTP(rec, req)

	// MCP should respond with 200 and JSON-RPC response
	if rec.Code != http.StatusOK {
		t.Errorf("status code = %d, want %d", rec.Code, http.StatusOK)
	}

	body := rec.Body.String()
	if !strings.Contains(body, "jsonrpc") {
		t.Errorf("response body does not contain jsonrpc: %s", body)
	}
	if !strings.Contains(body, "result") {
		t.Errorf("response body does not contain result: %s", body)
	}
}

func TestServer_UnknownEndpoint(t *testing.T) {
	t.Parallel()

	mcpServer := createTestMCPServer()
	srv := NewServer(mcpServer)

	req := httptest.NewRequest(http.MethodGet, "/unknown", nil)
	rec := httptest.NewRecorder()
	srv.httpServer.Handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Errorf("status code = %d, want %d", rec.Code, http.StatusNotFound)
	}
}

func TestServer_Shutdown(t *testing.T) {
	t.Parallel()

	mcpServer := createTestMCPServer()
	srv := NewServer(mcpServer, WithAddr("localhost:0")) // Use port 0 for random available port

	// Start server
	errCh := make(chan error, 1)
	go func() {
		errCh <- srv.ListenAndServe()
	}()

	// Give server time to start
	time.Sleep(50 * time.Millisecond)

	// Shutdown
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		t.Errorf("Shutdown() error = %v", err)
	}

	// Server should have stopped with ErrServerClosed
	select {
	case err := <-errCh:
		if err != http.ErrServerClosed {
			t.Errorf("ListenAndServe() error = %v, want %v", err, http.ErrServerClosed)
		}
	case <-time.After(time.Second):
		t.Error("server did not stop in time")
	}
}

func TestServer_Close(t *testing.T) {
	t.Parallel()

	mcpServer := createTestMCPServer()
	srv := NewServer(mcpServer, WithAddr("localhost:0"))

	// Start server
	errCh := make(chan error, 1)
	go func() {
		errCh <- srv.ListenAndServe()
	}()

	// Give server time to start
	time.Sleep(50 * time.Millisecond)

	// Force close
	if err := srv.Close(); err != nil {
		t.Errorf("Close() error = %v", err)
	}

	// Server should have stopped
	select {
	case err := <-errCh:
		if err != http.ErrServerClosed {
			t.Errorf("ListenAndServe() error = %v, want %v", err, http.ErrServerClosed)
		}
	case <-time.After(time.Second):
		t.Error("server did not stop in time")
	}
}
