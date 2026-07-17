package server

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"sync"

	gomcp "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/robinvdvleuten/trainingpeaks-mcp/api"
	mcpserver "github.com/robinvdvleuten/trainingpeaks-mcp/mcp"
	"github.com/robinvdvleuten/trainingpeaks-mcp/session"
	"golang.org/x/sync/singleflight"
)

// serverContextKey is the context key under which the per-request MCP server is
// stored after the caller's credentials are validated.
type serverContextKey struct{}

func withServer(ctx context.Context, s *gomcp.Server) context.Context {
	return context.WithValue(ctx, serverContextKey{}, s)
}

func serverFromContext(ctx context.Context) *gomcp.Server {
	s, _ := ctx.Value(serverContextKey{}).(*gomcp.Server)
	return s
}

// mcpProvider resolves a TrainingPeaks credential to an MCP server, caching one
// server per distinct credential so a headless-Chrome login happens only once.
type mcpProvider struct {
	logger *slog.Logger

	// build turns a credential into a ready MCP server. It performs the
	// TrainingPeaks login and returns an error for invalid credentials. It is a
	// field so tests can substitute a fake that does not launch a browser.
	build func(session.Credentials) (*gomcp.Server, error)

	mu      sync.Mutex
	servers map[string]*gomcp.Server // key: credKey(user, pass)
	sf      singleflight.Group       // dedupe concurrent first-logins per credential
}

// newMCPProvider creates a provider whose build step logs in to TrainingPeaks
// via a browser session (using chromePath when set) and registers the tools.
// When sessionDir is set, each credential's tokens are persisted there (keyed
// by the credential hash) so a restart reuses the cached session instead of
// forcing a fresh browser login.
func newMCPProvider(logger *slog.Logger, chromePath, sessionDir string) *mcpProvider {
	p := &mcpProvider{
		logger:  logger,
		servers: make(map[string]*gomcp.Server),
	}
	p.build = func(creds session.Credentials) (*gomcp.Server, error) {
		opts := []session.Option{
			session.WithChromePath(chromePath),
			session.WithLogger(logger),
		}
		if sessionDir != "" {
			if err := os.MkdirAll(sessionDir, 0700); err != nil {
				logger.Warn("failed to create session dir, tokens will not persist", "dir", sessionDir, "error", err)
			} else {
				path := filepath.Join(sessionDir, credKey(creds.Username, creds.Password)+".json")
				opts = append(opts, session.WithTokenStore(session.NewFileTokenStore(path)))
			}
		}
		ts := session.NewTokenSource(creds, opts...)
		// Force authentication now so invalid credentials fail here rather than
		// on the first tool call.
		if _, err := ts.Token(); err != nil {
			return nil, err
		}
		client, err := api.NewClient(api.WithTokenSource(ts), api.WithLogger(logger))
		if err != nil {
			return nil, err
		}
		return mcpserver.NewServer(client, mcpserver.WithLogger(logger.With("component", "mcp"))), nil
	}
	return p
}

// credKey binds a cache entry to the full credential, so a cache hit is only
// possible for a caller who presented the correct password. Keying by username
// alone would let anyone who knows a cached username reuse that user's session
// with any password.
func credKey(user, pass string) string {
	sum := sha256.Sum256([]byte(user + "\x00" + pass))
	return hex.EncodeToString(sum[:])
}

// server returns the cached MCP server for the given credentials, building (and
// authenticating) one on first use. Concurrent first-calls for the same
// credential share a single login via singleflight.
func (p *mcpProvider) server(creds session.Credentials) (*gomcp.Server, error) {
	key := credKey(creds.Username, creds.Password)

	v, err, _ := p.sf.Do(key, func() (any, error) {
		p.mu.Lock()
		s, ok := p.servers[key]
		p.mu.Unlock()
		if ok {
			return s, nil // hit ⇒ correct password was presented
		}

		s, err := p.build(creds)
		if err != nil {
			return nil, err
		}

		p.mu.Lock()
		p.servers[key] = s
		p.mu.Unlock()
		return s, nil
	})
	if err != nil {
		return nil, err
	}
	return v.(*gomcp.Server), nil
}

// handler returns the HTTP handler for the /mcp endpoint. Each request must
// carry TrainingPeaks credentials via HTTP Basic auth; the credentials are
// validated here and the resolved MCP server is passed to the streamable
// transport through the request context.
func (p *mcpProvider) handler() http.Handler {
	stream := gomcp.NewStreamableHTTPHandler(func(r *http.Request) *gomcp.Server {
		return serverFromContext(r.Context())
	}, &gomcp.StreamableHTTPOptions{Stateless: true})

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, pass, ok := r.BasicAuth()
		if !ok {
			w.Header().Set("WWW-Authenticate", `Basic realm="TrainingPeaks"`)
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}

		s, err := p.server(session.Credentials{Username: user, Password: pass})
		if err != nil {
			// Never log the password; the username is enough to correlate.
			p.logger.Warn("mcp login failed", "user", user, "error", err)
			w.Header().Set("WWW-Authenticate", `Basic realm="TrainingPeaks"`)
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}

		stream.ServeHTTP(w, r.WithContext(withServer(r.Context(), s)))
	})
}
