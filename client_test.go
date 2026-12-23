package hithinkfinance

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sync/atomic"
	"testing"
	"time"
)

func TestSnapshotSuccessAndAuth(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-api-key") != "test-key" {
			t.Errorf("missing API key header")
		}
		if r.URL.Path != "/api/a-share/prices/snapshot" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		if r.URL.Query().Get("thscodes") != "600519.SH" {
			t.Errorf("unexpected query: %s", r.URL.RawQuery)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"message":"success","request_id":"abc","data":{"item":[{"thscode":"600519.SH"}]}}`))
	}))
	defer server.Close()
	c, err := NewClient(Options{APIKey: "test-key", BaseURL: server.URL})
	if err != nil {
		t.Fatal(err)
	}
	resp, err := c.AShare.PricesSnapshot(context.Background(), url.Values{"thscodes": {"600519.SH"}})
	if err != nil {
		t.Fatal(err)
	}
	var data struct {
		Item []map[string]any `json:"item"`
	}
	if err := resp.Decode(&data); err != nil {
		t.Fatal(err)
	}
	if len(data.Item) != 1 {
		t.Fatalf("got %d rows", len(data.Item))
	}
}

func TestBusinessError(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		w.WriteHeader(http.StatusTooManyRequests)
		_, _ = w.Write([]byte(`{"code":4001,"message":"daily_limited","request_id":"r1","data":null}`))
	}))
	defer server.Close()
	c, _ := NewClient(Options{APIKey: "k", BaseURL: server.URL, Retry: RetryPolicy{MaxAttempts: 4, BaseDelay: time.Millisecond, MaxDelay: time.Millisecond}})
	_, err := c.AShare.PricesSnapshot(context.Background(), nil)
	apiErr, ok := err.(*APIError)
	if !ok {
		t.Fatalf("expected APIError, got %T %v", err, err)
	}
	if !apiErr.IsDailyLimited() {
		t.Fatalf("expected daily limited, got %#v", apiErr)
	}
	if calls.Load() != 1 {
		t.Fatalf("daily limit must not retry; got %d requests", calls.Load())
	}
}

func TestRateLimitRetries(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if calls.Add(1) == 1 {
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = w.Write([]byte(`{"code":4001,"message":"rate_limited","data":null}`))
			return
		}
		_, _ = w.Write([]byte(`{"code":0,"message":"success","data":[]}`))
	}))
	defer server.Close()
	c, _ := NewClient(Options{APIKey: "k", BaseURL: server.URL, Retry: RetryPolicy{MaxAttempts: 2, BaseDelay: time.Millisecond, MaxDelay: time.Millisecond}})
	if _, err := c.AShare.PricesSnapshot(context.Background(), nil); err != nil {
		t.Fatal(err)
	}
	if calls.Load() != 2 {
		t.Fatalf("expected 2 calls, got %d", calls.Load())
	}
}

func TestCatalogHasUniquePathsAndGET(t *testing.T) {
	seen := map[string]bool{}
	for _, ep := range Endpoints() {
		if ep.Method != "GET" || ep.Access != "public" {
			t.Fatalf("unexpected endpoint metadata: %+v", ep)
		}
		if seen[ep.Path] {
			t.Fatalf("duplicate path %s", ep.Path)
		}
		seen[ep.Path] = true
	}
	if len(seen) < 100 {
		t.Fatalf("expected broad public API catalog, got %d", len(seen))
	}
}

func TestResponseDecode(t *testing.T) {
	r := &APIResponse{Data: json.RawMessage(`{"x":1}`)}
	var got map[string]int
	if err := r.Decode(&got); err != nil || got["x"] != 1 {
		t.Fatalf("decode failed: %#v %v", got, err)
	}
}

func TestMissingCodeIsRejected(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"message":"looks-successful","data":[]}`))
	}))
	defer server.Close()
	c, _ := NewClient(Options{APIKey: "k", BaseURL: server.URL})
	if _, err := c.AShare.PricesSnapshot(context.Background(), nil); err == nil {
		t.Fatal("expected missing code field to be rejected")
	}
}

func TestDownloadDoesNotForwardAPIKey(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("X-api-key"); got != "" {
			t.Errorf("API key must not be sent to object storage; got %q", got)
		}
		_, _ = w.Write([]byte("parquet-test"))
	}))
	defer server.Close()
	c, err := NewClient(Options{APIKey: "secret-api-key", HTTPClient: server.Client()})
	if err != nil {
		t.Fatal(err)
	}
	var dst bytes.Buffer
	if _, err := c.DownloadParquet(context.Background(), server.URL+"/file?signature=short-lived", &dst); err != nil {
		t.Fatal(err)
	}
	if dst.String() != "parquet-test" {
		t.Fatalf("unexpected download body: %q", dst.String())
	}
}
