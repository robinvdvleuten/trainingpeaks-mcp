package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"time"

	"golang.org/x/oauth2"
)

const (
	defaultBaseURL          = "https://tpapi.trainingpeaks.com"
	defaultPeakswareBaseURL = "https://api.peakswaresb.com"

	// maxErrorBodyBytes caps how much of an error response is read; error
	// payloads are tiny and anything larger is not worth buffering.
	maxErrorBodyBytes = 64 << 10
)

// peakswareHeaders are sent to api.peakswaresb.com, which only answers
// requests that look like they come from the TrainingPeaks web app.
var peakswareHeaders = map[string]string{
	"Accept":  "application/json, text/javascript, */*; q=0.01",
	"Origin":  "https://app.trainingpeaks.com",
	"Referer": "https://app.trainingpeaks.com/",
}

type httpClient struct {
	client           *http.Client
	baseURL          string
	peakswareBaseURL string
	tokenSource      oauth2.TokenSource
	logger           *slog.Logger
}

func (c *httpClient) do(ctx context.Context, method, endpoint string, body, v any) error {
	return c.doURL(ctx, method, c.baseURL+endpoint, body, v, nil)
}

func (c *httpClient) doPeaksware(ctx context.Context, method, endpoint string, body, v any) error {
	return c.doURL(ctx, method, c.peakswareBaseURL+endpoint, body, v, peakswareHeaders)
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
		err := errorFromResponse(resp)
		c.logger.Error("api error", "method", method, "url", url, "status", resp.StatusCode, "error", err)
		return err
	}

	c.logger.Debug("response", "method", method, "url", url, "status", resp.StatusCode, "duration", time.Since(start))

	if v != nil {
		// Writes often answer 204 or an empty 200; that is success, not a decode error.
		if err := json.NewDecoder(resp.Body).Decode(v); err != nil && !errors.Is(err, io.EOF) {
			return fmt.Errorf("decode response: %w", err)
		}
	}
	return nil
}

func errorFromResponse(resp *http.Response) error {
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
