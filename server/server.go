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

// MCPPath is the OAuth-protected Streamable HTTP MCP endpoint; the
// protected-resource metadata names it as the resource.
const MCPPath = "/mcp"

// TokenValidator validates Bearer tokens guarding /mcp and reports the
// authorization server URL(s) advertised in RFC 9728 metadata. If a validator
// also implements http.Handler (as the built-in oauth.Provider does), its
// endpoints are mounted at "/".
type TokenValidator interface {
	ValidateToken(ctx context.Context, token string) (*auth.TokenInfo, error)
	AuthorizationServers() []string
}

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
func protectedResourceMetadataHandler(appURL string, authServers []string) http.Handler {
	metadata := &oauthex.ProtectedResourceMetadata{
		Resource:               appURL + MCPPath,
		AuthorizationServers:   authServers,
		ScopesSupported:        oauth.Scopes,
		BearerMethodsSupported: []string{"header"},
		ResourceName:           "TrainingPeaks MCP Server",
	}
	return auth.ProtectedResourceMetadataHandler(metadata)
}

// tokenVerifier adapts TokenValidator to auth.TokenVerifier, adding request logging.
func tokenVerifier(v TokenValidator, logger *slog.Logger) auth.TokenVerifier {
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

// Flush implements http.Flusher (required for streaming responses).
func (rw *responseWriter) Flush() {
	if f, ok := rw.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

// Unwrap returns the underlying ResponseWriter (for middleware compatibility).
func (rw *responseWriter) Unwrap() http.ResponseWriter {
	return rw.ResponseWriter
}

// NewServer creates the HTTP server: /mcp serves mcpServer to clients holding
// an access token accepted by validator. If validator also implements
// http.Handler (the built-in OAuth server), it is mounted at "/".
// appURL is the public URL clients reach the server at; Protected Resource
// Metadata is built from it. The caller sets Addr on the returned server.
func NewServer(appURL string, mcpServer *gomcp.Server, validator TokenValidator, opts ...Option) *http.Server {
	appURL = strings.TrimRight(appURL, "/")
	cfg := &config{logger: slog.Default()}
	for _, opt := range opts {
		opt(cfg)
	}

	// Served over Streamable HTTP in stateful mode (the default): clients such
	// as Claude Desktop open a GET SSE stream for server notifications after
	// initialize and treat a 405 from stateless mode as a failed connection.
	mcpHandler := gomcp.NewStreamableHTTPHandler(func(r *http.Request) *gomcp.Server {
		return mcpServer
	}, nil)

	requireToken := auth.RequireBearerToken(
		tokenVerifier(validator, cfg.logger.With("component", "auth")),
		&auth.RequireBearerTokenOptions{
			ResourceMetadataURL: appURL + "/.well-known/oauth-protected-resource",
		},
	)

	mcpCORS := corsMiddleware(
		strings.Join([]string{http.MethodGet, http.MethodPost, http.MethodDelete, http.MethodOptions}, ", "),
		"Authorization, Content-Type, Mcp-Session-Id, Mcp-Protocol-Version",
		"WWW-Authenticate",
	)

	mux := http.NewServeMux()
	mux.Handle(MCPPath, requestLoggingMiddleware("mcp", cfg.logger)(mcpCORS(requireToken(mcpHandler))))

	authServers := validator.AuthorizationServers()
	if len(authServers) == 0 {
		authServers = []string{appURL}
	}
	mux.Handle("/.well-known/oauth-protected-resource", protectedResourceMetadataHandler(appURL, authServers))

	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("OK"))
	})

	if authHandler, ok := validator.(http.Handler); ok {
		oauthCORS := corsMiddleware(
			strings.Join([]string{http.MethodHead, http.MethodGet, http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete}, ", "),
			"*",
			"",
		)
		mux.Handle("/", requestLoggingMiddleware("oauth", cfg.logger)(oauthCORS(authHandler)))
	}

	return &http.Server{
		// Request bodies are small JSON-RPC messages; cap them so a
		// misbehaving client cannot exhaust memory. Response streaming
		// is unaffected — this limits request bodies only.
		Handler: http.MaxBytesHandler(mux, 10<<20),
		// Guard against slow-header connections. WriteTimeout stays 0:
		// it would kill long-lived streaming responses.
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       2 * time.Minute,
	}
}
