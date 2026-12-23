package hithinkfinance

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// RetryPolicy bounds retries for idempotent GET requests.
type RetryPolicy struct {
	MaxAttempts    int // total attempts including the first; default 3
	BaseDelay      time.Duration
	MaxDelay       time.Duration
	JitterFraction float64 // random +/- fraction of calculated delay; default 0.2
	DisableJitter  bool    // set true to disable the default jitter
}

// RetryEvent is emitted before a retry. It intentionally excludes URL query and credentials.
type RetryEvent struct {
	Path       string
	Attempt    int
	Delay      time.Duration
	HTTPStatus int
	Code       int
}

func (c *Client) getWithRetry(ctx context.Context, path string, params Params) (*APIResponse, error) {
	var lastErr error
	for attempt := 1; attempt <= c.retry.MaxAttempts; attempt++ {
		resp, apiErr, retryable, retryAfter, err := c.getOnce(ctx, path, params)
		if err == nil && apiErr == nil {
			return resp, nil
		}
		if err != nil {
			lastErr = err
		} else {
			lastErr = apiErr
		}
		if attempt >= c.retry.MaxAttempts || !retryable || ctx.Err() != nil {
			return nil, lastErr
		}
		delay := c.retryDelay(attempt)
		if retryAfter > delay {
			delay = retryAfter
		}
		if c.onRetry != nil {
			e := RetryEvent{Path: path, Attempt: attempt, Delay: delay}
			if apiErr != nil {
				e.HTTPStatus, e.Code = apiErr.HTTPStatus, apiErr.Code
			}
			c.onRetry(e)
		}
		timer := time.NewTimer(delay)
		select {
		case <-ctx.Done():
			timer.Stop()
			return nil, ctx.Err()
		case <-timer.C:
		}
	}
	return nil, lastErr
}

func (c *Client) retryDelay(attempt int) time.Duration {
	d := c.retry.BaseDelay
	for i := 1; i < attempt && d < c.retry.MaxDelay; i++ {
		d *= 2
	}
	if d > c.retry.MaxDelay {
		d = c.retry.MaxDelay
	}
	if f := c.retry.JitterFraction; f > 0 {
		span := float64(d) * f
		// Global math/rand functions are concurrency-safe.
		d = time.Duration(float64(d) - span + rand.Float64()*2*span)
	}
	if d < 0 {
		return 0
	}
	return d
}

func (c *Client) getOnce(ctx context.Context, path string, params Params) (*APIResponse, *APIError, bool, time.Duration, error) {
	u, err := urlFor(c.baseURL, path, params)
	if err != nil {
		return nil, nil, false, 0, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, nil, false, 0, err
	}
	req.Header.Set("X-api-key", c.apiKey)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", c.userAgent)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return nil, nil, false, 0, ctx.Err()
		}
		return nil, nil, isTemporaryNetworkError(err), 0, err
	}
	defer resp.Body.Close()
	body, readErr := readLimited(resp.Body, c.maxResponseBytes)
	if readErr != nil {
		return nil, nil, false, 0, readErr
	}

	var wire struct {
		Code      *int            `json:"code"`
		Message   string          `json:"message"`
		RequestID string          `json:"request_id"`
		Data      json.RawMessage `json:"data"`
	}
	parseErr := json.Unmarshal(body, &wire)
	if parseErr != nil || wire.Code == nil {
		if resp.StatusCode != http.StatusOK {
			apiErr := &APIError{HTTPStatus: resp.StatusCode, Message: "non-JSON HTTP error response"}
			return nil, apiErr, resp.StatusCode >= 500, parseRetryAfter(resp.Header.Get("Retry-After")), nil
		}
		if parseErr != nil {
			return nil, nil, false, 0, fmt.Errorf("hithink finance: invalid JSON response: %w", parseErr)
		}
		return nil, nil, false, 0, errors.New("hithink finance: response is missing required code field")
	}
	envelope := APIResponse{Code: *wire.Code, Message: wire.Message, RequestID: wire.RequestID, Data: wire.Data, HTTPStatus: resp.StatusCode}
	if resp.StatusCode != http.StatusOK {
		apiErr := &APIError{HTTPStatus: resp.StatusCode, Code: envelope.Code, Message: envelope.Message, RequestID: envelope.RequestID}
		return nil, apiErr, isRetryableAPIError(apiErr, resp.StatusCode), parseRetryAfter(resp.Header.Get("Retry-After")), nil
	}
	if envelope.Code != 0 {
		apiErr := &APIError{HTTPStatus: resp.StatusCode, Code: envelope.Code, Message: envelope.Message, RequestID: envelope.RequestID}
		return nil, apiErr, isRetryableAPIError(apiErr, resp.StatusCode), parseRetryAfter(resp.Header.Get("Retry-After")), nil
	}
	return &envelope, nil, false, 0, nil
}

func isRetryableAPIError(e *APIError, status int) bool {
	if e == nil {
		return false
	}
	if e.Code == 4001 {
		return e.Message == "rate_limited"
	} // daily_limited must stop
	if e.Code >= 5000 && e.Code <= 5999 {
		return true
	}
	return status >= 500 && status <= 599
}

func isTemporaryNetworkError(err error) bool {
	if err == nil {
		return false
	}
	var opErr *net.OpError
	if errors.As(err, &opErr) {
		return true
	}
	var dnsErr *net.DNSError
	if errors.As(err, &dnsErr) {
		return dnsErr.IsTemporary || dnsErr.IsTimeout
	}
	var ne net.Error
	if errors.As(err, &ne) {
		return ne.Timeout() || ne.Temporary()
	}
	// Certificate validation, malformed URLs and other non-network failures are permanent.
	return false
}

func parseRetryAfter(v string) time.Duration {
	v = strings.TrimSpace(v)
	if v == "" {
		return 0
	}
	if seconds, err := strconv.Atoi(v); err == nil && seconds >= 0 {
		return time.Duration(seconds) * time.Second
	}
	if t, err := http.ParseTime(v); err == nil {
		d := time.Until(t)
		if d > 0 {
			return d
		}
	}
	return 0
}
