package hithinkfinance

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
)

var ErrNoData = errors.New("hithink finance: response data is null or empty")

// APIResponse is the common REST response envelope. Data is intentionally raw to
// preserve unknown/new fields and explicit null values across upstream schema changes.
type APIResponse struct {
	Code       int             `json:"code"`
	Message    string          `json:"message"`
	RequestID  string          `json:"request_id"`
	Data       json.RawMessage `json:"data"`
	HTTPStatus int             `json:"-"`
}

// Decode unmarshals Data into dst without changing or normalizing field values.
func (r *APIResponse) Decode(dst any) error {
	if r == nil || len(bytes.TrimSpace(r.Data)) == 0 || bytes.Equal(bytes.TrimSpace(r.Data), []byte("null")) {
		return ErrNoData
	}
	if dst == nil {
		return errors.New("hithink finance: Decode destination must not be nil")
	}
	if err := json.Unmarshal(r.Data, dst); err != nil {
		return fmt.Errorf("hithink finance: decode data: %w", err)
	}
	return nil
}

// APIError represents an HTTP or business-level API failure.
type APIError struct {
	HTTPStatus int
	Code       int
	Message    string
	RequestID  string
}

func (e *APIError) Error() string {
	if e == nil {
		return "hithink finance: unknown API error"
	}
	if e.RequestID != "" {
		return fmt.Sprintf("hithink finance: HTTP %d code %d: %s (request_id=%s)", e.HTTPStatus, e.Code, e.Message, e.RequestID)
	}
	return fmt.Sprintf("hithink finance: HTTP %d code %d: %s", e.HTTPStatus, e.Code, e.Message)
}

// IsDailyLimited reports the documented daily-quota condition, which must not be retried.
func (e *APIError) IsDailyLimited() bool {
	return e != nil && e.Code == 4001 && e.Message == "daily_limited"
}

// IsRateLimited reports the documented per-second rate limit.
func (e *APIError) IsRateLimited() bool {
	return e != nil && e.Code == 4001 && e.Message == "rate_limited"
}
