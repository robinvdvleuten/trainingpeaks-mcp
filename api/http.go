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

// tokenInvalidator is implemented by token sources (such as session.TokenSource)
// that support dropping a cached access token when TrainingPeaks answers 401.
type tokenInvalidator interface {
	Invalidate()
}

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
	cache            *responseCache
}

func (c *httpClient) do(ctx context.Context, method, endpoint string, body, v any) error {
	return c.doURL(ctx, method, c.baseURL+endpoint, body, v, nil)
}

func (c *httpClient) doPeaksware(ctx context.Context, method, endpoint string, body, v any) error {
	return c.doURL(ctx, method, c.peakswareBaseURL+endpoint, body, v, peakswareHeaders)
}

// getCached performs a GET against the TrainingPeaks API, serving a cached
// response for ttl when available.
func (c *httpClient) getCached(ctx context.Context, endpoint string, ttl time.Duration, v any) error {
	return c.getCachedURL(ctx, c.baseURL+endpoint, nil, ttl, v)
}

// getPeakswareCached performs a cached GET against the Peaksware API.
func (c *httpClient) getPeakswareCached(ctx context.Context, endpoint string, ttl time.Duration, v any) error {
	return c.getCachedURL(ctx, c.peakswareBaseURL+endpoint, peakswareHeaders, ttl, v)
}

func (c *httpClient) invalidateCache(endpoint string) {
	c.cache.delete(c.baseURL + endpoint)
}

func (c *httpClient) getCachedURL(ctx context.Context, url string, headers map[string]string, ttl time.Duration, v any) error {
	if raw, ok := c.cache.get(url); ok {
		if v == nil || len(raw) == 0 {
			return nil
		}
		if err := json.Unmarshal(raw, v); err != nil {
			return fmt.Errorf("decode cached response: %w", err)
		}
		return nil
	}

	raw, err := c.doURLRaw(ctx, http.MethodGet, url, nil, headers)
	if err != nil {
		return err
	}
	if v != nil && len(raw) > 0 {
		if err := json.Unmarshal(raw, v); err != nil {
			return fmt.Errorf("decode response: %w", err)
		}
	}
	c.cache.set(url, raw, ttl)
	return nil
}

func (c *httpClient) doURL(ctx context.Context, method, url string, body, v any, headers map[string]string) error {
	raw, err := c.doURLRaw(ctx, method, url, body, headers)
	if err != nil {
		return err
	}
	if v != nil && len(raw) > 0 {
		// Writes often answer 204 or an empty 200; that is success, not a decode error.
		if err := json.NewDecoder(bytes.NewReader(raw)).Decode(v); err != nil && !errors.Is(err, io.EOF) {
			return fmt.Errorf("decode response: %w", err)
		}
	}
	return nil
}

func (c *httpClient) doURLRaw(ctx context.Context, method, url string, body any, headers map[string]string) ([]byte, error) {
	var bodyBytes []byte
	if body != nil {
		var err error
		bodyBytes, err = json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("marshal body: %w", err)
		}
	}

	inv, canRetry := c.tokenSource.(tokenInvalidator)
	for attempt := 0; attempt < 2; attempt++ {
		start := time.Now()

		var bodyReader io.Reader
		if bodyBytes != nil {
			bodyReader = bytes.NewReader(bodyBytes)
		}

		req, err := http.NewRequestWithContext(ctx, method, url, bodyReader)
		if err != nil {
			return nil, fmt.Errorf("create request: %w", err)
		}

		token, err := c.tokenSource.Token()
		if err != nil {
			return nil, fmt.Errorf("get token: %w", err)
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
			return nil, fmt.Errorf("do request: %w", err)
		}

		if resp.StatusCode == http.StatusUnauthorized && attempt == 0 && canRetry {
			_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, maxErrorBodyBytes))
			resp.Body.Close()
			c.logger.Info("received 401 from TrainingPeaks; invalidating token and retrying once", "method", method, "url", url)
			inv.Invalidate()
			continue
		}

		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			err := errorFromResponse(resp)
			resp.Body.Close()
			c.logger.Error("api error", "method", method, "url", url, "status", resp.StatusCode, "error", err)
			return nil, err
		}

		raw, readErr := io.ReadAll(resp.Body)
		resp.Body.Close()
		if readErr != nil {
			return nil, fmt.Errorf("read response: %w", readErr)
		}

		c.logger.Debug("response", "method", method, "url", url, "status", resp.StatusCode, "duration", time.Since(start))
		return raw, nil
	}

	return nil, errors.New("api: unexpected retry exhaustion")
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
