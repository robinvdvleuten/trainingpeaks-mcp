package session

import (
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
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
		{"renewed with Expires", []string{"other=x", authCookieName + "=new; Expires=" + future + "; Path=/; HttpOnly"}, "new"},
		{"renewed with Max-Age over Expires", []string{authCookieName + "=new; Max-Age=60; Expires=" + past}, "new"},
		{"renewed without lifetime", []string{authCookieName + "=new"}, "new"},
		{"absent", nil, "old"},
		{"other name", []string{"Other_tpAuth=new; Max-Age=60"}, "old"},
		{"empty", []string{authCookieName + "=; Max-Age=60"}, "old"},
		{"Max-Age zero", []string{authCookieName + "=new; Max-Age=0; Expires=" + future}, "old"},
		{"Max-Age negative", []string{authCookieName + "=new; Max-Age=-1"}, "old"},
		{"expired", []string{authCookieName + "=new; Expires=" + past}, "old"},
		{"zero date", []string{authCookieName + "=new; Expires=Mon, 01 Jan 0001 00:00:00 GMT"}, "old"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var sent string
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if c, err := r.Cookie(authCookieName); err == nil {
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
			if err := tokenFile(path).Save(&oauth2.Token{AccessToken: "a", RefreshToken: "old", Expiry: time.Now()}); err != nil {
				t.Fatalf("Save returned error: %v", err)
			}

			// The second source is a restart: it only knows what is on disk.
			for _, want := range []string{"old", tt.want} {
				ts := NewTokenSource(Credentials{}, path, func(s *sessionAuthenticator) {
					s.tokenURL = srv.URL
					s.chromePath = "/nonexistent"
				})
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
