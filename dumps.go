package hithinkfinance

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

type redactedTransportError struct{ err error }

func (e redactedTransportError) Error() string { return "transport error (URL redacted)" }
func (e redactedTransportError) Unwrap() error { return e.err }

// DumpDownloadInfo is returned by the three Market Dumps signing endpoints.
// Treat PresignedURL as a short-lived secret (the upstream documentation says ~5 minutes).
type DumpDownloadInfo struct {
	PresignedURL          string `json:"presigned_url"`
	PresignedURLExpiresAt string `json:"presigned_url_expires_at"`
}

// DecodeDownloadInfo extracts a presigned URL without logging or persisting it.
func DecodeDownloadInfo(resp *APIResponse) (DumpDownloadInfo, error) {
	var out DumpDownloadInfo
	if resp == nil {
		return out, errors.New("hithink finance: nil dump response")
	}
	if err := resp.Decode(&out); err != nil {
		return out, err
	}
	if strings.TrimSpace(out.PresignedURL) == "" {
		return out, errors.New("hithink finance: dump response has no presigned_url")
	}
	u, err := url.Parse(out.PresignedURL)
	if err != nil || u.Scheme != "https" || u.Host == "" || u.User != nil {
		return out, errors.New("hithink finance: invalid presigned download URL")
	}
	return out, nil
}

// DownloadParquet streams a signed download into dst. It deliberately does NOT send
// X-api-key to the object-storage host. The signed URL is sensitive and must not be logged.
// The request is controlled by ctx; set Options.DownloadTimeout for a separate total timeout.
func (c *Client) DownloadParquet(ctx context.Context, presignedURL string, dst io.Writer) (int64, error) {
	if ctx == nil {
		return 0, errors.New("hithink finance: context must not be nil")
	}
	if dst == nil {
		return 0, errors.New("hithink finance: download destination must not be nil")
	}
	u, err := url.Parse(presignedURL)
	if err != nil || u.Scheme != "https" || u.Host == "" || u.User != nil {
		return 0, errors.New("hithink finance: invalid presigned download URL")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return 0, err
	}
	req.Header.Set("User-Agent", c.userAgent)

	downloadClient := *c.httpClient
	if c.downloadTimeout > 0 {
		downloadClient.Timeout = c.downloadTimeout
	} else {
		downloadClient.Timeout = 0 // large files are controlled by ctx, not the JSON request timeout
	}
	resp, err := downloadClient.Do(req)
	if err != nil {
		return 0, fmt.Errorf("hithink finance: dump download failed: %w", redactedTransportError{err: err})
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("hithink finance: dump download returned HTTP %d", resp.StatusCode)
	}
	n, err := io.Copy(dst, resp.Body)
	if err != nil {
		return n, fmt.Errorf("hithink finance: write dump: %w", err)
	}
	return n, nil
}

// DecodeData decodes the data envelope into T. It preserves the distinction between null data and zero values.
func DecodeData[T any](resp *APIResponse) (T, error) {
	var out T
	if resp == nil {
		return out, errors.New("hithink finance: nil response")
	}
	if err := resp.Decode(&out); err != nil {
		return out, err
	}
	return out, nil
}
