// Package server provides HTTP server support for the TrainingPeaks MCP application.
package server

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/luikyv/go-oidc/pkg/goidc"
	"github.com/modelcontextprotocol/go-sdk/auth"
	gomcp "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/modelcontextprotocol/go-sdk/oauthex"
	"github.com/rs/cors"
)

const maxLoggedErrorBodyBytes = 2048

// TokenValidator validates OAuth access tokens.
type TokenValidator interface {
	ValidateToken(ctx context.Context, token string) (*auth.TokenInfo, error)
}

// Server wraps an HTTP server serving MCP endpoints.
type Server struct {
	httpServer *http.Server
	logger     *slog.Logger
}

// config holds server configuration.
type config struct {
	addr       string
	appURL     string
	logger     *slog.Logger
	chromePath string
	sessionDir string
}

// Option configures the Server.
type Option func(*config)

// WithAddr sets the address for the HTTP server to listen on.
func WithAddr(addr string) Option {
	return func(c *config) { c.addr = addr }
}

// WithLogger sets the logger for the server.
func WithLogger(logger *slog.Logger) Option {
	return func(c *config) { c.logger = logger }
}

// WithSessionDir sets the directory where the /mcp endpoint persists
// per-credential TrainingPeaks tokens across restarts.
func WithSessionDir(dir string) Option {
	return func(c *config) { c.sessionDir = dir }
}

// WithAppURL sets the public URL of the application.
// This is used for OAuth metadata endpoints.
func WithAppURL(url string) Option {
	return func(c *config) { c.appURL = url }
}

// WithChromePath sets the path to the Chrome executable used by the /mcp
// endpoint when logging in per-request credentials.
func WithChromePath(path string) Option {
	return func(c *config) { c.chromePath = path }
}

// protectedResourceMetadataHandler returns a handler that serves OAuth 2.0
// Protected Resource Metadata (RFC 9728).
func protectedResourceMetadataHandler(appURL string) http.Handler {
	metadata := &oauthex.ProtectedResourceMetadata{
		Resource:               appURL + "/sse",
		AuthorizationServers:   []string{appURL}, // Points to OIDC provider
		ScopesSupported:        []string{"openid", "offline_access"},
		BearerMethodsSupported: []string{"header"},
		ResourceName:           "TrainingPeaks MCP Server",
	}
	return auth.ProtectedResourceMetadataHandler(metadata)
}

// authorizationServerMetadataHandler returns a handler that serves OAuth 2.0
// Authorization Server Metadata (RFC 8414).
func authorizationServerMetadataHandler(issuerURL, endpointBaseURL string) http.Handler {
	metadata := &oauthex.AuthServerMeta{
		Issuer:                            issuerURL,
		AuthorizationEndpoint:             endpointBaseURL + "/authorize",
		TokenEndpoint:                     endpointBaseURL + "/token",
		JWKSURI:                           endpointBaseURL + "/.well-known/jwks.json",
		ResponseTypesSupported:            []string{"code"},
		GrantTypesSupported:               []string{"authorization_code", "refresh_token"},
		TokenEndpointAuthMethodsSupported: []string{"none"},
		CodeChallengeMethodsSupported:     []string{"S256"},
		ScopesSupported:                   []string{"openid", "offline_access"},
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Content-Type", "application/json")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		if err := json.NewEncoder(w).Encode(metadata); err != nil {
			http.Error(w, "failed to encode metadata", http.StatusInternalServerError)
		}
	})
}

// tokenVerifier adapts TokenValidator to auth.TokenVerifier, adding request logging.
func tokenVerifier(v TokenValidator, logger *slog.Logger) auth.TokenVerifier {
	return func(ctx context.Context, token string, req *http.Request) (*auth.TokenInfo, error) {
		if token == "" {
			return nil, fmt.Errorf("%w: no token provided", auth.ErrInvalidToken)
		}

		info, err := v.ValidateToken(ctx, token)
		if err != nil {
			logger.Warn("bearer token validation failed",
				"method", req.Method,
				"path", req.URL.Path,
				"error", err,
			)
			return nil, fmt.Errorf("%w: %v", auth.ErrInvalidToken, err)
		}

		return info, nil
	}
}

// OIDCLoggingMiddleware logs requests handled by the go-oidc provider.
func OIDCLoggingMiddleware(logger *slog.Logger) goidc.MiddlewareFunc {
	logger = logger.With("component", "oidc")
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			wrapped := &responseWriter{ResponseWriter: w, status: http.StatusOK}

			next.ServeHTTP(wrapped, r)

			logger.Info("oidc request completed",
				"method", r.Method,
				"path", r.URL.Path,
				"status", wrapped.status,
				"bytes", wrapped.bytes,
				"duration", time.Since(start),
				"error_body", wrapped.errorBody(),
			)
		})
	}
}

func requestLoggingMiddleware(component string, logger *slog.Logger) func(http.Handler) http.Handler {
	logger = logger.With("component", component)
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			wrapped := &responseWriter{ResponseWriter: w, status: http.StatusOK}

			next.ServeHTTP(wrapped, r)

			logger.Info("request completed",
				"method", r.Method,
				"path", r.URL.Path,
				"status", wrapped.status,
				"bytes", wrapped.bytes,
				"duration", time.Since(start),
				"error_body", wrapped.errorBody(),
			)
		})
	}
}

// slogPrintfLogger adapts slog to libraries that accept a Printf-style logger.
type slogPrintfLogger struct {
	logger *slog.Logger
}

func (l slogPrintfLogger) Printf(format string, args ...any) {
	l.logger.Debug(fmt.Sprintf(format, args...))
}

// responseWriter wraps http.ResponseWriter to capture status code.
type responseWriter struct {
	http.ResponseWriter
	status      int
	bytes       int
	wroteHeader bool
	body        bytes.Buffer
	truncated   bool
}

func (rw *responseWriter) Write(b []byte) (int, error) {
	if !rw.wroteHeader {
		rw.WriteHeader(http.StatusOK)
	}
	rw.captureErrorBody(b)
	n, err := rw.ResponseWriter.Write(b)
	rw.bytes += n
	return n, err
}

func (rw *responseWriter) WriteHeader(code int) {
	if rw.wroteHeader {
		return
	}
	rw.wroteHeader = true
	rw.status = code
	rw.ResponseWriter.WriteHeader(code)
}

func (rw *responseWriter) captureErrorBody(b []byte) {
	if rw.status < http.StatusBadRequest || len(b) == 0 || rw.body.Len() >= maxLoggedErrorBodyBytes {
		return
	}
	remaining := maxLoggedErrorBodyBytes - rw.body.Len()
	if len(b) > remaining {
		b = b[:remaining]
		rw.truncated = true
	}
	rw.body.Write(b)
}

func (rw *responseWriter) errorBody() string {
	if rw.status < http.StatusBadRequest || rw.body.Len() == 0 {
		return ""
	}
	if rw.truncated {
		return rw.body.String() + "...(truncated)"
	}
	return rw.body.String()
}

// Flush implements http.Flusher (required for SSE streaming).
func (rw *responseWriter) Flush() {
	if f, ok := rw.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

// Unwrap returns the underlying ResponseWriter (for middleware compatibility).
func (rw *responseWriter) Unwrap() http.ResponseWriter {
	return rw.ResponseWriter
}

// NewServer creates a new HTTP server with MCP and OIDC endpoints registered.
// The tokenValidator is used to validate OAuth access tokens for the MCP endpoint.
// The oidcHandler serves the OIDC discovery and token endpoints.
func NewServer(mcpServer *gomcp.Server, tokenValidator TokenValidator, oidcHandler http.Handler, opts ...Option) *Server {
	cfg := &config{
		addr:   ":8080",
		logger: slog.Default(),
	}

	for _, opt := range opts {
		opt(cfg)
	}

	// OAuth-protected MCP endpoint. Served over the streamable HTTP transport in
	// stateful mode (the default): Claude Desktop opens a GET SSE stream for
	// server notifications after initialize, and treats the 405 that stateless
	// mode returns for GET as a failed connection — so stateless is NOT an
	// option here. Sessions are in-memory; after a restart clients get a 404
	// for the stale session and re-initialize automatically per the MCP spec.
	sseHandler := gomcp.NewStreamableHTTPHandler(func(r *http.Request) *gomcp.Server {
		return mcpServer
	}, nil)

	// Wrap MCP handler with OAuth token validation middleware
	authMiddleware := auth.RequireBearerToken(
		tokenVerifier(tokenValidator, cfg.logger.With("component", "auth")),
		&auth.RequireBearerTokenOptions{
			ResourceMetadataURL: cfg.appURL + "/.well-known/oauth-protected-resource",
		},
	)

	// CORS configuration for SSE endpoint (allows browser-based clients like
	// MCP Inspector). Credentials are intentionally not allowed: auth uses
	// bearer tokens in the Authorization header, and combining wildcard
	// origins with credentials would let any website send cookie-authenticated
	// cross-origin requests.
	sseCORS := cors.New(cors.Options{
		AllowedOrigins: []string{"*"},
		AllowedMethods: []string{"GET", "POST", "DELETE", "OPTIONS"},
		AllowedHeaders: []string{"Authorization", "Content-Type", "Mcp-Session-Id", "Mcp-Protocol-Version"},
		ExposedHeaders: []string{"WWW-Authenticate"},
		Logger:         slogPrintfLogger{logger: cfg.logger.With("component", "cors", "endpoint", "sse")},
	})

	// CORS for the /mcp streamable endpoint. Mirrors the SSE config: bearer/basic
	// credentials travel in the Authorization header, so credentials are not
	// allowed to avoid cookie-authenticated cross-origin requests.
	mcpCORS := cors.New(cors.Options{
		AllowedOrigins: []string{"*"},
		AllowedMethods: []string{"GET", "POST", "DELETE", "OPTIONS"},
		AllowedHeaders: []string{"Authorization", "Content-Type", "Mcp-Session-Id", "Mcp-Protocol-Version"},
		ExposedHeaders: []string{"WWW-Authenticate"},
		Logger:         slogPrintfLogger{logger: cfg.logger.With("component", "cors", "endpoint", "mcp")},
	})

	oidcCORS := cors.New(cors.Options{
		AllowedOrigins: []string{"*"},
		AllowedMethods: []string{
			http.MethodHead,
			http.MethodGet,
			http.MethodPost,
			http.MethodPut,
			http.MethodPatch,
			http.MethodDelete,
		},
		AllowedHeaders:   []string{"*"},
		AllowCredentials: false,
		Logger:           slogPrintfLogger{logger: cfg.logger.With("component", "cors", "endpoint", "oidc")},
	})

	// Register endpoints
	// IMPORTANT: Register specific routes BEFORE the catch-all OIDC handler
	mux := http.NewServeMux()

	mux.Handle("/sse", requestLoggingMiddleware("sse", cfg.logger)(sseCORS.Handler(authMiddleware(sseHandler))))

	// /mcp: streamable HTTP endpoint where each request brings its own
	// TrainingPeaks credentials via HTTP Basic auth (no OAuth layer).
	mcpProvider := newMCPProvider(cfg.logger.With("component", "mcp"), cfg.chromePath, cfg.sessionDir)
	mux.Handle("/mcp", requestLoggingMiddleware("mcp", cfg.logger)(mcpCORS.Handler(mcpProvider.handler())))

	mux.Handle("/.well-known/oauth-protected-resource", protectedResourceMetadataHandler(cfg.appURL))
	mux.Handle("/.well-known/oauth-authorization-server", authorizationServerMetadataHandler(cfg.appURL, cfg.appURL))

	// Health check endpoint (no auth required)
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	// Mount OIDC handler LAST with CORS support - it serves:
	// /.well-known/openid-configuration, /.well-known/jwks.json, /authorize, /token
	mux.Handle("/", oidcCORS.Handler(oidcHandler))

	return &Server{
		httpServer: &http.Server{
			Addr: cfg.addr,
			// Request bodies are small JSON-RPC messages; cap them so a
			// misbehaving client cannot exhaust memory. Response streaming
			// (SSE) is unaffected — this limits request bodies only.
			Handler: http.MaxBytesHandler(mux, 10<<20),
			// Guard against slow-header connections. WriteTimeout stays 0:
			// it would kill long-lived streaming responses.
			ReadHeaderTimeout: 10 * time.Second,
			IdleTimeout:       2 * time.Minute,
		},
		logger: cfg.logger,
	}
}

// ListenAndServe starts the HTTP server.
func (s *Server) ListenAndServe() error {
	return s.httpServer.ListenAndServe()
}

// Shutdown gracefully shuts down the server without interrupting active connections.
func (s *Server) Shutdown(ctx context.Context) error {
	return s.httpServer.Shutdown(ctx)
}

// Close immediately closes the server.
func (s *Server) Close() error {
	return s.httpServer.Close()
}
