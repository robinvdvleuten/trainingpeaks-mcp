package server

import (
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	gomcp "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/robinvdvleuten/trainingpeaks-mcp/session"
)

// newTestProvider returns a provider whose build step is a fake that never
// launches a browser. It records how many logins happen, rejects any credential
// whose password is not "correct", and simulates a transient infrastructure
// failure for the password "transient".
func newTestProvider() (*mcpProvider, *int32) {
	var logins int32
	p := &mcpProvider{
		logger:   slog.New(slog.NewTextHandler(io.Discard, nil)),
		servers:  make(map[string]*gomcp.Server),
		rejected: make(map[string]time.Time),
	}
	p.build = func(creds session.Credentials) (*gomcp.Server, error) {
		atomic.AddInt32(&logins, 1)
		switch creds.Password {
		case "correct":
			return gomcp.NewServer(&gomcp.Implementation{Name: "test", Version: "0"}, nil), nil
		case "transient":
			return nil, errors.New("browser crashed")
		default:
			return nil, fmt.Errorf("%w: rejected", session.ErrInvalidCredentials)
		}
	}
	return p, &logins
}

func TestProviderCachesPerCredential(t *testing.T) {
	p, logins := newTestProvider()
	creds := session.Credentials{Username: "alice", Password: "correct"}

	first, err := p.server(creds)
	if err != nil {
		t.Fatalf("first login: %v", err)
	}
	second, err := p.server(creds)
	if err != nil {
		t.Fatalf("second login: %v", err)
	}
	if first != second {
		t.Fatal("expected the same cached server for identical credentials")
	}
	if got := atomic.LoadInt32(logins); got != 1 {
		t.Fatalf("expected exactly 1 login, got %d", got)
	}
}

func TestProviderRejectsWrongPassword(t *testing.T) {
	p, _ := newTestProvider()

	if _, err := p.server(session.Credentials{Username: "alice", Password: "correct"}); err != nil {
		t.Fatalf("valid login should succeed: %v", err)
	}
	// A wrong password for an already-cached username must not hit the cache.
	if _, err := p.server(session.Credentials{Username: "alice", Password: "wrong"}); err == nil {
		t.Fatal("wrong password for cached username must be rejected")
	}
}

// TestProviderCachesRejections confirms a repeated wrong password does not
// trigger a fresh (60s browser) login per attempt.
func TestProviderCachesRejections(t *testing.T) {
	p, logins := newTestProvider()
	creds := session.Credentials{Username: "alice", Password: "wrong"}

	for range 3 {
		if _, err := p.server(creds); !errors.Is(err, session.ErrInvalidCredentials) {
			t.Fatalf("expected ErrInvalidCredentials, got %v", err)
		}
	}
	if got := atomic.LoadInt32(logins); got != 1 {
		t.Fatalf("expected 1 login attempt for repeated wrong password, got %d", got)
	}

	// A transient failure must NOT be cached — the next attempt retries.
	tcreds := session.Credentials{Username: "bob", Password: "transient"}
	for range 2 {
		if _, err := p.server(tcreds); err == nil {
			t.Fatal("expected transient error")
		}
	}
	if got := atomic.LoadInt32(logins); got != 3 {
		t.Fatalf("expected transient failures to retry (3 total logins), got %d", got)
	}
}

func TestProviderConcurrentLoginsDeduped(t *testing.T) {
	p, logins := newTestProvider()
	creds := session.Credentials{Username: "alice", Password: "correct"}

	const n = 20
	var wg sync.WaitGroup
	wg.Add(n)
	for range n {
		go func() {
			defer wg.Done()
			if _, err := p.server(creds); err != nil {
				t.Errorf("concurrent login: %v", err)
			}
		}()
	}
	wg.Wait()

	if got := atomic.LoadInt32(logins); got != 1 {
		t.Fatalf("expected concurrent first-logins to dedupe to 1, got %d", got)
	}
}

func TestHandlerRequiresBasicAuth(t *testing.T) {
	p, _ := newTestProvider()
	h := p.handler()

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/mcp", nil))

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 without credentials, got %d", rec.Code)
	}
	if got := rec.Header().Get("WWW-Authenticate"); got == "" {
		t.Fatal("expected WWW-Authenticate header on 401")
	}
}

func TestHandlerRejectsInvalidCredentials(t *testing.T) {
	p, _ := newTestProvider()
	h := p.handler()

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/mcp", nil)
	req.SetBasicAuth("alice", "wrong")
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for invalid credentials, got %d", rec.Code)
	}
}

// TestHandlerTransientFailureReturns503 confirms that an infrastructure failure
// during login (browser crash, timeout) is NOT reported as an auth failure —
// a 401 would make clients stop retrying valid credentials.
func TestHandlerTransientFailureReturns503(t *testing.T) {
	p, _ := newTestProvider()
	h := p.handler()

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/mcp", nil)
	req.SetBasicAuth("alice", "transient")
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected 503 for transient login failure, got %d", rec.Code)
	}
	if got := rec.Header().Get("Retry-After"); got == "" {
		t.Fatal("expected Retry-After header on 503")
	}
	if got := rec.Header().Get("WWW-Authenticate"); got != "" {
		t.Fatal("transient failure must not carry an auth challenge")
	}
}

// TestHandlerInitializeWithValidCredentials drives a real MCP initialize request
// through the streamable transport to confirm the credential → context → server
// handoff is wired correctly.
func TestHandlerInitializeWithValidCredentials(t *testing.T) {
	p, _ := newTestProvider()
	srv := httptest.NewServer(p.handler())
	defer srv.Close()

	body := strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"initialize",` +
		`"params":{"protocolVersion":"2025-06-18","capabilities":{},` +
		`"clientInfo":{"name":"test","version":"0"}}}`)
	req, err := http.NewRequest(http.MethodPost, srv.URL, body)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	req.SetBasicAuth("alice", "correct")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		out, _ := io.ReadAll(resp.Body)
		t.Fatalf("expected 200 initialize, got %d: %s", resp.StatusCode, out)
	}
	out, _ := io.ReadAll(resp.Body)
	if !strings.Contains(string(out), `"serverInfo"`) {
		t.Fatalf("expected initialize result with serverInfo, got: %s", out)
	}
}
