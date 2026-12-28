// Package session provides cookie-based authentication for the TrainingPeaks API.
//
// TrainingPeaks issues a long-lived session cookie (Production_tpAuth) upon
// browser login. Sending that cookie to /users/v3/token returns a short-lived
// bearer access token (and periodically rotates the 30-day session cookie) over
// plain HTTP, without running a browser inside the server process.
package session

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"time"

	"golang.org/x/oauth2"
)

const (
	// LoginURL is the TrainingPeaks sign-in page users open to obtain a session cookie.
	LoginURL = "https://home.trainingpeaks.com/login"

	// AuthCookieName is the TrainingPeaks session cookie exchanged for bearer tokens.
	AuthCookieName = "Production_tpAuth"

	defaultTokenURL = "https://tpapi.trainingpeaks.com/users/v3/token"
	refreshTimeout  = 15 * time.Second
	expiryDelta     = 5 * time.Minute
	fallbackExpiry  = 23 * time.Hour
)

// ErrNotAuthenticated indicates no session cookie or cached token is available.
var ErrNotAuthenticated = errors.New("not authenticated: run `trainingpeaks-mcp login` or set TP_AUTH_COOKIE")

// ErrSessionExpired indicates TrainingPeaks rejected the session cookie (HTTP 401/403).
var ErrSessionExpired = errors.New("TrainingPeaks session cookie expired or invalid: run `trainingpeaks-mcp login` or update TP_AUTH_COOKIE")

// Option configures a TokenSource or cookie exchange.
type Option func(*options)

type options struct {
	logger     *slog.Logger
	tokenURL   string
	httpClient *http.Client
}

func defaultOptions() options {
	return options{
		logger:     slog.Default(),
		tokenURL:   defaultTokenURL,
		httpClient: &http.Client{Timeout: refreshTimeout},
	}
}

// WithLogger sets a custom logger.
func WithLogger(logger *slog.Logger) Option {
	return func(o *options) {
		if logger != nil {
			o.logger = logger
		}
	}
}

// WithTokenURL overrides the TrainingPeaks token endpoint URL.
func WithTokenURL(url string) Option {
	return func(o *options) {
		if url != "" {
			o.tokenURL = url
		}
	}
}

// WithHTTPClient overrides the HTTP client used to refresh tokens.
func WithHTTPClient(client *http.Client) Option {
	return func(o *options) {
		if client != nil {
			o.httpClient = client
		}
	}
}

// TokenSource is a thread-safe oauth2.TokenSource that exchanges a
// Production_tpAuth session cookie for short-lived bearer tokens, refreshes
// them early before expiry, persists rotated cookies to disk, and supports
// explicit invalidation on HTTP 401 responses.
type TokenSource struct {
	mu        sync.Mutex
	opts      options
	store     tokenFile
	envCookie string // fallback cookie provided via TP_AUTH_COOKIE / flag
	cookie    string // active session cookie (may have been rotated by TP)
	token     *oauth2.Token
}

// NewTokenSource creates a TokenSource backed by tokenPath and an optional
// explicit Production_tpAuth cookie (e.g. from TP_AUTH_COOKIE).
//
// When tokenPath already holds a rotated cookie, that cookie is tried first so
// container restarts keep using fresher rotated cookies; if it fails and an
// explicit cookie differs, the explicit cookie is tried as a fallback.
func NewTokenSource(cookie, tokenPath string, opts ...Option) *TokenSource {
	o := defaultOptions()
	for _, opt := range opts {
		opt(&o)
	}

	ts := &TokenSource{
		opts:      o,
		store:     tokenFile(tokenPath),
		envCookie: NormalizeCookie(cookie),
	}

	if tokenPath != "" {
		if t, err := ts.store.Load(); err == nil && (t.AccessToken != "" || t.RefreshToken != "") {
			ts.token = t
			ts.cookie = NormalizeCookie(t.RefreshToken)
			ts.opts.logger.Info("loaded cached session",
				"expires_in", time.Until(t.Expiry).Round(time.Minute),
				"has_session_cookie", ts.cookie != "")
		}
	}

	if ts.cookie == "" && ts.envCookie != "" {
		ts.cookie = ts.envCookie
	}

	return ts
}

// Token returns a valid cached access token or refreshes it using the
// Production_tpAuth session cookie.
func (s *TokenSource) Token() (*oauth2.Token, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.tokenValidLocked() {
		return s.token, nil
	}

	if s.cookie == "" && s.envCookie == "" {
		return nil, ErrNotAuthenticated
	}

	active := s.cookie
	if active == "" {
		active = s.envCookie
	}

	token, err := s.refreshLocked(active)
	if err != nil && s.envCookie != "" && s.envCookie != active {
		s.opts.logger.Warn("cached session cookie refresh failed; trying configured TP_AUTH_COOKIE", "error", err)
		token, err = s.refreshLocked(s.envCookie)
	}
	if err != nil {
		return nil, err
	}

	s.token = token
	s.cookie = token.RefreshToken
	s.saveLocked(token)

	s.opts.logger.Info("refreshed TrainingPeaks token via session cookie",
		"expires_in", time.Until(token.Expiry).Round(time.Second))

	return token, nil
}

// Invalidate clears the cached bearer access token while keeping the session
// cookie, so the next Token() call forces a fresh exchange with TrainingPeaks.
func (s *TokenSource) Invalidate() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.token != nil {
		s.token.AccessToken = ""
		s.token.Expiry = time.Time{}
	}
}

func (s *TokenSource) tokenValidLocked() bool {
	if s.token == nil || s.token.AccessToken == "" {
		return false
	}
	if s.token.Expiry.IsZero() {
		return true
	}
	return time.Now().Add(expiryDelta).Before(s.token.Expiry)
}

func (s *TokenSource) refreshLocked(cookie string) (*oauth2.Token, error) {
	ctx, cancel := context.WithTimeout(context.Background(), refreshTimeout)
	defer cancel()
	return exchangeCookie(ctx, cookie, s.opts)
}

func (s *TokenSource) saveLocked(token *oauth2.Token) {
	if s.store == "" {
		return
	}
	if err := s.store.Save(token); err != nil {
		s.opts.logger.Warn("failed to save session to disk", "error", err)
	} else {
		s.opts.logger.Debug("saved session to disk")
	}
}

// ExchangeCookie validates a Production_tpAuth cookie against TrainingPeaks and
// returns a token whose RefreshToken holds the active (possibly rotated) cookie.
func ExchangeCookie(ctx context.Context, cookie string, opts ...Option) (*oauth2.Token, error) {
	o := defaultOptions()
	for _, opt := range opts {
		opt(&o)
	}
	clean := NormalizeCookie(cookie)
	if clean == "" {
		return nil, ErrNotAuthenticated
	}
	return exchangeCookie(ctx, clean, o)
}

// Save writes token to path with owner-only permissions (0600).
func Save(path string, token *oauth2.Token) error {
	return tokenFile(path).Save(token)
}

// NormalizeCookie accepts either a bare Production_tpAuth value or a pasted
// Cookie header / DevTools snippet like "Production_tpAuth=abc; Path=/".
func NormalizeCookie(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	// If the user pasted a multi-cookie header, locate Production_tpAuth=...
	prefix := AuthCookieName + "="
	if idx := strings.Index(s, prefix); idx >= 0 {
		s = s[idx+len(prefix):]
	}
	if semi := strings.IndexByte(s, ';'); semi >= 0 {
		s = s[:semi]
	}
	return strings.Trim(strings.TrimSpace(s), `"`)
}

func exchangeCookie(ctx context.Context, cookie string, o options) (*oauth2.Token, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, o.tokenURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Cookie", AuthCookieName+"="+cookie)
	req.Header.Set("Accept", "application/json")

	resp, err := o.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
		return nil, fmt.Errorf("%w (HTTP %d)", ErrSessionExpired, resp.StatusCode)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("token endpoint returned status %d", resp.StatusCode)
	}

	token, err := decodeToken(resp.Body)
	if err != nil {
		return nil, err
	}

	// TrainingPeaks sends a renewed 30-day cookie on some refreshes. Keep it so
	// the old one expiring does not force another login.
	activeCookie := cookie
	for _, c := range resp.Cookies() {
		live := c.MaxAge > 0 || c.MaxAge == 0 && (c.RawExpires == "" || c.Expires.After(time.Now()))
		if c.Name == AuthCookieName && c.Value != "" && live {
			activeCookie = c.Value
		}
	}
	token.RefreshToken = activeCookie
	return token, nil
}

func decodeToken(r io.Reader) (*oauth2.Token, error) {
	var payload struct {
		Token struct {
			AccessToken string `json:"access_token"`
			ExpiresIn   int    `json:"expires_in"`
		} `json:"token"`
	}
	if err := json.NewDecoder(r).Decode(&payload); err != nil {
		return nil, fmt.Errorf("decode token response: %w", err)
	}
	if payload.Token.AccessToken == "" {
		return nil, errors.New("no access token in response")
	}

	expiry := time.Now().Add(fallbackExpiry)
	if payload.Token.ExpiresIn > 0 {
		expiry = time.Now().Add(time.Duration(payload.Token.ExpiresIn) * time.Second)
	}
	return &oauth2.Token{AccessToken: payload.Token.AccessToken, Expiry: expiry}, nil
}
