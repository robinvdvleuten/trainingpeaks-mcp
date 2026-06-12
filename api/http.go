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

const (
	defaultBaseURL         = "https://tpapi.trainingpeaks.com"
	defaultAnalysisBaseURL = "https://api.peakswaresb.com"

	// maxErrorBodyBytes caps how much of an error response is read; error
	// payloads are tiny and anything larger is not worth buffering.
	maxErrorBodyBytes = 64 << 10
	// maxRawBodyBytes caps raw downloads (FIT files, attachments) so a
	// misbehaving response cannot allocate unbounded memory.
	maxRawBodyBytes = 100 << 20
)

type httpClient struct {
	client          *http.Client
	baseURL         string
	analysisBaseURL string
	tokenSource     oauth2.TokenSource
	logger          *slog.Logger
}

func newHTTPClient(baseURL, analysisBaseURL string, client *http.Client, ts oauth2.TokenSource, logger *slog.Logger) *httpClient {
	return &httpClient{
		client:          client,
		baseURL:         baseURL,
		analysisBaseURL: analysisBaseURL,
		tokenSource:     ts,
		logger:          logger,
	}
}

func (c *httpClient) do(ctx context.Context, method, endpoint string, body, v any) error {
	return c.doURL(ctx, method, c.baseURL+endpoint, body, v, nil)
}

func (c *httpClient) doAnalysis(ctx context.Context, method, endpoint string, body, v any) error {
	headers := map[string]string{
		"Accept":  "application/json, text/javascript, */*; q=0.01",
		"Origin":  "https://app.trainingpeaks.com",
		"Referer": "https://app.trainingpeaks.com/",
	}
	return c.doURL(ctx, method, c.analysisBaseURL+endpoint, body, v, headers)
}

func (c *httpClient) doURL(ctx context.Context, method, url string, body, v any, headers map[string]string) error {
	start := time.Now()

	var bodyReader io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("marshal body: %w", err)
		}
		bodyReader = bytes.NewReader(b)
	}

	req, err := http.NewRequestWithContext(ctx, method, url, bodyReader)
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
	for key, value := range headers {
		req.Header.Set(key, value)
	}

	c.logger.Debug("request", "method", method, "url", url)

	resp, err := c.client.Do(req)
	if err != nil {
		return fmt.Errorf("do request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		err := c.errorFromResponse(resp)
		c.logger.Error("api error", "method", method, "url", url, "status", resp.StatusCode, "error", err)
		return err
	}

	c.logger.Debug("response", "method", method, "url", url, "status", resp.StatusCode, "duration", time.Since(start))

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

	data, err := io.ReadAll(io.LimitReader(resp.Body, maxRawBodyBytes+1))
	if err != nil {
		return nil, fmt.Errorf("read body: %w", err)
	}
	if len(data) > maxRawBodyBytes {
		return nil, fmt.Errorf("response body exceeds %d bytes", maxRawBodyBytes)
	}

	c.logger.Debug("response", "method", method, "endpoint", endpoint, "status", resp.StatusCode, "duration", time.Since(start), "bytes", len(data))

	return data, nil
}

func (c *httpClient) errorFromResponse(resp *http.Response) error {
	body, _ := io.ReadAll(io.LimitReader(resp.Body, maxErrorBodyBytes))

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
