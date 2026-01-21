package api

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"time"
)

const defaultBaseURL = "https://tpapi.trainingpeaks.com"

// httpClient handles HTTP requests to the TrainingPeaks API.
type httpClient struct {
	client      *http.Client
	baseURL     string
	tokenSource TokenSource
	logger      *slog.Logger
}

// newHTTPClient creates a new httpClient.
func newHTTPClient(baseURL string, client *http.Client, tokenSource TokenSource, logger *slog.Logger) *httpClient {
	if client == nil {
		client = http.DefaultClient
	}
	if logger == nil {
		logger = slog.Default()
	}
	return &httpClient{
		client:      client,
		baseURL:     baseURL,
		tokenSource: tokenSource,
		logger:      logger,
	}
}

// do performs an HTTP request and decodes the JSON response into v.
func (c *httpClient) do(ctx context.Context, method, endpoint string, body interface{}, v interface{}) error {
	start := time.Now()

	var bodyReader io.Reader
	if body != nil {
		jsonBody, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("failed to marshal request body: %w", err)
		}
		bodyReader = bytes.NewReader(jsonBody)
	}

	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+endpoint, bodyReader)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	token, err := c.tokenSource.Token()
	if err != nil {
		return fmt.Errorf("failed to get token: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+token.AccessToken)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	c.logger.Debug("API request", "method", method, "endpoint", endpoint)

	resp, err := c.client.Do(req)
	if err != nil {
		c.logger.Error("API request failed", "method", method, "endpoint", endpoint, "error", err)
		return fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	duration := time.Since(start)

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		c.logger.Warn("API error response", "method", method, "endpoint", endpoint, "status", resp.StatusCode, "duration", duration)
		return c.handleErrorResponse(resp)
	}

	c.logger.Debug("API response", "method", method, "endpoint", endpoint, "status", resp.StatusCode, "duration", duration)

	if v != nil {
		if err := json.NewDecoder(resp.Body).Decode(v); err != nil {
			return fmt.Errorf("failed to decode response: %w", err)
		}
	}

	return nil
}

// doRaw performs an HTTP request and returns the raw response body.
func (c *httpClient) doRaw(ctx context.Context, method, endpoint string) ([]byte, error) {
	start := time.Now()

	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	token, err := c.tokenSource.Token()
	if err != nil {
		return nil, fmt.Errorf("failed to get token: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+token.AccessToken)

	c.logger.Debug("API request (raw)", "method", method, "endpoint", endpoint)

	resp, err := c.client.Do(req)
	if err != nil {
		c.logger.Error("API request failed", "method", method, "endpoint", endpoint, "error", err)
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	duration := time.Since(start)

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		c.logger.Warn("API error response", "method", method, "endpoint", endpoint, "status", resp.StatusCode, "duration", duration)
		return nil, c.handleErrorResponse(resp)
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	c.logger.Debug("API response (raw)", "method", method, "endpoint", endpoint, "status", resp.StatusCode, "duration", duration, "bytes", len(data))

	return data, nil
}

func (c *httpClient) handleErrorResponse(resp *http.Response) error {
	body, _ := io.ReadAll(resp.Body)

	var errResp struct {
		Message string `json:"message"`
		Error   string `json:"error"`
	}

	message := resp.Status
	if err := json.Unmarshal(body, &errResp); err == nil {
		if errResp.Message != "" {
			message = errResp.Message
		} else if errResp.Error != "" {
			message = errResp.Error
		}
	}

	return NewHTTPError(resp.StatusCode, message)
}
