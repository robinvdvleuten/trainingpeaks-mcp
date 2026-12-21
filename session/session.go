// Package session provides authentication mechanisms for the TrainingPeaks API.
package session

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/chromedp/cdproto/network"
	"github.com/chromedp/cdproto/storage"
	"github.com/chromedp/chromedp"
	"golang.org/x/oauth2"
)

const (
	loginURL      = "https://home.trainingpeaks.com/login"
	calendarURL   = "https://app.trainingpeaks.com/#calendar"
	tokenEndpoint = "tpapi.trainingpeaks.com/users/v3/token"

	// authCookieName is the TrainingPeaks session cookie. Sending it to the
	// token endpoint returns a fresh access token without a browser login.
	authCookieName = "Production_tpAuth"

	authTimeout      = 60 * time.Second
	cookieTimeout    = 15 * time.Second
	loginWaitTimeout = 20 * time.Second
	refreshTimeout   = 15 * time.Second
	tokenExpiry      = 23 * time.Hour
)

// ErrInvalidCredentials indicates TrainingPeaks rejected the username/password.
// Callers can distinguish it from transient failures (network, browser, timeout)
// to avoid reporting infrastructure problems as authentication errors.
var ErrInvalidCredentials = errors.New("invalid TrainingPeaks credentials")

// browserSlot serializes headless-Chrome logins process-wide. Concurrent Chrome
// instances can exhaust memory on small containers (the production VM has
// 512MB); logins for distinct credentials queue here instead of OOM-killing
// the process.
var browserSlot = make(chan struct{}, 1)

// Credentials contains the username and password for authentication.
type Credentials struct {
	Username string
	Password string
}

// Key fingerprints the full credential, so anything cached under it can only
// be reached by a caller who presented the correct password. Keying by
// username alone would let anyone who knows a cached username reuse that
// user's session with any password.
func (c Credentials) Key() string {
	sum := sha256.Sum256([]byte(c.Username + "\x00" + c.Password))
	return hex.EncodeToString(sum[:])
}

type capturedToken struct {
	mu        sync.Mutex
	token     *oauth2.Token
	done      chan struct{}
	closeOnce sync.Once
}

// Option is a functional option for configuring the token source.
type Option func(*sessionAuthenticator)

// WithLogger sets a custom logger for the session.
func WithLogger(logger *slog.Logger) Option {
	return func(s *sessionAuthenticator) {
		s.logger = logger
	}
}

// WithChromePath sets the path to the Chrome executable.
// Use this in Docker with chromedp/headless-shell (e.g., "/headless-shell/headless-shell").
// If not set, chromedp will search standard locations automatically.
func WithChromePath(path string) Option {
	return func(s *sessionAuthenticator) {
		s.chromePath = path
	}
}

// sessionAuthenticator performs TrainingPeaks authentication.
// Token() first tries a fast HTTP refresh using the Production_tpAuth session
// cookie and falls back to a full browser login. Caching is handled by
// oauth2.ReuseTokenSource.
type sessionAuthenticator struct {
	credentials Credentials
	chromePath  string
	logger      *slog.Logger
	store       tokenFile
	cookie      string // Production_tpAuth session cookie captured during browser login
}

// NewTokenSource creates a new oauth2.TokenSource that authenticates via browser session.
// The returned TokenSource caches tokens and only re-authenticates when they expire.
// Tokens are cached in tokenPath across restarts.
func NewTokenSource(credentials Credentials, tokenPath string, opts ...Option) oauth2.TokenSource {
	auth := &sessionAuthenticator{
		credentials: credentials,
		logger:      slog.Default(),
		store:       tokenFile(tokenPath),
	}
	for _, opt := range opts {
		opt(auth)
	}

	// Load cached token from disk if available. The RefreshToken slot holds
	// the Production_tpAuth session cookie saved after the last browser login.
	var initialToken *oauth2.Token
	if t, err := auth.store.Load(); err == nil && t.AccessToken != "" {
		initialToken = t
		auth.cookie = t.RefreshToken
		auth.logger.Info("loaded cached token",
			"expires_in", time.Until(t.Expiry).Round(time.Minute),
			"has_session_cookie", auth.cookie != "")
	}

	// Refresh 5 minutes before expiry so an API call never races the exact
	// expiration moment with an almost-dead token.
	return oauth2.ReuseTokenSourceWithExpiry(initialToken, auth, 5*time.Minute)
}

func (s *sessionAuthenticator) Token() (*oauth2.Token, error) {
	if s.cookie != "" {
		token, err := s.refreshToken()
		if err == nil {
			s.logger.Info("refreshed token via session cookie",
				"expires_in", time.Until(token.Expiry).Round(time.Second))
			return s.saveToken(token), nil
		}
		s.logger.Warn("session cookie refresh failed, falling back to browser login", "error", err)
	}

	s.logger.Info("authenticating with TrainingPeaks via browser")
	token, err := s.authenticate()
	if err != nil {
		return nil, err
	}

	return s.saveToken(token), nil
}

func (s *sessionAuthenticator) saveToken(token *oauth2.Token) *oauth2.Token {
	if err := s.store.Save(token); err != nil {
		s.logger.Warn("failed to save token to disk", "error", err)
	} else {
		s.logger.Debug("saved token to disk")
	}
	return token
}

// refreshToken exchanges the Production_tpAuth session cookie for a fresh
// access token, avoiding a full browser login.
func (s *sessionAuthenticator) refreshToken() (*oauth2.Token, error) {
	ctx, cancel := context.WithTimeout(context.Background(), refreshTimeout)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://"+tokenEndpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Cookie", authCookieName+"="+s.cookie)
	req.Header.Set("Accept", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("token endpoint returned status %d", resp.StatusCode)
	}

	token, err := decodeToken(resp.Body)
	if err != nil {
		return nil, err
	}
	token.RefreshToken = s.cookie
	return token, nil
}

// decodeToken reads the /users/v3/token response body, whether fetched
// directly or captured from the browser.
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

	expiry := time.Now().Add(tokenExpiry)
	if payload.Token.ExpiresIn > 0 {
		expiry = time.Now().Add(time.Duration(payload.Token.ExpiresIn) * time.Second)
	}
	return &oauth2.Token{AccessToken: payload.Token.AccessToken, Expiry: expiry}, nil
}

func (s *sessionAuthenticator) authenticate() (*oauth2.Token, error) {
	browserSlot <- struct{}{}
	defer func() { <-browserSlot }()

	s.logger.Debug("starting browser")
	ctx, cancel := s.createBrowserContext()
	defer cancel()

	captured := &capturedToken{done: make(chan struct{})}
	s.setupTokenCapture(ctx, captured)

	if err := chromedp.Run(ctx, network.Enable()); err != nil {
		return nil, fmt.Errorf("failed to enable network events: %w", err)
	}

	if err := s.performLogin(ctx); err != nil {
		if ctx.Err() == context.DeadlineExceeded {
			return nil, fmt.Errorf("authentication timed out after %v", authTimeout)
		}
		return nil, err
	}

	s.logger.Debug("navigating to calendar to capture token")
	if err := chromedp.Run(ctx, chromedp.Navigate(calendarURL)); err != nil {
		return nil, fmt.Errorf("failed to navigate to calendar: %w", err)
	}

	select {
	case <-captured.done:
		s.logger.Debug("token captured")
	case <-ctx.Done():
		return nil, fmt.Errorf("timed out waiting for token: %w", ctx.Err())
	}

	captured.mu.Lock()
	token := captured.token
	captured.mu.Unlock()

	// Capture the session cookie so future expirations can be handled with a
	// fast HTTP refresh instead of another browser login.
	s.cookie = s.sessionCookie(ctx)
	token.RefreshToken = s.cookie

	s.logger.Info("authentication successful",
		"has_session_cookie", s.cookie != "",
		"expires_in", time.Until(token.Expiry).Round(time.Second))

	return token, nil
}

func (s *sessionAuthenticator) sessionCookie(ctx context.Context) string {
	var value string
	err := chromedp.Run(ctx, chromedp.ActionFunc(func(ctx context.Context) error {
		cookies, err := storage.GetCookies().Do(ctx)
		if err != nil {
			return err
		}
		for _, c := range cookies {
			if c.Name == authCookieName {
				value = c.Value
			}
		}
		return nil
	}))
	if err != nil {
		s.logger.Debug("failed to read session cookie", "error", err)
	}
	return value
}

func (s *sessionAuthenticator) createBrowserContext() (context.Context, context.CancelFunc) {
	opts := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.Flag("headless", true),
		chromedp.Flag("disable-gpu", true),
		chromedp.Flag("disable-dev-shm-usage", true),
		chromedp.Flag("disable-software-rasterizer", true),
		chromedp.Flag("disable-extensions", true),
		chromedp.Flag("disable-background-networking", true),
		chromedp.Flag("disable-sync", true),
		chromedp.Flag("disable-translate", true),
		chromedp.Flag("no-first-run", true),
		chromedp.Flag("safebrowsing-disable-auto-update", true),
	)

	if s.chromePath != "" {
		s.logger.Debug("using custom Chrome path", "path", s.chromePath)
		// A custom Chrome path means a container image (e.g. chromedp/headless-shell)
		// running as root, where the sandbox cannot start. Local logins with the
		// system Chrome keep the sandbox enabled.
		opts = append(opts,
			chromedp.ExecPath(s.chromePath),
			chromedp.Flag("no-sandbox", true),
		)
	}

	allocCtx, allocCancel := chromedp.NewExecAllocator(context.Background(), opts...)
	ctx, ctxCancel := chromedp.NewContext(allocCtx)
	ctx, timeoutCancel := context.WithTimeout(ctx, authTimeout)

	return ctx, func() {
		timeoutCancel()
		ctxCancel()
		allocCancel() // This terminates the Chrome process
	}
}

func (s *sessionAuthenticator) setupTokenCapture(ctx context.Context, captured *capturedToken) {
	chromedp.ListenTarget(ctx, func(ev any) {
		e, ok := ev.(*network.EventResponseReceived)
		if !ok || !strings.Contains(e.Response.URL, tokenEndpoint) {
			return
		}
		go s.extractTokensFromResponse(ctx, e.RequestID, captured)
	})
}

func (s *sessionAuthenticator) extractTokensFromResponse(ctx context.Context, requestID network.RequestID, captured *capturedToken) {
	var body []byte
	if err := chromedp.Run(ctx, chromedp.ActionFunc(func(ctx context.Context) error {
		var err error
		body, err = network.GetResponseBody(requestID).Do(ctx)
		return err
	})); err != nil {
		s.logger.Debug("failed to get response body", "error", err)
		return
	}

	token, err := decodeToken(bytes.NewReader(body))
	if err != nil {
		s.logger.Debug("failed to parse token response", "error", err)
		return
	}

	captured.mu.Lock()
	captured.token = token
	captured.mu.Unlock()

	captured.closeOnce.Do(func() { close(captured.done) })

	s.logger.Debug("captured token from response", "expires_in", time.Until(token.Expiry).Round(time.Second))
}

func (s *sessionAuthenticator) performLogin(ctx context.Context) error {
	s.logger.Debug("navigating to login page")
	if err := chromedp.Run(ctx,
		chromedp.Navigate(loginURL),
		chromedp.WaitVisible(`input[name="Username"]`, chromedp.ByQuery),
	); err != nil {
		return fmt.Errorf("failed to navigate to login page: %w", err)
	}

	s.logger.Debug("dismissing cookie banner")
	s.dismissCookieBanner(ctx)

	s.logger.Debug("filling login credentials")
	if err := chromedp.Run(ctx,
		chromedp.Clear(`input[name="Username"]`, chromedp.ByQuery),
		chromedp.SendKeys(`input[name="Username"]`, s.credentials.Username, chromedp.ByQuery),
		chromedp.Clear(`input[name="Password"]`, chromedp.ByQuery),
		chromedp.SendKeys(`input[name="Password"]`, s.credentials.Password, chromedp.ByQuery),
	); err != nil {
		return fmt.Errorf("failed to fill login form: %w", err)
	}

	s.logger.Debug("submitting login form")
	if err := chromedp.Run(ctx,
		chromedp.WaitEnabled(`button[type="submit"]`, chromedp.ByQuery),
		chromedp.Click(`button[type="submit"]`, chromedp.ByQuery),
	); err != nil {
		return fmt.Errorf("failed to click login button: %w", err)
	}

	s.logger.Debug("waiting for login to complete")
	// Waiting happens under a sub-timeout so the parent context is still
	// usable for diagnosis when the wait expires. A successful submit leaves
	// the login page within a couple of seconds; loginWaitTimeout is generous.
	waitCtx, waitCancel := context.WithTimeout(ctx, loginWaitTimeout)
	err := chromedp.Run(waitCtx,
		chromedp.WaitNotPresent(`input[name="Username"]`, chromedp.ByQuery),
	)
	waitCancel()
	if err != nil {
		if ctx.Err() == nil && waitCtx.Err() == context.DeadlineExceeded {
			// The login page loaded, the form was fillable, and submit was
			// clicked — yet we never left the login page. Before blaming the
			// credentials, check whether the consent modal is still up: its
			// full-page overlay swallows the submit click, which looks
			// identical to a rejected login from here.
			if s.consentBannerVisible(ctx) {
				return fmt.Errorf("cookie consent banner blocked the login submit (still on login page after %v)", loginWaitTimeout)
			}
			// Otherwise this is TrainingPeaks rejecting the credentials, not
			// an infrastructure failure (those fail in the earlier stages above).
			return fmt.Errorf("%w: still on login page after %v", ErrInvalidCredentials, loginWaitTimeout)
		}
		return fmt.Errorf("login failed: %w", err)
	}

	s.logger.Debug("login completed")
	return nil
}

// dismissCookieBanner accepts the OneTrust consent modal so its full-page
// overlay cannot swallow the login submit click. The banner is injected
// asynchronously (sometimes seconds after the form is interactive), so we
// wait for it generously and click via JavaScript — a coordinate-based
// chromedp.Click can miss while the banner is still animating in, leaving
// the overlay up and the login button unclickable.
func (s *sessionAuthenticator) dismissCookieBanner(ctx context.Context) {
	cookieCtx, cancel := context.WithTimeout(ctx, cookieTimeout)
	defer cancel()

	if err := chromedp.Run(cookieCtx,
		chromedp.WaitVisible(`#onetrust-accept-btn-handler`, chromedp.ByQuery),
		chromedp.Evaluate(`document.querySelector("#onetrust-accept-btn-handler").click()`, nil),
		chromedp.WaitNotVisible(`#onetrust-accept-btn-handler`, chromedp.ByQuery),
	); err != nil {
		s.logger.Warn("cookie banner not dismissed; login submit may be blocked by its overlay", "error", err)
		return
	}
	s.logger.Debug("cookie banner dismissed")
}

// consentBannerVisible reports whether the OneTrust consent modal is
// currently rendered and visible, used to diagnose a login submit that
// went nowhere.
func (s *sessionAuthenticator) consentBannerVisible(ctx context.Context) bool {
	checkCtx, cancel := context.WithTimeout(ctx, cookieTimeout)
	defer cancel()

	var visible bool
	err := chromedp.Run(checkCtx, chromedp.Evaluate(`(() => {
		const el = document.querySelector("#onetrust-accept-btn-handler");
		if (!el) return false;
		const r = el.getBoundingClientRect();
		return r.width > 0 && r.height > 0;
	})()`, &visible))
	if err != nil {
		s.logger.Debug("failed to check consent banner visibility", "error", err)
		return false
	}
	return visible
}
