package server

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/auth"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/modelcontextprotocol/go-sdk/oauthex"
)

// mockTokenValidator is a test implementation of TokenValidator.
type mockTokenValidator struct {
	validToken string
	subject    string
}

func (m *mockTokenValidator) ValidateToken(ctx context.Context, token string) (*auth.TokenInfo, error) {
	if token == m.validToken {
		return &auth.TokenInfo{
			UserID:     m.subject,
			Expiration: time.Now().Add(time.Hour),
			Scopes:     []string{"openid"},
		}, nil
	}
	return nil, errors.New("invalid token")
}

// mockOIDCHandler is a placeholder handler for OIDC endpoints in tests.
func mockOIDCHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Return 404 for unknown paths (OIDC endpoints not tested here)
		http.NotFound(w, r)
	})
}

// createTestMCPServer creates a minimal MCP server for testing.
func createTestMCPServer() *mcp.Server {
	return mcp.NewServer(&mcp.Implementation{
		Name:    "test-server",
		Version: "1.0.0",
	}, nil)
}

func newMCPRequestTo(path string) *http.Request {
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(`{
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

// newMCPRequest creates a standard MCP initialize request for testing.
func newMCPRequest() *http.Request {
	return newMCPRequestTo("/sse")
}

// authTransport adds the test bearer token to every request made by the MCP SSE client.
type authTransport struct {
	token string
}

func (t authTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	req.Header.Set("Authorization", "Bearer "+t.token)
	return http.DefaultTransport.RoundTrip(req)
}

// newTestServer creates a server with mock token validator for testing.
func newTestServer(mcpServer *mcp.Server, validToken string, opts ...Option) *Server {
	validator := &mockTokenValidator{
		validToken: validToken,
		subject:    "test-user",
	}
	// Default appURL for tests
	defaultOpts := []Option{WithAppURL("http://localhost:8080")}
	return NewServer(mcpServer, validator, mockOIDCHandler(), append(defaultOpts, opts...)...)
}

func TestNewServer_Defaults(t *testing.T) {
	t.Parallel()

	mcpServer := createTestMCPServer()
	srv := newTestServer(mcpServer, "test-secret")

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

	srv := newTestServer(mcpServer, "test-secret",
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

func TestSlogPrintfLogger(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug}))

	slogPrintfLogger{logger: logger}.Printf("cors %s", "message")

	logs := buf.String()
	if !strings.Contains(logs, "cors message") {
		t.Errorf("logs = %q, want CORS message", logs)
	}
}

func TestOIDCLoggingMiddleware(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&buf, nil))
	handler := OIDCLoggingMiddleware(logger)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "teapot", http.StatusTeapot)
	}))

	req := httptest.NewRequest(http.MethodPost, "/token", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusTeapot {
		t.Errorf("status code = %d, want %d", rec.Code, http.StatusTeapot)
	}

	logs := buf.String()
	for _, want := range []string{
		"oidc request completed",
		"component=oidc",
		"method=POST",
		"path=/token",
		"status=418",
	} {
		if !strings.Contains(logs, want) {
			t.Errorf("logs = %q, want to contain %q", logs, want)
		}
	}
}

func TestOIDCLoggingMiddleware_LogsErrorBody(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&buf, nil))
	handler := OIDCLoggingMiddleware(logger)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, `{"error":"invalid_grant"}`, http.StatusBadRequest)
	}))

	req := httptest.NewRequest(http.MethodPost, "/token", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	logs := buf.String()
	if !strings.Contains(logs, `error_body="{\"error\":\"invalid_grant\"}`) {
		t.Errorf("logs = %q, want logged error body", logs)
	}
}

func TestRequestLoggingMiddleware(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&buf, nil))
	handler := requestLoggingMiddleware("sse", logger)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "bad session", http.StatusBadRequest)
	}))

	req := httptest.NewRequest(http.MethodPost, "/sse", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	logs := buf.String()
	for _, want := range []string{
		"request completed",
		"component=sse",
		"method=POST",
		"path=/sse",
		"status=400",
		"error_body=\"bad session",
	} {
		if !strings.Contains(logs, want) {
			t.Errorf("logs = %q, want to contain %q", logs, want)
		}
	}
}

func TestTokenVerifier_LogsInvalidTokenWithoutTokenValue(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&buf, nil))
	verifier := tokenVerifier(&mockTokenValidator{validToken: "valid"}, logger)

	req := httptest.NewRequest(http.MethodPost, "/sse", nil)
	_, err := verifier(req.Context(), "secret-token-value", req)
	if err == nil {
		t.Fatal("verifier returned nil error, want invalid token error")
	}

	logs := buf.String()
	for _, want := range []string{
		"bearer token validation failed",
		"method=POST",
		"path=/sse",
		"error=\"invalid token\"",
	} {
		if !strings.Contains(logs, want) {
			t.Errorf("logs = %q, want to contain %q", logs, want)
		}
	}
	if strings.Contains(logs, "secret-token-value") {
		t.Errorf("logs leaked token value: %q", logs)
	}
}

func TestResponseWriterCapturesStatusAndBytes(t *testing.T) {
	t.Parallel()

	rec := httptest.NewRecorder()
	wrapped := &responseWriter{ResponseWriter: rec, status: http.StatusOK}

	wrapped.WriteHeader(http.StatusCreated)
	n, err := wrapped.Write([]byte("created"))
	if err != nil {
		t.Fatalf("Write() error = %v", err)
	}

	if n != len("created") {
		t.Errorf("Write() bytes = %d, want %d", n, len("created"))
	}
	if wrapped.status != http.StatusCreated {
		t.Errorf("status = %d, want %d", wrapped.status, http.StatusCreated)
	}
	if wrapped.bytes != len("created") {
		t.Errorf("bytes = %d, want %d", wrapped.bytes, len("created"))
	}
}

func TestResponseWriterDefaultsToOKOnWrite(t *testing.T) {
	t.Parallel()

	rec := httptest.NewRecorder()
	wrapped := &responseWriter{ResponseWriter: rec, status: http.StatusOK}

	if _, err := wrapped.Write([]byte("ok")); err != nil {
		t.Fatalf("Write() error = %v", err)
	}
	if wrapped.status != http.StatusOK {
		t.Errorf("status = %d, want %d", wrapped.status, http.StatusOK)
	}
}

type flushRecorder struct {
	*httptest.ResponseRecorder
	flushed bool
}

func (r *flushRecorder) Flush() {
	r.flushed = true
}

func TestResponseWriterFlush(t *testing.T) {
	t.Parallel()

	rec := &flushRecorder{ResponseRecorder: httptest.NewRecorder()}
	wrapped := &responseWriter{ResponseWriter: rec, status: http.StatusOK}

	wrapped.Flush()

	if !rec.flushed {
		t.Error("Flush() did not call underlying flusher")
	}
}

func TestServer_MCPEndpoint(t *testing.T) {
	t.Parallel()

	mcpServer := createTestMCPServer()
	srv := newTestServer(mcpServer, "test-secret")
	httpServer := httptest.NewServer(srv.httpServer.Handler)
	defer httpServer.Close()

	client := mcp.NewClient(&mcp.Implementation{
		Name:    "test-client",
		Version: "1.0.0",
	}, nil)
	transport := &mcp.SSEClientTransport{
		Endpoint: httpServer.URL + "/sse",
		HTTPClient: &http.Client{
			Transport: authTransport{token: "test-secret"},
		},
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	session, err := client.Connect(ctx, transport, nil)
	if err != nil {
		t.Fatalf("Connect() error = %v", err)
	}
	defer session.Close()

	if err := session.Ping(ctx, nil); err != nil {
		t.Fatalf("Ping() error = %v", err)
	}
}

func TestServer_UnknownEndpoint(t *testing.T) {
	t.Parallel()

	mcpServer := createTestMCPServer()
	srv := newTestServer(mcpServer, "test-secret")

	req := httptest.NewRequest(http.MethodGet, "/unknown", nil)
	rec := httptest.NewRecorder()
	srv.httpServer.Handler.ServeHTTP(rec, req)

	// OIDC handler returns 404 for unknown paths
	if rec.Code != http.StatusNotFound {
		t.Errorf("status code = %d, want %d", rec.Code, http.StatusNotFound)
	}
}

func TestServer_Shutdown(t *testing.T) {
	t.Parallel()

	mcpServer := createTestMCPServer()
	srv := newTestServer(mcpServer, "test-secret", WithAddr("localhost:0"))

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
	srv := newTestServer(mcpServer, "test-secret", WithAddr("localhost:0"))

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
	srv := newTestServer(mcpServer, "test-secret")

	req := newMCPRequest()
	// No Authorization header

	rec := httptest.NewRecorder()
	srv.httpServer.Handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("status code = %d, want %d", rec.Code, http.StatusUnauthorized)
	}

	wantChallenge := `resource_metadata="http://localhost:8080/.well-known/oauth-protected-resource"`
	if got := rec.Header().Get("WWW-Authenticate"); !strings.Contains(got, wantChallenge) {
		t.Errorf("WWW-Authenticate = %q, want to contain %q", got, wantChallenge)
	}
}

func TestServer_Auth_InvalidToken(t *testing.T) {
	t.Parallel()

	mcpServer := createTestMCPServer()
	srv := newTestServer(mcpServer, "test-secret")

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
	srv := newTestServer(mcpServer, "test-secret")

	req := newMCPRequest()
	req.Header.Set("Authorization", "Bearer test-secret")

	rec := httptest.NewRecorder()
	srv.httpServer.Handler.ServeHTTP(rec, req)

	// Auth succeeds, then the SSE handler rejects the incomplete POST because no session exists.
	if rec.Code != http.StatusBadRequest {
		t.Errorf("status code = %d, want %d", rec.Code, http.StatusBadRequest)
	}
}

func TestServer_ProtectedResourceMetadata(t *testing.T) {
	t.Parallel()

	mcpServer := createTestMCPServer()
	appURL := "https://api.example.com"
	srv := newTestServer(mcpServer, "test-secret", WithAppURL(appURL))

	req := httptest.NewRequest(http.MethodGet, "/.well-known/oauth-protected-resource", nil)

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

	// Validate fields - resource URL is from APPLICATION_URL config
	expectedResource := appURL + "/sse"
	if metadata.Resource != expectedResource {
		t.Errorf("resource = %q, want %q", metadata.Resource, expectedResource)
	}

	if metadata.ResourceName != "TrainingPeaks MCP Server" {
		t.Errorf("resource_name = %q, want %q", metadata.ResourceName, "TrainingPeaks MCP Server")
	}

	if len(metadata.BearerMethodsSupported) != 1 || metadata.BearerMethodsSupported[0] != "header" {
		t.Errorf("bearer_methods_supported = %v, want [header]", metadata.BearerMethodsSupported)
	}

	// Check authorization_servers is set
	if len(metadata.AuthorizationServers) != 1 || metadata.AuthorizationServers[0] != appURL {
		t.Errorf("authorization_servers = %v, want [%s]", metadata.AuthorizationServers, appURL)
	}

	for _, scope := range []string{"openid", "offline_access"} {
		if !contains(metadata.ScopesSupported, scope) {
			t.Errorf("scopes_supported = %v, want to contain %q", metadata.ScopesSupported, scope)
		}
	}
}

func TestServer_ProtectedResourceMetadata_CORS_Preflight(t *testing.T) {
	t.Parallel()

	mcpServer := createTestMCPServer()
	srv := newTestServer(mcpServer, "test-secret")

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

func TestServer_AuthorizationServerMetadata(t *testing.T) {
	t.Parallel()

	mcpServer := createTestMCPServer()
	appURL := "https://api.example.com"
	srv := newTestServer(mcpServer, "test-secret", WithAppURL(appURL))

	req := httptest.NewRequest(http.MethodGet, "/.well-known/oauth-authorization-server", nil)

	rec := httptest.NewRecorder()
	srv.httpServer.Handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("status code = %d, want %d", rec.Code, http.StatusOK)
	}

	contentType := rec.Header().Get("Content-Type")
	if contentType != "application/json" {
		t.Errorf("Content-Type = %q, want %q", contentType, "application/json")
	}

	cors := rec.Header().Get("Access-Control-Allow-Origin")
	if cors != "*" {
		t.Errorf("Access-Control-Allow-Origin = %q, want %q", cors, "*")
	}

	var metadata oauthex.AuthServerMeta
	if err := json.NewDecoder(rec.Body).Decode(&metadata); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if metadata.Issuer != appURL {
		t.Errorf("issuer = %q, want %q", metadata.Issuer, appURL)
	}
	if metadata.AuthorizationEndpoint != appURL+"/authorize" {
		t.Errorf("authorization_endpoint = %q, want %q", metadata.AuthorizationEndpoint, appURL+"/authorize")
	}
	if metadata.TokenEndpoint != appURL+"/token" {
		t.Errorf("token_endpoint = %q, want %q", metadata.TokenEndpoint, appURL+"/token")
	}
	if metadata.JWKSURI != appURL+"/.well-known/jwks.json" {
		t.Errorf("jwks_uri = %q, want %q", metadata.JWKSURI, appURL+"/.well-known/jwks.json")
	}

	if len(metadata.ResponseTypesSupported) != 1 || metadata.ResponseTypesSupported[0] != "code" {
		t.Errorf("response_types_supported = %v, want [code]", metadata.ResponseTypesSupported)
	}
	for _, grantType := range []string{"authorization_code", "refresh_token"} {
		if !contains(metadata.GrantTypesSupported, grantType) {
			t.Errorf("grant_types_supported = %v, want to contain %q", metadata.GrantTypesSupported, grantType)
		}
	}
	if len(metadata.TokenEndpointAuthMethodsSupported) != 1 || metadata.TokenEndpointAuthMethodsSupported[0] != "none" {
		t.Errorf("token_endpoint_auth_methods_supported = %v, want [none]", metadata.TokenEndpointAuthMethodsSupported)
	}
	if len(metadata.CodeChallengeMethodsSupported) != 1 || metadata.CodeChallengeMethodsSupported[0] != "S256" {
		t.Errorf("code_challenge_methods_supported = %v, want [S256]", metadata.CodeChallengeMethodsSupported)
	}
	for _, scope := range []string{"openid", "offline_access"} {
		if !contains(metadata.ScopesSupported, scope) {
			t.Errorf("scopes_supported = %v, want to contain %q", metadata.ScopesSupported, scope)
		}
	}
}

func contains(values []string, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}
