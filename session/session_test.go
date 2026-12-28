package session

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"golang.org/x/oauth2"
)

func TestTokenSource_KeepsRenewedSessionCookie(t *testing.T) {
	t.Parallel()

	past := time.Now().Add(-time.Hour).UTC().Format(http.TimeFormat)
	future := time.Now().Add(720 * time.Hour).UTC().Format(http.TimeFormat)

	tests := []struct {
		name      string
		setCookie []string
		want      string
	}{
		{"renewed with Expires", []string{"other=x", AuthCookieName + "=new; Expires=" + future + "; Path=/; HttpOnly"}, "new"},
		{"renewed with Max-Age over Expires", []string{AuthCookieName + "=new; Max-Age=60; Expires=" + past}, "new"},
		{"renewed without lifetime", []string{AuthCookieName + "=new"}, "new"},
		{"absent", nil, "old"},
		{"other name", []string{"Other_tpAuth=new; Max-Age=60"}, "old"},
		{"empty", []string{AuthCookieName + "=; Max-Age=60"}, "old"},
		{"Max-Age zero", []string{AuthCookieName + "=new; Max-Age=0; Expires=" + future}, "old"},
		{"Max-Age negative", []string{AuthCookieName + "=new; Max-Age=-1"}, "old"},
		{"expired", []string{AuthCookieName + "=new; Expires=" + past}, "old"},
		{"zero date", []string{AuthCookieName + "=new; Expires=Mon, 01 Jan 0001 00:00:00 GMT"}, "old"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var sent string
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if c, err := r.Cookie(AuthCookieName); err == nil {
					sent = c.Value
				}
				for _, c := range tt.setCookie {
					w.Header().Add("Set-Cookie", c)
				}
				// Expires at once, so every Token call refreshes.
				_, _ = io.WriteString(w, `{"token":{"access_token":"a","expires_in":1}}`)
			}))
			defer srv.Close()

			path := filepath.Join(t.TempDir(), "session.json")
			if err := Save(path, &oauth2.Token{AccessToken: "a", RefreshToken: "old", Expiry: time.Now()}); err != nil {
				t.Fatalf("Save returned error: %v", err)
			}

			// The second source simulates a restart: it only knows what is on disk.
			for _, want := range []string{"old", tt.want} {
				ts := NewTokenSource("", path, WithTokenURL(srv.URL))
				if _, err := ts.Token(); err != nil {
					t.Fatalf("Token returned error: %v", err)
				}
				if sent != want {
					t.Errorf("sent cookie %q, want %q", sent, want)
				}
			}
		})
	}
}

func TestTokenSource_InvalidateForcesRefresh(t *testing.T) {
	t.Parallel()

	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := calls.Add(1)
		if n == 1 {
			_, _ = io.WriteString(w, `{"token":{"access_token":"tok-1","expires_in":3600}}`)
		} else {
			_, _ = io.WriteString(w, `{"token":{"access_token":"tok-2","expires_in":3600}}`)
		}
	}))
	defer srv.Close()

	path := filepath.Join(t.TempDir(), "session.json")
	ts := NewTokenSource("my-cookie", path, WithTokenURL(srv.URL))

	tok1, err := ts.Token()
	if err != nil {
		t.Fatalf("first Token() error: %v", err)
	}
	if tok1.AccessToken != "tok-1" {
		t.Fatalf("got %q, want tok-1", tok1.AccessToken)
	}

	// Second call hits cache.
	tokCached, err := ts.Token()
	if err != nil || tokCached.AccessToken != "tok-1" || calls.Load() != 1 {
		t.Fatalf("expected cached tok-1 with 1 call, got %v (calls=%d)", tokCached, calls.Load())
	}

	// Invalidate forces a refresh on the next Token() call.
	ts.Invalidate()
	tok2, err := ts.Token()
	if err != nil {
		t.Fatalf("post-Invalidate Token() error: %v", err)
	}
	if tok2.AccessToken != "tok-2" || calls.Load() != 2 {
		t.Fatalf("got %q (calls=%d), want tok-2 (calls=2)", tok2.AccessToken, calls.Load())
	}
}

func TestTokenSource_FallsBackToEnvCookieWhenCachedExpired(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, _ := r.Cookie(AuthCookieName)
		if c != nil && c.Value == "fresh-env-cookie" {
			_, _ = io.WriteString(w, `{"token":{"access_token":"fresh-tok","expires_in":3600}}`)
			return
		}
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer srv.Close()

	path := filepath.Join(t.TempDir(), "session.json")
	if err := Save(path, &oauth2.Token{AccessToken: "old", RefreshToken: "expired-disk-cookie", Expiry: time.Now().Add(-time.Hour)}); err != nil {
		t.Fatalf("Save error: %v", err)
	}

	ts := NewTokenSource("fresh-env-cookie", path, WithTokenURL(srv.URL))
	tok, err := ts.Token()
	if err != nil {
		t.Fatalf("Token() error: %v", err)
	}
	if tok.AccessToken != "fresh-tok" {
		t.Fatalf("got %q, want fresh-tok", tok.AccessToken)
	}
}

func TestTokenSource_Errors(t *testing.T) {
	t.Parallel()

	t.Run("missing cookie", func(t *testing.T) {
		ts := NewTokenSource("", filepath.Join(t.TempDir(), "missing.json"))
		_, err := ts.Token()
		if !errors.Is(err, ErrNotAuthenticated) {
			t.Fatalf("got %v, want ErrNotAuthenticated", err)
		}
	})

	t.Run("expired cookie", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusUnauthorized)
		}))
		defer srv.Close()

		_, err := ExchangeCookie(context.Background(), "bad-cookie", WithTokenURL(srv.URL))
		if !errors.Is(err, ErrSessionExpired) {
			t.Fatalf("got %v, want ErrSessionExpired", err)
		}
	})
}

func TestNormalizeCookie(t *testing.T) {
	t.Parallel()

	tests := []struct {
		in   string
		want string
	}{
		{"abc123", "abc123"},
		{"  abc123 \n", "abc123"},
		{AuthCookieName + "=abc123", "abc123"},
		{AuthCookieName + `="abc123"; Path=/; HttpOnly`, "abc123"},
		{"foo=bar; " + AuthCookieName + "=xyz789; baz=1", "xyz789"},
		{"", ""},
	}
	for _, tt := range tests {
		if got := NormalizeCookie(tt.in); got != tt.want {
			t.Errorf("NormalizeCookie(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}
