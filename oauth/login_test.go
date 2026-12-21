package oauth

import (
	"crypto/rand"
	"crypto/rsa"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"testing"
)

// The client ID is public, so a client must not get an authorization code
// until someone enters the owner password.
func TestProvider_AuthorizeRequiresOwnerPassword(t *testing.T) {
	failedLoginDelay = 0

	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("rsa.GenerateKey returned error: %v", err)
	}
	const issuer = "https://api.example.com"
	const callback = "https://client.example.com/callback"
	provider, err := NewProvider(issuer, privateKey, "test-client", []string{callback}, "owner-secret", t.TempDir()+"/oauth.json")
	if err != nil {
		t.Fatalf("NewProvider returned error: %v", err)
	}

	serve := func(req *http.Request) *httptest.ResponseRecorder {
		t.Helper()
		rec := httptest.NewRecorder()
		provider.ServeHTTP(rec, req)
		return rec
	}
	authorize := func(redirectURI string) *httptest.ResponseRecorder {
		q := url.Values{
			"client_id":             {"test-client"},
			"redirect_uri":          {redirectURI},
			"response_type":         {"code"},
			"scope":                 {"openid"},
			"state":                 {"xyz"},
			"code_challenge":        {"E9Melhoa2OwvFrEMTJguCHaoeK1t8URWbuGJSstw-cM"},
			"code_challenge_method": {"S256"},
		}
		return serve(httptest.NewRequest(http.MethodGet, authorizeEndpoint+"?"+q.Encode(), nil))
	}
	formAction := regexp.MustCompile(`action="` + regexp.QuoteMeta(issuer) + `([^"]+)"`)
	submit := func(page *httptest.ResponseRecorder, password string) *httptest.ResponseRecorder {
		t.Helper()
		m := formAction.FindStringSubmatch(page.Body.String())
		if m == nil {
			t.Fatalf("no login form in page (status %d): %s", page.Code, page.Body.String())
		}
		req := httptest.NewRequest(http.MethodPost, m[1], strings.NewReader(url.Values{"password": {password}}.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		return serve(req)
	}

	page := authorize(callback)
	if page.Code != http.StatusOK || page.Header().Get("Location") != "" {
		t.Fatalf("authorize: status %d, Location %q; want the login page", page.Code, page.Header().Get("Location"))
	}

	wrong := submit(page, "guess")
	if loc := wrong.Header().Get("Location"); loc != "" {
		t.Fatalf("wrong password redirected to %q", loc)
	}
	if !strings.Contains(wrong.Body.String(), "Wrong password") {
		t.Errorf("wrong password page lacks error: %s", wrong.Body.String())
	}

	right := submit(wrong, "owner-secret")
	loc, err := url.Parse(right.Header().Get("Location"))
	if err != nil || !strings.HasPrefix(loc.String(), callback) || loc.Query().Get("code") == "" {
		t.Fatalf("right password: status %d, Location %q; want a code at %s", right.Code, right.Header().Get("Location"), callback)
	}

	if rec := authorize("https://evil.example.com/callback"); strings.HasPrefix(rec.Header().Get("Location"), "https://evil.example.com") {
		t.Errorf("unlisted redirect URI was honored: %q", rec.Header().Get("Location"))
	}
}
