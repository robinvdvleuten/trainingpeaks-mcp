package server

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/auth"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/modelcontextprotocol/go-sdk/oauthex"
)

// mockAuthServer simulates the built-in OAuth server (implements both
// TokenValidator and http.Handler).
type mockAuthServer struct {
	validToken string
	subject    string
	issuer     string
}

func (m *mockAuthServer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNotFound)
	fmt.Fprint(w, "auth:"+r.URL.Path)
}

func (m *mockAuthServer) AuthorizationServers() []string {
	if m.issuer != "" {
		return []string{m.issuer}
	}
	return nil
}

func (m *mockAuthServer) ValidateToken(_ context.Context, token string) (*auth.TokenInfo, error) {
	if token == m.validToken {
		return &auth.TokenInfo{
			UserID:     m.subject,
			Expiration: time.Now().Add(time.Hour),
			Scopes:     []string{"openid"},
		}, nil
	}
	return nil, errors.New("invalid token")
}

// mockExternalValidator simulates an external OIDC verifier (implements
// TokenValidator ONLY, not http.Handler).
type mockExternalValidator struct {
	issuer     string
	validToken string
}

func (m *mockExternalValidator) AuthorizationServers() []string {
	return []string{m.issuer}
}

func (m *mockExternalValidator) ValidateToken(_ context.Context, token string) (*auth.TokenInfo, error) {
	if token == m.validToken {
		return &auth.TokenInfo{
			UserID:     "external-user",
			Expiration: time.Now().Add(time.Hour),
			Scopes:     []string{"openid"},
		}, nil
	}
	return nil, errors.New("invalid external token")
}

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

func newMCPRequest() *http.Request {
	return newMCPRequestTo(MCPPath)
}

type authTransport struct {
	token string
}

func (t authTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	req.Header.Set("Authorization", "Bearer "+t.token)
	return http.DefaultTransport.RoundTrip(req)
}

func newTestServer(mcpServer *mcp.Server, validToken string, opts ...Option) *http.Server {
	return newTestServerAt("http://localhost:8080", mcpServer, validToken, opts...)
}

func newTestServerAt(appURL string, mcpServer *mcp.Server, validToken string, opts ...Option) *http.Server {
	authServer := &mockAuthServer{
		validToken: validToken,
		subject:    "test-user",
		issuer:     appURL,
	}
	return NewServer(appURL, mcpServer, authServer, opts...)
}

func TestRequestLoggingMiddleware_LogsJSONErrorBody(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&buf, nil))
	handler := requestLoggingMiddleware("oauth", logger)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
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
	handler := requestLoggingMiddleware("mcp", logger)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "bad session", http.StatusBadRequest)
	}))

	req := httptest.NewRequest(http.MethodPost, "/mcp", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	logs := buf.String()
	for _, want := range []string{
		"request completed",
		"component=mcp",
		"method=POST",
		"path=/mcp",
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
	verifier := tokenVerifier(&mockAuthServer{validToken: "valid"}, logger)

	req := httptest.NewRequest(http.MethodPost, "/mcp", nil)
	_, err := verifier(req.Context(), "secret-token-value", req)
	if err == nil {
		t.Fatal("verifier returned nil error, want invalid token error")
	}

	logs := buf.String()
	for _, want := range []string{
		"bearer token validation failed",
		"method=POST",
		"path=/mcp",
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

func TestRequestLoggingMiddleware_LogsStatusAndBytes(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name    string
		handler http.HandlerFunc
		want    []string
	}{
		{"explicit status", func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte("created"))
		}, []string{"status=201", "bytes=7"}},
		{"implicit status", func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte("ok"))
		}, []string{"status=200", "bytes=2"}},
	} {
		var buf bytes.Buffer
		logger := slog.New(slog.NewTextHandler(&buf, nil))
		requestLoggingMiddleware("mcp", logger)(tc.handler).ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/mcp", nil))
		for _, want := range tc.want {
			if !strings.Contains(buf.String(), want) {
				t.Errorf("%s: logs = %q, want to contain %q", tc.name, buf.String(), want)
			}
		}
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
	httpServer := httptest.NewServer(srv.Handler)
	defer httpServer.Close()

	client := mcp.NewClient(&mcp.Implementation{
		Name:    "test-client",
		Version: "1.0.0",
	}, nil)
	transport := &mcp.StreamableClientTransport{
		Endpoint: httpServer.URL + MCPPath,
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

func TestServer_Auth_NoToken(t *testing.T) {
	t.Parallel()

	srv := newTestServer(createTestMCPServer(), "test-secret")
	rec := httptest.NewRecorder()
	srv.Handler.ServeHTTP(rec, newMCPRequest())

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

	srv := newTestServer(createTestMCPServer(), "test-secret")
	req := newMCPRequest()
	req.Header.Set("Authorization", "Bearer wrong-token")
	rec := httptest.NewRecorder()
	srv.Handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("status code = %d, want %d", rec.Code, http.StatusUnauthorized)
	}
}

func TestServer_Auth_ValidToken(t *testing.T) {
	t.Parallel()

	srv := newTestServer(createTestMCPServer(), "test-secret")
	req := newMCPRequest()
	req.Header.Set("Authorization", "Bearer test-secret")
	rec := httptest.NewRecorder()
	srv.Handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("status code = %d, want %d", rec.Code, http.StatusOK)
	}
}

func TestServer_ProtectedResourceMetadata(t *testing.T) {
	t.Parallel()

	appURL := "https://api.example.com"
	srv := newTestServerAt(appURL, createTestMCPServer(), "test-secret")

	rec := httptest.NewRecorder()
	srv.Handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/.well-known/oauth-protected-resource", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status code = %d, want %d", rec.Code, http.StatusOK)
	}
	if rec.Header().Get("Content-Type") != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", rec.Header().Get("Content-Type"))
	}

	var metadata oauthex.ProtectedResourceMetadata
	if err := json.NewDecoder(rec.Body).Decode(&metadata); err != nil {
		t.Fatalf("decode metadata: %v", err)
	}

	if metadata.Resource != appURL+MCPPath {
		t.Errorf("resource = %q, want %q", metadata.Resource, appURL+MCPPath)
	}
	if len(metadata.AuthorizationServers) != 1 || metadata.AuthorizationServers[0] != appURL {
		t.Errorf("authorization_servers = %v, want [%s]", metadata.AuthorizationServers, appURL)
	}
	for _, scope := range []string{"openid", "offline_access"} {
		if !slices.Contains(metadata.ScopesSupported, scope) {
			t.Errorf("scopes_supported = %v, want %q", metadata.ScopesSupported, scope)
		}
	}
}

func TestServer_ExternalOIDCMode(t *testing.T) {
	t.Parallel()

	ext := &mockExternalValidator{
		issuer:     "https://idp.example.com",
		validToken: "ext-jwt",
	}
	srv := NewServer("https://mcp.example.com", createTestMCPServer(), ext)

	// Protected resource metadata advertises the external issuer.
	metaRec := httptest.NewRecorder()
	srv.Handler.ServeHTTP(metaRec, httptest.NewRequest(http.MethodGet, "/.well-known/oauth-protected-resource", nil))
	var metadata oauthex.ProtectedResourceMetadata
	if err := json.NewDecoder(metaRec.Body).Decode(&metadata); err != nil {
		t.Fatalf("decode metadata: %v", err)
	}
	if len(metadata.AuthorizationServers) != 1 || metadata.AuthorizationServers[0] != "https://idp.example.com" {
		t.Errorf("authorization_servers = %v, want [https://idp.example.com]", metadata.AuthorizationServers)
	}

	// Built-in OAuth endpoints are NOT mounted in external mode.
	authRec := httptest.NewRecorder()
	srv.Handler.ServeHTTP(authRec, httptest.NewRequest(http.MethodGet, "/authorize", nil))
	if authRec.Code != http.StatusNotFound {
		t.Errorf("GET /authorize = %d, want 404 in external mode", authRec.Code)
	}

	// Valid external bearer token accesses /mcp.
	req := newMCPRequest()
	req.Header.Set("Authorization", "Bearer ext-jwt")
	mcpRec := httptest.NewRecorder()
	srv.Handler.ServeHTTP(mcpRec, req)
	if mcpRec.Code != http.StatusOK {
		t.Errorf("POST /mcp with external token = %d, want 200", mcpRec.Code)
	}
}

func TestServer_OtherPathsGoToAuthServerWithCORS(t *testing.T) {
	t.Parallel()

	srv := newTestServer(createTestMCPServer(), "test-secret")

	req := httptest.NewRequest(http.MethodGet, "/.well-known/oauth-authorization-server", nil)
	req.Header.Set("Origin", "https://claude.ai")
	rec := httptest.NewRecorder()
	srv.Handler.ServeHTTP(rec, req)

	if got := rec.Body.String(); got != "auth:/.well-known/oauth-authorization-server" {
		t.Errorf("body = %q, want the auth server's response", got)
	}
	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "*" {
		t.Errorf("Access-Control-Allow-Origin = %q, want *", got)
	}
}

func TestServer_CORS_Preflight(t *testing.T) {
	t.Parallel()

	srv := newTestServer(createTestMCPServer(), "test-secret")

	req := httptest.NewRequest(http.MethodOptions, MCPPath, nil)
	req.Header.Set("Origin", "https://inspector.example.com")
	req.Header.Set("Access-Control-Request-Method", "POST")
	req.Header.Set("Access-Control-Request-Headers", "Authorization, Content-Type")
	rec := httptest.NewRecorder()
	srv.Handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNoContent)
	}
	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "*" {
		t.Errorf("Access-Control-Allow-Origin = %q, want *", got)
	}
	if got := rec.Header().Get("Access-Control-Allow-Headers"); !strings.Contains(got, "Mcp-Session-Id") {
		t.Errorf("Access-Control-Allow-Headers = %q, want Mcp-Session-Id", got)
	}
	if got := rec.Header().Get("Access-Control-Allow-Credentials"); got != "" {
		t.Errorf("Access-Control-Allow-Credentials = %q, want empty", got)
	}
}
