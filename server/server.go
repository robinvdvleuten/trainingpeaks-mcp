// Package server provides HTTP server support for the TrainingPeaks MCP application.
package server

import (
	"context"
	"crypto/subtle"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/modelcontextprotocol/go-sdk/auth"
	gomcp "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/modelcontextprotocol/go-sdk/oauthex"
)

// Server wraps an HTTP server serving MCP endpoints.
type Server struct {
	httpServer *http.Server
	logger     *slog.Logger
}

// config holds server configuration.
type config struct {
	addr           string
	logger         *slog.Logger
	sessionTimeout time.Duration
	authToken      string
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

// WithAuthToken enables bearer token authentication.
// When set, all requests to /mcp must include "Authorization: Bearer <token>".
func WithAuthToken(token string) Option {
	return func(c *config) { c.authToken = token }
}

// getBaseURL extracts the base URL from an incoming request.
func getBaseURL(r *http.Request) string {
	scheme := "http"
	if r.TLS != nil {
		scheme = "https"
	}
	// Check X-Forwarded-Proto header for reverse proxies
	if proto := r.Header.Get("X-Forwarded-Proto"); proto != "" {
		scheme = proto
	}
	return fmt.Sprintf("%s://%s", scheme, r.Host)
}

// protectedResourceMetadataHandler returns a handler that serves OAuth 2.0
// Protected Resource Metadata (RFC 9728) with the resource URL derived from
// the incoming request.
func protectedResourceMetadataHandler(resourcePath string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		metadata := &oauthex.ProtectedResourceMetadata{
			Resource:               getBaseURL(r) + resourcePath,
			BearerMethodsSupported: []string{"header"},
			ResourceName:           "TrainingPeaks MCP Server",
		}
		auth.ProtectedResourceMetadataHandler(metadata).ServeHTTP(w, r)
	})
}

// staticTokenVerifier creates a TokenVerifier for a static bearer token.
// Uses constant-time comparison to prevent timing attacks.
func staticTokenVerifier(expectedToken string) auth.TokenVerifier {
	expected := []byte(expectedToken)

	return func(ctx context.Context, token string, req *http.Request) (*auth.TokenInfo, error) {
		// ConstantTimeCompare handles length differences (returns 0 if lengths differ)
		if subtle.ConstantTimeCompare([]byte(token), expected) != 1 {
			return nil, fmt.Errorf("%w: invalid token", auth.ErrInvalidToken)
		}

		return &auth.TokenInfo{
			// Static tokens never expire - set far future expiration
			// The SDK checks expiration, so we must provide a valid future time
			Expiration: time.Now().Add(365 * 24 * time.Hour),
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

// NewServer creates a new HTTP server with MCP endpoints registered.
func NewServer(mcpServer *gomcp.Server, opts ...Option) *Server {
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
		SessionTimeout: cfg.sessionTimeout,
		Logger:         cfg.logger,
	})

	// Wrap MCP handler with auth middleware
	authMiddleware := auth.RequireBearerToken(
		staticTokenVerifier(cfg.authToken),
		nil, // No scopes required for static token
	)

	// Register endpoints - auth only on /mcp, other endpoints can be public
	mux := http.NewServeMux()
	mux.Handle("/mcp", authMiddleware(mcpHandler))
	mux.Handle("/.well-known/oauth-protected-resource", protectedResourceMetadataHandler("/mcp"))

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
