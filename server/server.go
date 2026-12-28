// Package server provides HTTP server support for the TrainingPeaks MCP application.
package server

import (
	"bytes"
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/auth"
	gomcp "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/modelcontextprotocol/go-sdk/oauthex"
	"github.com/robinvdvleuten/trainingpeaks-mcp/oauth"
)

const maxLoggedErrorBodyBytes = 2048

// AuthServer is the OAuth authorization server guarding /sse: it serves its own
// endpoints and validates the access tokens it issued.
type AuthServer interface {
	http.Handler
	ValidateToken(ctx context.Context, token string) (*auth.TokenInfo, error)
}

// SSEPath is the OAuth-protected MCP endpoint; the protected-resource metadata
// names it as the resource.
const SSEPath = "/sse"

type config struct {
	logger *slog.Logger
}

// Option configures NewServer.
type Option func(*config)

// WithLogger sets the logger for the server.
func WithLogger(logger *slog.Logger) Option {
	return func(c *config) { c.logger = logger }
}

// protectedResourceMetadataHandler returns a handler that serves OAuth 2.0
// Protected Resource Metadata (RFC 9728).
func protectedResourceMetadataHandler(appURL string) http.Handler {
	metadata := &oauthex.ProtectedResourceMetadata{
		Resource:               appURL + SSEPath,
		AuthorizationServers:   []string{appURL},
		ScopesSupported:        oauth.Scopes,
		BearerMethodsSupported: []string{"header"},
		ResourceName:           "TrainingPeaks MCP Server",
	}
	return auth.ProtectedResourceMetadataHandler(metadata)
}

// tokenVerifier adapts AuthServer to auth.TokenVerifier, adding request logging.
func tokenVerifier(v AuthServer, logger *slog.Logger) auth.TokenVerifier {
	return func(ctx context.Context, token string, req *http.Request) (*auth.TokenInfo, error) {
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

// corsMiddleware allows browser-based clients from any origin without
// credentials (auth travels in the Authorization header, never cookies).
// allowHeaders "*" echoes Access-Control-Request-Headers on preflight.
func corsMiddleware(allowMethods, allowHeaders, exposeHeaders string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("Origin") != "" {
				h := w.Header()
				h.Set("Access-Control-Allow-Origin", "*")
				if r.Method == http.MethodOptions && r.Header.Get("Access-Control-Request-Method") != "" {
					h.Set("Access-Control-Allow-Methods", allowMethods)
					if allowHeaders == "*" {
						if reqHeaders := r.Header.Get("Access-Control-Request-Headers"); reqHeaders != "" {
							h.Set("Access-Control-Allow-Headers", reqHeaders)
						}
					} else if allowHeaders != "" {
						h.Set("Access-Control-Allow-Headers", allowHeaders)
					}
					w.WriteHeader(http.StatusNoContent)
					return
				}
				if exposeHeaders != "" {
					h.Set("Access-Control-Expose-Headers", exposeHeaders)
				}
			}
			next.ServeHTTP(w, r)
		})
	}
}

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

// NewServer creates the HTTP server: /sse serves sseServer to clients holding
// an access token from authServer, and every other path goes to authServer.
// appURL is the public URL clients reach the server at; OAuth metadata is
// built from it. The caller sets Addr on the returned server.
func NewServer(appURL string, sseServer *gomcp.Server, authServer AuthServer, opts ...Option) *http.Server {
	cfg := &config{logger: slog.Default()}

	for _, opt := range opts {
		opt(cfg)
	}

	// Served over the streamable HTTP transport in stateful mode (the
	// default): Claude Desktop opens a GET SSE stream for server notifications
	// after initialize, and treats the 405 that stateless mode returns for GET
	// as a failed connection — so stateless is NOT an option here. Sessions are
	// in-memory; after a restart clients get a 404 for the stale session and
	// re-initialize automatically per the MCP spec.
	sseHandler := gomcp.NewStreamableHTTPHandler(func(r *http.Request) *gomcp.Server {
		return sseServer
	}, nil)

	requireToken := auth.RequireBearerToken(
		tokenVerifier(authServer, cfg.logger.With("component", "auth")),
		&auth.RequireBearerTokenOptions{
			ResourceMetadataURL: appURL + "/.well-known/oauth-protected-resource",
		},
	)

	mcpCORS := corsMiddleware(
		strings.Join([]string{http.MethodGet, http.MethodPost, http.MethodDelete, http.MethodOptions}, ", "),
		"Authorization, Content-Type, Mcp-Session-Id, Mcp-Protocol-Version",
		"WWW-Authenticate",
	)
	oidcCORS := corsMiddleware(
		strings.Join([]string{http.MethodHead, http.MethodGet, http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete}, ", "),
		"*",
		"",
	)

	mux := http.NewServeMux()
	mux.Handle(SSEPath, requestLoggingMiddleware("sse", cfg.logger)(mcpCORS(requireToken(sseHandler))))

	mux.Handle("/.well-known/oauth-protected-resource", protectedResourceMetadataHandler(appURL))

	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	mux.Handle("/", requestLoggingMiddleware("oidc", cfg.logger)(oidcCORS(authServer)))

	return &http.Server{
		// Request bodies are small JSON-RPC messages; cap them so a
		// misbehaving client cannot exhaust memory. Response streaming
		// (SSE) is unaffected — this limits request bodies only.
		Handler: http.MaxBytesHandler(mux, 10<<20),
		// Guard against slow-header connections. WriteTimeout stays 0:
		// it would kill long-lived streaming responses.
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       2 * time.Minute,
	}
}
