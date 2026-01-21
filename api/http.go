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

	"golang.org/x/oauth2"
)

const defaultBaseURL = "https://tpapi.trainingpeaks.com"

type httpClient struct {
	client      *http.Client
	baseURL     string
	tokenSource oauth2.TokenSource
	logger      *slog.Logger
}

func newHTTPClient(baseURL string, client *http.Client, ts oauth2.TokenSource, logger *slog.Logger) *httpClient {
	return &httpClient{
		client:      client,
		baseURL:     baseURL,
		tokenSource: ts,
		logger:      logger,
	}
}

func (c *httpClient) do(ctx context.Context, method, endpoint string, body, v any) error {
	start := time.Now()

	var bodyReader io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("marshal body: %w", err)
		}
		bodyReader = bytes.NewReader(b)
	}

	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+endpoint, bodyReader)
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}

	token, err := c.tokenSource.Token()
	if err != nil {
		return fmt.Errorf("get token: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+token.AccessToken)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	c.logger.Debug("request", "method", method, "endpoint", endpoint)

	resp, err := c.client.Do(req)
	if err != nil {
		return fmt.Errorf("do request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		err := c.errorFromResponse(resp)
		c.logger.Error("api error", "method", method, "endpoint", endpoint, "status", resp.StatusCode, "error", err)
		return err
	}

	c.logger.Debug("response", "method", method, "endpoint", endpoint, "status", resp.StatusCode, "duration", time.Since(start))

	if v != nil {
		if err := json.NewDecoder(resp.Body).Decode(v); err != nil {
			return fmt.Errorf("decode response: %w", err)
		}
	}
	return nil
}

func (c *httpClient) doRaw(ctx context.Context, method, endpoint string) ([]byte, error) {
	start := time.Now()

	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	token, err := c.tokenSource.Token()
	if err != nil {
		return nil, fmt.Errorf("get token: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+token.AccessToken)

	c.logger.Debug("request", "method", method, "endpoint", endpoint)

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("do request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, c.errorFromResponse(resp)
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read body: %w", err)
	}

	c.logger.Debug("response", "method", method, "endpoint", endpoint, "status", resp.StatusCode, "duration", time.Since(start), "bytes", len(data))

	return data, nil
}

func (c *httpClient) errorFromResponse(resp *http.Response) error {
	body, _ := io.ReadAll(resp.Body)

	var errResp struct {
		Message string `json:"message"`
		Error   string `json:"error"`
	}

	msg := resp.Status
	if json.Unmarshal(body, &errResp) == nil {
		if errResp.Message != "" {
			msg = errResp.Message
		} else if errResp.Error != "" {
			msg = errResp.Error
		}
	}

	return &Error{StatusCode: resp.StatusCode, Message: msg}
}
