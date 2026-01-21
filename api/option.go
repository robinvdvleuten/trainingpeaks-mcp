package api

import (
	"log/slog"
	"net/http"
)

// config holds client configuration.
type config struct {
	baseURL     string
	httpClient  *http.Client
	tokenSource TokenSource
	logger      *slog.Logger
}

// Option configures the Client.
type Option func(*config)

// WithTokenSource sets the token source for authentication.
func WithTokenSource(ts TokenSource) Option {
	return func(c *config) { c.tokenSource = ts }
}

// WithToken sets a static token for authentication.
func WithToken(token *Token) Option {
	return func(c *config) { c.tokenSource = StaticTokenSource(token) }
}

// WithBaseURL sets a custom base URL for the API.
func WithBaseURL(url string) Option {
	return func(c *config) { c.baseURL = url }
}

// WithHTTPClient sets a custom HTTP client.
func WithHTTPClient(hc *http.Client) Option {
	return func(c *config) { c.httpClient = hc }
}

// WithLogger sets a custom logger.
func WithLogger(l *slog.Logger) Option {
	return func(c *config) { c.logger = l }
}

// StaticTokenSource returns a TokenSource that always returns the given token.
func StaticTokenSource(token *Token) TokenSource {
	return staticTokenSource{token}
}

type staticTokenSource struct{ token *Token }

func (s staticTokenSource) Token() (*Token, error) { return s.token, nil }
