package server

import (
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	gomcp "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/robinvdvleuten/trainingpeaks-mcp/session"
)

// newTestProvider returns a provider whose build step is a fake that never
// launches a browser. It records how many logins happen and rejects any
// credential whose password is not "correct".
func newTestProvider() (*mcpProvider, *int32) {
	var logins int32
	p := &mcpProvider{
		logger:  slog.New(slog.NewTextHandler(io.Discard, nil)),
		servers: make(map[string]*gomcp.Server),
	}
	p.build = func(creds session.Credentials) (*gomcp.Server, error) {
		atomic.AddInt32(&logins, 1)
		if creds.Password != "correct" {
			return nil, errors.New("invalid credentials")
		}
		return gomcp.NewServer(&gomcp.Implementation{Name: "test", Version: "0"}, nil), nil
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
