package api

import (
	"log/slog"
	"net/http"
)

// ClientOption is a functional option for configuring the Client.
type ClientOption func(*Client)

// WithTokenSource sets the token source for authentication.
func WithTokenSource(ts TokenSource) ClientOption {
	return func(c *Client) {
		c.tokenSource = ts
	}
}

// WithToken sets a static token for authentication.
// This is a convenience option for when you already have a token.
func WithToken(token *Token) ClientOption {
	return func(c *Client) {
		c.tokenSource = &staticTokenSource{token: token}
	}
}

// WithBaseURL sets a custom base URL for the API.
func WithBaseURL(baseURL string) ClientOption {
	return func(c *Client) {
		c.baseURL = baseURL
	}
}

// WithHTTPClient sets a custom HTTP client.
func WithHTTPClient(httpClient *http.Client) ClientOption {
	return func(c *Client) {
		c.httpClient = httpClient
	}
}

// WithLogger sets a custom logger for the client.
func WithLogger(logger *slog.Logger) ClientOption {
	return func(c *Client) {
		c.logger = logger
	}
}

// staticTokenSource is a TokenSource that always returns the same token.
type staticTokenSource struct {
	token *Token
}

// Token returns the static token.
func (s *staticTokenSource) Token() (*Token, error) {
	return s.token, nil
}

// StaticTokenSource creates a TokenSource that always returns the given token.
func StaticTokenSource(token *Token) TokenSource {
	return &staticTokenSource{token: token}
}
