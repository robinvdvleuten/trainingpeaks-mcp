// Package session provides authentication mechanisms for the TrainingPeaks API.
package session

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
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

// Credentials contains the username and password for authentication.
type Credentials struct {
	Username string
	Password string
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
	tokenURL    string
	cookie      string // Production_tpAuth session cookie from the last browser login or renewal
}

// NewTokenSource creates a new oauth2.TokenSource that authenticates via browser session.
// The returned TokenSource caches tokens and only re-authenticates when they expire.
// Tokens are cached in tokenPath across restarts.
func NewTokenSource(credentials Credentials, tokenPath string, opts ...Option) oauth2.TokenSource {
	auth := &sessionAuthenticator{
		credentials: credentials,
		logger:      slog.Default(),
		store:       tokenFile(tokenPath),
		tokenURL:    "https://" + tokenEndpoint,
	}
	for _, opt := range opts {
		opt(auth)
	}

	// Load cached token from disk if available. The RefreshToken slot holds
	// the Production_tpAuth session cookie.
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

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.tokenURL, nil)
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
	// TrainingPeaks sends a renewed 30-day cookie on some refreshes. Keep it, so
	// the old one running out does not force another browser login.
	for _, c := range resp.Cookies() {
		live := c.MaxAge > 0 || c.MaxAge == 0 && (c.RawExpires == "" || c.Expires.After(time.Now()))
		if c.Name == authCookieName && c.Value != "" && live {
			s.cookie = c.Value
		}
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
	s.logger.Debug("starting browser")
	ctx, cancel := s.createBrowserContext()
	defer cancel()

	tokens := s.captureToken(ctx)

	if _, err := chromedp.Call(ctx, network.Enable, network.EnableParams{}); err != nil {
		return nil, fmt.Errorf("failed to enable network events: %w", err)
	}

	if err := s.performLogin(ctx); err != nil {
		if ctx.Err() == context.DeadlineExceeded {
			return nil, fmt.Errorf("authentication timed out after %v", authTimeout)
		}
		return nil, err
	}

	s.logger.Debug("navigating to calendar to capture token")
	if err := chromedp.Do(ctx, chromedp.Navigate(calendarURL)); err != nil {
		return nil, fmt.Errorf("failed to navigate to calendar: %w", err)
	}

	var token *oauth2.Token
	select {
	case token = <-tokens:
		s.logger.Debug("token captured")
	case <-ctx.Done():
		return nil, fmt.Errorf("timed out waiting for token: %w", ctx.Err())
	}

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
	res, err := chromedp.Call(ctx, storage.GetCookies, storage.GetCookiesParams{})
	if err != nil {
		s.logger.Debug("failed to read session cookie", "error", err)
		return ""
	}
	var value string
	for _, c := range res.Cookies {
		if c.Name == authCookieName {
			value = c.Value
		}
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

// captureToken subscribes to the browser's network responses and sends the
// token from the first /users/v3/token response the web app makes.
func (s *sessionAuthenticator) captureToken(ctx context.Context) <-chan *oauth2.Token {
	responses := chromedp.Events(ctx, network.ResponseReceived)
	tokens := make(chan *oauth2.Token, 1)

	go func() {
		// The iterator ends with an error once ctx ends, so this never outlives
		// the login.
		for ev, err := range responses {
			if err != nil {
				return
			}
			if !strings.Contains(ev.Response.URL, tokenEndpoint) {
				continue
			}
			res, err := chromedp.Call(ctx, network.GetResponseBody, network.GetResponseBodyParams{RequestID: ev.RequestID})
			if err != nil {
				s.logger.Debug("failed to get response body", "error", err)
				continue
			}
			token, err := decodeToken(bytes.NewReader(res.Body))
			if err != nil {
				s.logger.Debug("failed to parse token response", "error", err)
				continue
			}
			s.logger.Debug("captured token from response", "expires_in", time.Until(token.Expiry).Round(time.Second))
			tokens <- token
			return
		}
	}()

	return tokens
}

func (s *sessionAuthenticator) performLogin(ctx context.Context) error {
	s.logger.Debug("navigating to login page")
	if err := chromedp.Do(ctx,
		chromedp.Navigate(loginURL),
		chromedp.WaitVisible(chromedp.CSS(`input[name="Username"]`)),
	); err != nil {
		return fmt.Errorf("failed to navigate to login page: %w", err)
	}

	s.logger.Debug("dismissing cookie banner")
	s.dismissCookieBanner(ctx)

	s.logger.Debug("filling login credentials")
	if err := chromedp.Do(ctx,
		chromedp.Clear(chromedp.CSS(`input[name="Username"]`)),
		chromedp.SendKeys(chromedp.CSS(`input[name="Username"]`), s.credentials.Username),
		chromedp.Clear(chromedp.CSS(`input[name="Password"]`)),
		chromedp.SendKeys(chromedp.CSS(`input[name="Password"]`), s.credentials.Password),
	); err != nil {
		return fmt.Errorf("failed to fill login form: %w", err)
	}

	s.logger.Debug("submitting login form")
	if err := chromedp.Do(ctx,
		chromedp.WaitEnabled(chromedp.CSS(`button[type="submit"]`)),
		chromedp.Click(chromedp.CSS(`button[type="submit"]`)),
	); err != nil {
		return fmt.Errorf("failed to click login button: %w", err)
	}

	s.logger.Debug("waiting for login to complete")
	// Waiting happens under a sub-timeout so the parent context is still
	// usable for diagnosis when the wait expires. A successful submit leaves
	// the login page within a couple of seconds; loginWaitTimeout is generous.
	waitCtx, waitCancel := context.WithTimeout(ctx, loginWaitTimeout)
	err := chromedp.Do(waitCtx,
		chromedp.WaitNotPresent(chromedp.CSS(`input[name="Username"]`)),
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

	if err := chromedp.Do(cookieCtx,
		chromedp.WaitVisible(chromedp.CSS(`#onetrust-accept-btn-handler`)),
		chromedp.Evaluate[chromedp.Void](`document.querySelector("#onetrust-accept-btn-handler").click()`),
		chromedp.WaitNotVisible(chromedp.CSS(`#onetrust-accept-btn-handler`)),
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

	visible, err := chromedp.Run(checkCtx, chromedp.Evaluate[bool](`(() => {
		const el = document.querySelector("#onetrust-accept-btn-handler");
		if (!el) return false;
		const r = el.getBoundingClientRect();
		return r.width > 0 && r.height > 0;
	})()`))
	if err != nil {
		s.logger.Debug("failed to check consent banner visibility", "error", err)
		return false
	}
	return visible
}
