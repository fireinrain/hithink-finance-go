package hithinkfinance

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

const (
	// DefaultBaseURL is the official REST API host.
	DefaultBaseURL = "https://fuyao.aicubes.cn"
	APIKeyEnv      = "HITHINK_FINANCE_API_KEY"
)

var (
	ErrMissingAPIKey = errors.New("hithink finance: API key is required")
	ErrInvalidPath   = errors.New("hithink finance: endpoint path must be a relative /api/ path")
)

// Params contains query-string parameters. Values are passed to the server unchanged.
// Use url.Values so repeated keys and comma-separated values are both supported.
type Params = url.Values

// Options configures a Client. Zero values are replaced with conservative defaults.
type Options struct {
	APIKey           string
	BaseURL          string
	HTTPClient       *http.Client
	Timeout          time.Duration
	Retry            RetryPolicy
	MaxConcurrent    int
	MaxResponseBytes int64
	DownloadTimeout  time.Duration // zero means governed by the caller context
	UserAgent        string
	OnRetry          func(RetryEvent)
}

// Client is safe for concurrent use. It does not cache responses or perform implicit pagination.
type Client struct {
	baseURL          string
	apiKey           string
	httpClient       *http.Client
	retry            RetryPolicy
	maxResponseBytes int64
	downloadTimeout  time.Duration
	userAgent        string
	onRetry          func(RetryEvent)
	semaphore        chan struct{}

	Meta    *MetaService
	AShare  *AShareService
	Index   *IndexService
	HKShare *HKShareService
	Fund    *FundService
	Futures *FuturesService
	Options *OptionsService
	News    *NewsService
	Dumps   *DumpsService
}

// NewClient constructs a production-ready client.
func NewClient(opts Options) (*Client, error) {
	key := strings.TrimSpace(opts.APIKey)
	if key == "" {
		return nil, ErrMissingAPIKey
	}

	base := strings.TrimRight(strings.TrimSpace(opts.BaseURL), "/")
	if base == "" {
		base = DefaultBaseURL
	}
	u, err := url.Parse(base)
	if err != nil || u.Scheme == "" || u.Host == "" || (u.Scheme != "https" && u.Scheme != "http") {
		return nil, fmt.Errorf("hithink finance: invalid base URL %q", opts.BaseURL)
	}

	hc := opts.HTTPClient
	if hc == nil {
		timeout := opts.Timeout
		if timeout <= 0 {
			timeout = 15 * time.Second
		}
		var transport http.RoundTripper = http.DefaultTransport
		if defaultTransport, ok := http.DefaultTransport.(*http.Transport); ok {
			cloned := defaultTransport.Clone()
			cloned.MaxIdleConns = 100
			cloned.MaxIdleConnsPerHost = 20
			cloned.MaxConnsPerHost = 50
			cloned.IdleConnTimeout = 90 * time.Second
			cloned.TLSHandshakeTimeout = 5 * time.Second
			cloned.ExpectContinueTimeout = 1 * time.Second
			transport = cloned
		}
		hc = &http.Client{Timeout: timeout, Transport: transport}
	}

	retry := opts.Retry
	if retry.MaxAttempts <= 0 {
		retry.MaxAttempts = 3
	}
	if retry.BaseDelay <= 0 {
		retry.BaseDelay = 250 * time.Millisecond
	}
	if retry.MaxDelay <= 0 {
		retry.MaxDelay = 3 * time.Second
	}
	if retry.MaxDelay < retry.BaseDelay {
		retry.MaxDelay = retry.BaseDelay
	}
	if retry.DisableJitter {
		retry.JitterFraction = 0
	} else if retry.JitterFraction == 0 {
		retry.JitterFraction = 0.2
	}
	if retry.JitterFraction < 0 {
		retry.JitterFraction = 0
	}
	if retry.JitterFraction > 1 {
		retry.JitterFraction = 1
	}
	maxBytes := opts.MaxResponseBytes
	if maxBytes <= 0 {
		maxBytes = 32 << 20
	}
	ua := opts.UserAgent
	if ua == "" {
		ua = "hithink-finance-go/1.0"
	}

	c := &Client{
		baseURL: base, apiKey: key, httpClient: hc, retry: retry,
		maxResponseBytes: maxBytes, downloadTimeout: opts.DownloadTimeout, userAgent: ua, onRetry: opts.OnRetry,
	}
	if opts.MaxConcurrent > 0 {
		c.semaphore = make(chan struct{}, opts.MaxConcurrent)
	}
	c.Meta = &MetaService{client: c}
	c.AShare = &AShareService{client: c}
	c.Index = &IndexService{client: c}
	c.HKShare = &HKShareService{client: c}
	c.Fund = &FundService{client: c}
	c.Futures = &FuturesService{client: c}
	c.Options = &OptionsService{client: c}
	c.News = &NewsService{client: c}
	c.Dumps = &DumpsService{client: c}
	return c, nil
}

// NewClientWithAPIKey is a convenience constructor using default settings.
func NewClientWithAPIKey(key string) (*Client, error) { return NewClient(Options{APIKey: key}) }

// NewFromEnv constructs a client using HITHINK_FINANCE_API_KEY.
func NewFromEnv() (*Client, error) { return NewClient(Options{APIKey: os.Getenv(APIKeyEnv)}) }

// Get executes a documented or custom public GET endpoint. Custom paths must stay under /api/.
// The returned APIResponse preserves data as json.RawMessage; non-zero business codes are errors.
func (c *Client) Get(ctx context.Context, endpoint Endpoint, params Params) (*APIResponse, error) {
	path := string(endpoint)
	if !strings.HasPrefix(path, "/api/") || strings.Contains(path, "..") || strings.Contains(path, "\\") {
		return nil, ErrInvalidPath
	}
	if ctx == nil {
		return nil, errors.New("hithink finance: context must not be nil")
	}
	if c.semaphore != nil {
		select {
		case c.semaphore <- struct{}{}:
			defer func() { <-c.semaphore }()
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	return c.getWithRetry(ctx, path, params)
}

// BaseURL returns the configured API base URL.
func (c *Client) BaseURL() string { return c.baseURL }
