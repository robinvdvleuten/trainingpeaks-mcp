// Package auth provides authentication mechanisms for the TrainingPeaks API.
package auth

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/chromedp/cdproto/network"
	"github.com/chromedp/chromedp"

	"github.com/robinvdvleuten/trainingpeaks-mcp/api"
)

const (
	loginURL    = "https://home.trainingpeaks.com/login"
	calendarURL = "https://app.trainingpeaks.com/#calendar"
	apiBase     = "tpapi.trainingpeaks.com"
	userAPI     = "https://tpapi.trainingpeaks.com/users/v3/user"

	authTimeout   = 60 * time.Second
	cookieTimeout = 3 * time.Second
	tokenExpiry   = 23 * time.Hour
)

// Credentials contains the username and password for authentication.
type Credentials struct {
	Username string
	Password string
}

// SessionOption is a functional option for configuring SessionSource.
type SessionOption func(*SessionSource)

// WithHeadless sets whether to run the browser in headless mode.
func WithHeadless(headless bool) SessionOption {
	return func(s *SessionSource) {
		s.headless = headless
	}
}

// WithLogger sets a custom logger for the session.
func WithLogger(logger *slog.Logger) SessionOption {
	return func(s *SessionSource) {
		s.logger = logger
	}
}

// SessionSource implements api.TokenSource using browser-based authentication.
type SessionSource struct {
	credentials Credentials
	headless    bool
	logger      *slog.Logger

	mu    sync.Mutex
	token *api.Token
}

// NewSessionSource creates a new SessionSource with the given credentials.
func NewSessionSource(credentials Credentials, opts ...SessionOption) *SessionSource {
	s := &SessionSource{
		credentials: credentials,
		headless:    true,
		logger:      slog.Default(),
	}
	for _, opt := range opts {
		opt(s)
	}
	return s
}

// Token returns a valid token, authenticating if necessary.
func (s *SessionSource) Token() (*api.Token, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.token != nil && !s.isExpired() {
		s.logger.Debug("using cached token", "expires_at", s.token.ExpiresAt)
		return s.token, nil
	}

	s.logger.Info("authenticating with TrainingPeaks")
	token, err := s.authenticate()
	if err != nil {
		return nil, err
	}
	s.token = token
	return token, nil
}

func (s *SessionSource) isExpired() bool {
	if s.token == nil || s.token.ExpiresAt.IsZero() {
		return true
	}
	return time.Now().After(s.token.ExpiresAt)
}

func (s *SessionSource) authenticate() (*api.Token, error) {
	s.logger.Debug("starting browser", "headless", s.headless)
	ctx, cancel := s.createBrowserContext()
	defer cancel()

	var capturedToken string
	s.setupTokenCapture(ctx, &capturedToken)

	if err := chromedp.Run(ctx, network.Enable()); err != nil {
		return nil, fmt.Errorf("failed to enable network events: %w", err)
	}

	if err := s.performLogin(ctx); err != nil {
		return nil, err
	}

	s.logger.Debug("navigating to calendar to capture token")
	if err := chromedp.Run(ctx,
		chromedp.Navigate(calendarURL),
		chromedp.Sleep(5*time.Second),
	); err != nil {
		return nil, fmt.Errorf("failed to navigate to calendar: %w", err)
	}

	if capturedToken == "" {
		return nil, errors.New("failed to capture authentication token")
	}
	s.logger.Debug("token captured successfully")

	s.logger.Debug("fetching athlete ID")
	athleteID, err := s.fetchAthleteID(capturedToken)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch athlete ID: %w", err)
	}
	s.logger.Info("authentication successful", "athlete_id", athleteID)

	return &api.Token{
		AccessToken: capturedToken,
		AthleteID:   athleteID,
		ExpiresAt:   time.Now().Add(tokenExpiry),
	}, nil
}

func (s *SessionSource) createBrowserContext() (context.Context, context.CancelFunc) {
	opts := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.Flag("headless", s.headless),
		chromedp.Flag("disable-gpu", true),
		chromedp.Flag("no-sandbox", true),
	)

	allocCtx, allocCancel := chromedp.NewExecAllocator(context.Background(), opts...)
	ctx, ctxCancel := chromedp.NewContext(allocCtx)
	ctx, timeoutCancel := context.WithTimeout(ctx, authTimeout)

	return ctx, func() {
		timeoutCancel()
		ctxCancel()
		allocCancel()
	}
}

func (s *SessionSource) setupTokenCapture(ctx context.Context, token *string) {
	chromedp.ListenTarget(ctx, func(ev interface{}) {
		if *token != "" {
			return
		}
		e, ok := ev.(*network.EventRequestWillBeSent)
		if !ok || !strings.Contains(e.Request.URL, apiBase) {
			return
		}
		for key, val := range e.Request.Headers {
			if strings.EqualFold(key, "authorization") {
				if authStr, ok := val.(string); ok && strings.HasPrefix(authStr, "Bearer ") {
					*token = strings.TrimPrefix(authStr, "Bearer ")
					return
				}
			}
		}
	})
}

func (s *SessionSource) performLogin(ctx context.Context) error {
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

func (s *SessionSource) dismissCookieBanner(ctx context.Context) {
	cookieCtx, cancel := context.WithTimeout(ctx, cookieTimeout)
	defer cancel()

	_ = chromedp.Run(cookieCtx,
		chromedp.WaitVisible(`#onetrust-accept-btn-handler`, chromedp.ByQuery),
		chromedp.Click(`#onetrust-accept-btn-handler`, chromedp.ByQuery),
	)

	// Wait for banner to fully dismiss
	time.Sleep(500 * time.Millisecond)
}

func (s *SessionSource) fetchAthleteID(token string) (int, error) {
	req, err := http.NewRequest("GET", userAPI, nil)
	if err != nil {
		return 0, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("user API returned status %d", resp.StatusCode)
	}

	var data struct {
		User struct {
			UserID int `json:"userId"`
		} `json:"user"`
		Athletes []struct {
			AthleteID int `json:"athleteId"`
		} `json:"athletes"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return 0, err
	}

	if len(data.Athletes) > 0 {
		return data.Athletes[0].AthleteID, nil
	}
	return data.User.UserID, nil
}
