package server

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/modelcontextprotocol/go-sdk/oauthex"
)

// createTestMCPServer creates a minimal MCP server for testing.
func createTestMCPServer() *mcp.Server {
	return mcp.NewServer(&mcp.Implementation{
		Name:    "test-server",
		Version: "1.0.0",
	}, nil)
}

// newMCPRequest creates a standard MCP initialize request for testing.
func newMCPRequest() *http.Request {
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
	return req
}

func TestNewServer_Defaults(t *testing.T) {
	t.Parallel()

	mcpServer := createTestMCPServer()
	srv := NewServer(mcpServer, WithAuthToken("test-secret"))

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
		WithAuthToken("test-secret"),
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
	srv := NewServer(mcpServer, WithAuthToken("test-secret"))

	req := newMCPRequest()
	req.Header.Set("Authorization", "Bearer test-secret")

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
	srv := NewServer(mcpServer, WithAuthToken("test-secret"))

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
	srv := NewServer(mcpServer, WithAddr("localhost:0"), WithAuthToken("test-secret"))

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
	srv := NewServer(mcpServer, WithAddr("localhost:0"), WithAuthToken("test-secret"))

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

func TestServer_Auth_NoToken(t *testing.T) {
	t.Parallel()

	mcpServer := createTestMCPServer()
	srv := NewServer(mcpServer, WithAuthToken("test-secret"))

	req := newMCPRequest()
	// No Authorization header

	rec := httptest.NewRecorder()
	srv.httpServer.Handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("status code = %d, want %d", rec.Code, http.StatusUnauthorized)
	}
}

func TestServer_Auth_InvalidToken(t *testing.T) {
	t.Parallel()

	mcpServer := createTestMCPServer()
	srv := NewServer(mcpServer, WithAuthToken("test-secret"))

	req := newMCPRequest()
	req.Header.Set("Authorization", "Bearer wrong-token")

	rec := httptest.NewRecorder()
	srv.httpServer.Handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("status code = %d, want %d", rec.Code, http.StatusUnauthorized)
	}
}

func TestServer_Auth_ValidToken(t *testing.T) {
	t.Parallel()

	mcpServer := createTestMCPServer()
	srv := NewServer(mcpServer, WithAuthToken("test-secret"))

	req := newMCPRequest()
	req.Header.Set("Authorization", "Bearer test-secret")

	rec := httptest.NewRecorder()
	srv.httpServer.Handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("status code = %d, want %d", rec.Code, http.StatusOK)
	}
}

func TestServer_ProtectedResourceMetadata(t *testing.T) {
	t.Parallel()

	mcpServer := createTestMCPServer()
	srv := NewServer(mcpServer, WithAuthToken("test-secret"))

	req := httptest.NewRequest(http.MethodGet, "/.well-known/oauth-protected-resource", nil)
	req.Host = "example.com:8080"

	rec := httptest.NewRecorder()
	srv.httpServer.Handler.ServeHTTP(rec, req)

	// Should return 200 OK
	if rec.Code != http.StatusOK {
		t.Errorf("status code = %d, want %d", rec.Code, http.StatusOK)
	}

	// Should have JSON content type
	contentType := rec.Header().Get("Content-Type")
	if contentType != "application/json" {
		t.Errorf("Content-Type = %q, want %q", contentType, "application/json")
	}

	// Should have CORS header (SDK sets this automatically)
	cors := rec.Header().Get("Access-Control-Allow-Origin")
	if cors != "*" {
		t.Errorf("Access-Control-Allow-Origin = %q, want %q", cors, "*")
	}

	// Parse and validate response
	var metadata oauthex.ProtectedResourceMetadata
	if err := json.NewDecoder(rec.Body).Decode(&metadata); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	// Validate fields - resource URL is computed from request Host
	expectedResource := "http://example.com:8080/mcp"
	if metadata.Resource != expectedResource {
		t.Errorf("resource = %q, want %q", metadata.Resource, expectedResource)
	}

	if metadata.ResourceName != "TrainingPeaks MCP Server" {
		t.Errorf("resource_name = %q, want %q", metadata.ResourceName, "TrainingPeaks MCP Server")
	}

	if len(metadata.BearerMethodsSupported) != 1 || metadata.BearerMethodsSupported[0] != "header" {
		t.Errorf("bearer_methods_supported = %v, want [header]", metadata.BearerMethodsSupported)
	}
}

func TestServer_ProtectedResourceMetadata_CORS_Preflight(t *testing.T) {
	t.Parallel()

	mcpServer := createTestMCPServer()
	srv := NewServer(mcpServer, WithAuthToken("test-secret"))

	// OPTIONS request for CORS preflight
	req := httptest.NewRequest(http.MethodOptions, "/.well-known/oauth-protected-resource", nil)

	rec := httptest.NewRecorder()
	srv.httpServer.Handler.ServeHTTP(rec, req)

	// SDK handler should respond to OPTIONS with CORS headers
	cors := rec.Header().Get("Access-Control-Allow-Origin")
	if cors != "*" {
		t.Errorf("Access-Control-Allow-Origin = %q, want %q", cors, "*")
	}
}

func TestGetBaseURL(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		host   string
		proto  string // X-Forwarded-Proto header
		want   string
	}{
		{"plain http", "localhost:8080", "", "http://localhost:8080"},
		{"with domain", "example.com", "", "http://example.com"},
		{"https via proxy", "example.com", "https", "https://example.com"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			req.Host = tt.host
			if tt.proto != "" {
				req.Header.Set("X-Forwarded-Proto", tt.proto)
			}

			got := getBaseURL(req)
			if got != tt.want {
				t.Errorf("getBaseURL() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestServer_ProtectedResourceMetadata_HTTPS(t *testing.T) {
	t.Parallel()

	mcpServer := createTestMCPServer()
	srv := NewServer(mcpServer, WithAuthToken("test-secret"))

	req := httptest.NewRequest(http.MethodGet, "/.well-known/oauth-protected-resource", nil)
	req.Host = "api.example.com"
	req.Header.Set("X-Forwarded-Proto", "https")

	rec := httptest.NewRecorder()
	srv.httpServer.Handler.ServeHTTP(rec, req)

	var metadata oauthex.ProtectedResourceMetadata
	if err := json.NewDecoder(rec.Body).Decode(&metadata); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	expectedResource := "https://api.example.com/mcp"
	if metadata.Resource != expectedResource {
		t.Errorf("resource = %q, want %q", metadata.Resource, expectedResource)
	}
}
