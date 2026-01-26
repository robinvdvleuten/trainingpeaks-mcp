// Package server provides HTTP server support for the TrainingPeaks MCP application.
package server

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/modelcontextprotocol/go-sdk/auth"
	gomcp "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/modelcontextprotocol/go-sdk/oauthex"
	"github.com/rs/cors"
)

// TokenValidator validates OAuth access tokens.
type TokenValidator interface {
	ValidateToken(ctx context.Context, token string) (*TokenInfo, error)
}

// TokenInfo contains validated token information.
type TokenInfo struct {
	Subject    string
	Expiration time.Time
	Scopes     string
}

// Server wraps an HTTP server serving MCP endpoints.
type Server struct {
	httpServer *http.Server
	logger     *slog.Logger
}

// config holds server configuration.
type config struct {
	addr           string
	appURL         string
	logger         *slog.Logger
	sessionTimeout time.Duration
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

// WithSessionTimeout sets the session timeout for MCP connections.
func WithSessionTimeout(timeout time.Duration) Option {
	return func(c *config) { c.sessionTimeout = timeout }
}

// WithAppURL sets the public URL of the application.
// This is used for OAuth metadata endpoints.
func WithAppURL(url string) Option {
	return func(c *config) { c.appURL = url }
}

// protectedResourceMetadataHandler returns a handler that serves OAuth 2.0
// Protected Resource Metadata (RFC 9728).
func protectedResourceMetadataHandler(appURL string) http.Handler {
	metadata := &oauthex.ProtectedResourceMetadata{
		Resource:               appURL + "/mcp",
		AuthorizationServers:   []string{appURL}, // Points to OIDC provider
		ScopesSupported:        []string{"openid"},
		BearerMethodsSupported: []string{"header"},
		ResourceName:           "TrainingPeaks MCP Server",
	}
	return auth.ProtectedResourceMetadataHandler(metadata)
}

// tokenValidatorAdapter adapts TokenValidator to auth.TokenVerifier.
func tokenValidatorAdapter(v TokenValidator) auth.TokenVerifier {
	return func(ctx context.Context, token string, req *http.Request) (*auth.TokenInfo, error) {
		if token == "" {
			return nil, fmt.Errorf("%w: no token provided", auth.ErrInvalidToken)
		}

		info, err := v.ValidateToken(ctx, token)
		if err != nil {
			return nil, fmt.Errorf("%w: %v", auth.ErrInvalidToken, err)
		}

		return &auth.TokenInfo{
			Expiration: info.Expiration,
			UserID:     info.Subject,
		}, nil
	}
}

// loggingMiddleware logs HTTP requests and responses.
func loggingMiddleware(logger *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		// Log request immediately (important for SSE which may run for hours)
		logger.Info("request",
			"method", r.Method,
			"path", r.URL.Path,
		)

		// Wrap ResponseWriter to capture status code
		wrapped := &responseWriter{ResponseWriter: w, status: http.StatusOK}

		next.ServeHTTP(wrapped, r)

		// Log response when complete
		logger.Info("response",
			"method", r.Method,
			"path", r.URL.Path,
			"status", wrapped.status,
			"duration", time.Since(start),
		)
	})
}

// responseWriter wraps http.ResponseWriter to capture status code.
type responseWriter struct {
	http.ResponseWriter
	status int
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.status = code
	rw.ResponseWriter.WriteHeader(code)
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
		addr:           ":8080",
		logger:         slog.Default(),
		sessionTimeout: 5 * time.Minute,
	}

	for _, opt := range opts {
		opt(cfg)
	}

	// Create MCP handler
	mcpHandler := gomcp.NewStreamableHTTPHandler(func(r *http.Request) *gomcp.Server {
		return mcpServer
	}, &gomcp.StreamableHTTPOptions{
		// Stateless mode treats each request independently, avoiding session initialization issues
		Stateless: true,
		Logger:    cfg.logger,
	})

	// Wrap MCP handler with OAuth token validation middleware
	authMiddleware := auth.RequireBearerToken(
		tokenValidatorAdapter(tokenValidator),
		&auth.RequireBearerTokenOptions{
			ResourceMetadataURL: "/.well-known/oauth-protected-resource",
		},
	)

	// CORS configuration for MCP endpoint (allows browser-based clients like MCP Inspector)
	mcpCORS := cors.New(cors.Options{
		AllowOriginFunc:  func(origin string) bool { return true },
		AllowedMethods:   []string{"GET", "POST", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Authorization", "Content-Type", "Mcp-Session-Id", "Mcp-Protocol-Version"},
		ExposedHeaders:   []string{"WWW-Authenticate"},
		AllowCredentials: true,
	})

	// MCP handler with CORS wrapping auth
	mcpWithCORSAndAuth := mcpCORS.Handler(authMiddleware(mcpHandler))

	// Register endpoints
	// IMPORTANT: Register specific routes BEFORE the catch-all OIDC handler
	mux := http.NewServeMux()

	mux.Handle("/mcp", mcpWithCORSAndAuth)
	mux.Handle("/.well-known/oauth-protected-resource", protectedResourceMetadataHandler(cfg.appURL))

	// Health check endpoint (no auth required)
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	// CORS handler for OIDC endpoints
	corsHandler := cors.AllowAll().Handler(oidcHandler)

	// Mount OIDC handler LAST with CORS support - it serves:
	// /.well-known/openid-configuration, /.well-known/jwks.json, /authorize, /token
	mux.Handle("/", corsHandler)

	return &Server{
		httpServer: &http.Server{
			Addr:    cfg.addr,
			Handler: loggingMiddleware(cfg.logger, mux),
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
