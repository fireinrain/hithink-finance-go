package hithinkfinance

import (
	"fmt"
	"io"
	"net/url"
	"strings"
)

func urlFor(base, path string, params Params) (string, error) {
	if !strings.HasPrefix(path, "/api/") || strings.Contains(path, "..") {
		return "", ErrInvalidPath
	}
	baseURL, err := url.Parse(base)
	if err != nil {
		return "", err
	}
	baseURL.Path = strings.TrimRight(baseURL.Path, "/") + path
	if len(params) > 0 {
		q := url.Values(params).Encode()
		if q != "" {
			baseURL.RawQuery = q
		}
	}
	return baseURL.String(), nil
}

func readLimited(r io.Reader, max int64) ([]byte, error) {
	b, err := io.ReadAll(io.LimitReader(r, max+1))
	if err != nil {
		return nil, fmt.Errorf("hithink finance: read response: %w", err)
	}
	if int64(len(b)) > max {
		return nil, fmt.Errorf("hithink finance: response exceeds configured limit (%d bytes)", max)
	}
	return b, nil
}
