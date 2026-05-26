package api

import (
	"log/slog"
	"net/http"

	"golang.org/x/oauth2"
)

// config holds client configuration.
type config struct {
	baseURL         string
	analysisBaseURL string
	httpClient      *http.Client
	tokenSource     oauth2.TokenSource
	logger          *slog.Logger
}

// Option configures the Client.
type Option func(*config)

// WithTokenSource sets the token source for authentication.
func WithTokenSource(ts oauth2.TokenSource) Option {
	return func(c *config) { c.tokenSource = ts }
}

// WithToken sets a static token for authentication.
func WithToken(token *oauth2.Token) Option {
	return func(c *config) { c.tokenSource = oauth2.StaticTokenSource(token) }
}

// WithBaseURL sets a custom base URL for the API.
func WithBaseURL(url string) Option {
	return func(c *config) { c.baseURL = url }
}

// WithAnalysisBaseURL sets a custom base URL for the workout analysis API.
func WithAnalysisBaseURL(url string) Option {
	return func(c *config) { c.analysisBaseURL = url }
}

// WithHTTPClient sets a custom HTTP client.
func WithHTTPClient(hc *http.Client) Option {
	return func(c *config) { c.httpClient = hc }
}

// WithLogger sets a custom logger.
func WithLogger(l *slog.Logger) Option {
	return func(c *config) { c.logger = l }
}
