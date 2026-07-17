package server

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"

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
	// rejected remembers credentials TrainingPeaks recently refused, so a
	// misconfigured client retrying the same wrong password gets an instant
	// 401 instead of burning a 60s browser login per attempt.
	rejected map[string]time.Time // key: credKey → retry-allowed-after
	sf       singleflight.Group   // dedupe concurrent first-logins per credential
}

// invalidCredsTTL is how long a rejected credential is refused without
// re-attempting a login. Long enough to absorb client retry storms, short
// enough that a user who fixes their TrainingPeaks password (same value being
// valid again, e.g. after an account unlock) is not locked out for long.
const invalidCredsTTL = 5 * time.Minute

// newMCPProvider creates a provider whose build step logs in to TrainingPeaks
// via a browser session (using chromePath when set) and registers the tools.
// When sessionDir is set, each credential's tokens are persisted there (keyed
// by the credential hash) so a restart reuses the cached session instead of
// forcing a fresh browser login.
func newMCPProvider(logger *slog.Logger, chromePath, sessionDir string) *mcpProvider {
	p := &mcpProvider{
		logger:   logger,
		servers:  make(map[string]*gomcp.Server),
		rejected: make(map[string]time.Time),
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
		until, wasRejected := p.rejected[key]
		p.mu.Unlock()
		if ok {
			return s, nil // hit ⇒ correct password was presented
		}
		if wasRejected && time.Now().Before(until) {
			return nil, fmt.Errorf("%w (cached rejection, retry after %s)",
				session.ErrInvalidCredentials, time.Until(until).Round(time.Second))
		}

		s, err := p.build(creds)
		if err != nil {
			if errors.Is(err, session.ErrInvalidCredentials) {
				p.mu.Lock()
				p.rejected[key] = time.Now().Add(invalidCredsTTL)
				p.mu.Unlock()
			}
			return nil, err
		}

		p.mu.Lock()
		delete(p.rejected, key)
		p.mu.Unlock()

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
			// Only a confirmed credential rejection is a 401 — a transient
			// failure (browser crash, network, timeout) must not tell the
			// client its credentials are wrong, or it will stop retrying.
			if errors.Is(err, session.ErrInvalidCredentials) {
				p.logger.Warn("mcp login rejected", "user", user, "error", err)
				w.Header().Set("WWW-Authenticate", `Basic realm="TrainingPeaks"`)
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}
			p.logger.Error("mcp login unavailable", "user", user, "error", err)
			w.Header().Set("Retry-After", "10")
			http.Error(w, "temporarily unable to authenticate with TrainingPeaks, retry shortly", http.StatusServiceUnavailable)
			return
		}

		stream.ServeHTTP(w, r.WithContext(withServer(r.Context(), s)))
	})
}
