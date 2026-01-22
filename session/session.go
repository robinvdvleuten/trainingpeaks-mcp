// Package session provides authentication mechanisms for the TrainingPeaks API.
package session

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/chromedp/cdproto/network"
	"github.com/chromedp/chromedp"
	"golang.org/x/oauth2"
)

const (
	loginURL      = "https://home.trainingpeaks.com/login"
	calendarURL   = "https://app.trainingpeaks.com/#calendar"
	tokenEndpoint = "tpapi.trainingpeaks.com/users/v3/token"

	authTimeout   = 60 * time.Second
	cookieTimeout = 3 * time.Second
	tokenExpiry   = 23 * time.Hour
)

// Credentials contains the username and password for authentication.
type Credentials struct {
	Username string
	Password string
}

// capturedTokens holds tokens captured during authentication.
type capturedTokens struct {
	mu           sync.Mutex
	accessToken  string
	refreshToken string
	expiresIn    int // seconds until expiry
	done         chan struct{}
	closeOnce    sync.Once
}

// Option is a functional option for configuring the token source.
type Option func(*sessionAuthenticator)

// WithHeadless sets whether to run the browser in headless mode.
func WithHeadless(headless bool) Option {
	return func(s *sessionAuthenticator) {
		s.headless = headless
	}
}

// WithLogger sets a custom logger for the session.
func WithLogger(logger *slog.Logger) Option {
	return func(s *sessionAuthenticator) {
		s.logger = logger
	}
}

// WithTokenStore sets a persistent token store for caching tokens across restarts.
func WithTokenStore(store TokenStore) Option {
	return func(s *sessionAuthenticator) {
		s.store = store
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

// sessionAuthenticator performs browser-based authentication.
// It always authenticates when Token() is called - caching is handled by oauth2.ReuseTokenSource.
type sessionAuthenticator struct {
	credentials Credentials
	headless    bool
	chromePath  string // Path to Chrome executable (e.g., "/headless-shell/headless-shell")
	logger      *slog.Logger
	store       TokenStore
}

// NewTokenSource creates a new oauth2.TokenSource that authenticates via browser session.
// The returned TokenSource caches tokens and only re-authenticates when they expire.
// If a TokenStore is configured, it will load cached tokens on startup and save new tokens after authentication.
func NewTokenSource(credentials Credentials, opts ...Option) oauth2.TokenSource {
	auth := &sessionAuthenticator{
		credentials: credentials,
		headless:    true,
		logger:      slog.Default(),
	}
	for _, opt := range opts {
		opt(auth)
	}

	// Load cached token from disk if available
	var initialToken *oauth2.Token
	if auth.store != nil {
		if t, err := auth.store.Load(); err == nil && t.AccessToken != "" {
			initialToken = t
			auth.logger.Info("loaded cached token",
				"expires_in", time.Until(t.Expiry).Round(time.Minute),
				"has_refresh_token", t.RefreshToken != "")
		}
	}

	return oauth2.ReuseTokenSource(initialToken, auth)
}

// Token authenticates and returns a new token.
// If a TokenStore is configured, it saves the token after successful authentication.
func (s *sessionAuthenticator) Token() (*oauth2.Token, error) {
	s.logger.Info("authenticating with TrainingPeaks via browser")
	token, err := s.authenticate()
	if err != nil {
		return nil, err
	}

	// Save token to disk if store is configured
	if s.store != nil {
		if err := s.store.Save(token); err != nil {
			s.logger.Warn("failed to save token to disk", "error", err)
		} else {
			s.logger.Debug("saved token to disk")
		}
	}

	return token, nil
}

func (s *sessionAuthenticator) authenticate() (*oauth2.Token, error) {
	s.logger.Debug("starting browser", "headless", s.headless)
	ctx, cancel := s.createBrowserContext()
	defer cancel()

	captured := &capturedTokens{done: make(chan struct{})}
	s.setupTokenCapture(ctx, captured)

	if err := chromedp.Run(ctx, network.Enable()); err != nil {
		return nil, fmt.Errorf("failed to enable network events: %w", err)
	}

	if err := s.performLogin(ctx); err != nil {
		return nil, err
	}

	s.logger.Debug("navigating to calendar to capture token")
	if err := chromedp.Run(ctx, chromedp.Navigate(calendarURL)); err != nil {
		return nil, fmt.Errorf("failed to navigate to calendar: %w", err)
	}

	// Wait for token capture or timeout
	select {
	case <-captured.done:
		s.logger.Debug("token captured")
	case <-time.After(10 * time.Second):
		return nil, errors.New("timed out waiting for token")
	case <-ctx.Done():
		return nil, ctx.Err()
	}

	captured.mu.Lock()
	accessToken := captured.accessToken
	refreshToken := captured.refreshToken
	expiresIn := captured.expiresIn
	captured.mu.Unlock()

	if accessToken == "" {
		return nil, errors.New("failed to capture authentication token")
	}

	// Use actual expiry from API response, fall back to default if not provided
	expiry := time.Now().Add(tokenExpiry)
	if expiresIn > 0 {
		expiry = time.Now().Add(time.Duration(expiresIn) * time.Second)
	}

	s.logger.Info("authentication successful",
		"has_refresh_token", refreshToken != "",
		"expires_in", time.Until(expiry).Round(time.Second))

	return &oauth2.Token{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		Expiry:       expiry,
	}, nil
}

func (s *sessionAuthenticator) createBrowserContext() (context.Context, context.CancelFunc) {
	opts := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.Flag("headless", s.headless),
		chromedp.Flag("disable-gpu", true),
		chromedp.Flag("no-sandbox", true),
		chromedp.Flag("disable-dev-shm-usage", true),
		// Memory optimization flags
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
		opts = append(opts, chromedp.ExecPath(s.chromePath))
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

func (s *sessionAuthenticator) setupTokenCapture(ctx context.Context, captured *capturedTokens) {
	chromedp.ListenTarget(ctx, func(ev any) {
		e, ok := ev.(*network.EventResponseReceived)
		if !ok || !strings.Contains(e.Response.URL, tokenEndpoint) {
			return
		}
		go s.extractTokensFromResponse(ctx, e.RequestID, captured)
	})
}

func (s *sessionAuthenticator) extractTokensFromResponse(ctx context.Context, requestID network.RequestID, captured *capturedTokens) {
	var body []byte
	if err := chromedp.Run(ctx, chromedp.ActionFunc(func(ctx context.Context) error {
		var err error
		body, err = network.GetResponseBody(requestID).Do(ctx)
		return err
	})); err != nil {
		s.logger.Debug("failed to get response body", "error", err)
		return
	}

	var resp struct {
		Token struct {
			AccessToken  string `json:"access_token"`
			RefreshToken string `json:"refresh_token"`
			ExpiresIn    int    `json:"expires_in"`
		} `json:"token"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		s.logger.Debug("failed to parse token response", "error", err)
		return
	}

	captured.mu.Lock()
	captured.accessToken = resp.Token.AccessToken
	captured.refreshToken = resp.Token.RefreshToken
	captured.expiresIn = resp.Token.ExpiresIn
	captured.mu.Unlock()

	captured.closeOnce.Do(func() { close(captured.done) })

	s.logger.Debug("captured tokens from response",
		"has_access_token", resp.Token.AccessToken != "",
		"has_refresh_token", resp.Token.RefreshToken != "",
		"expires_in_seconds", resp.Token.ExpiresIn)
}

func (s *sessionAuthenticator) performLogin(ctx context.Context) error {
	s.logger.Debug("navigating to login page")
	if err := chromedp.Run(ctx,
		chromedp.Navigate(loginURL),
		chromedp.WaitVisible(`input[name="Username"]`, chromedp.ByQuery),
	); err != nil {
		if ctx.Err() == context.DeadlineExceeded {
			return fmt.Errorf("authentication timed out after %v", authTimeout)
		}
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
		chromedp.Sleep(500*time.Millisecond),
	); err != nil {
		return fmt.Errorf("failed to fill login form: %w", err)
	}

	s.logger.Debug("submitting login form")
	if err := chromedp.Run(ctx,
		chromedp.WaitEnabled(`button[type="submit"]`, chromedp.ByQuery),
		chromedp.Sleep(300*time.Millisecond),
		chromedp.Click(`button[type="submit"]`, chromedp.ByQuery),
	); err != nil {
		if ctx.Err() == context.DeadlineExceeded {
			return fmt.Errorf("authentication timed out after %v", authTimeout)
		}
		return fmt.Errorf("failed to click login button: %w", err)
	}

	s.logger.Debug("waiting for login to complete")
	if err := chromedp.Run(ctx,
		chromedp.WaitNotPresent(`input[name="Username"]`, chromedp.ByQuery),
	); err != nil {
		if ctx.Err() == context.DeadlineExceeded {
			return fmt.Errorf("authentication timed out after %v", authTimeout)
		}
		return fmt.Errorf("login failed: %w", err)
	}

	s.logger.Debug("login completed")
	return nil
}

func (s *sessionAuthenticator) dismissCookieBanner(ctx context.Context) {
	cookieCtx, cancel := context.WithTimeout(ctx, cookieTimeout)
	defer cancel()

	_ = chromedp.Run(cookieCtx,
		chromedp.WaitVisible(`#onetrust-accept-btn-handler`, chromedp.ByQuery),
		chromedp.Click(`#onetrust-accept-btn-handler`, chromedp.ByQuery),
	)

	// Wait for banner to fully dismiss
	time.Sleep(500 * time.Millisecond)
}
