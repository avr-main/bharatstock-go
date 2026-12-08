package bharatstock

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

type failingReadCloser struct {
	err error
}

func (f failingReadCloser) Read([]byte) (int, error) { return 0, f.err }
func (f failingReadCloser) Close() error             { return nil }

func newFastTestClient(t *testing.T, baseURL string, modify func(*ClientConfig)) *Client {
	t.Helper()
	cfg := DefaultConfig()
	cfg.BaseURL = baseURL
	cfg.Retries = 2
	cfg.BackoffInitial = time.Microsecond
	cfg.BackoffMax = 2 * time.Millisecond
	if modify != nil {
		modify(&cfg)
	}
	c, err := NewClientWithConfig("sk_test_key", &cfg)
	if err != nil {
		t.Fatalf("NewClientWithConfig() unexpected error: %v", err)
	}
	return c
}

func TestClient_BuildURL(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		baseURL string
		path    string
		query   url.Values
		want    string
	}{
		{
			name:    "leading_slash_and_query",
			baseURL: "https://api.example.com/",
			path:    "/v1/stocks",
			query:   url.Values{"exchange": {"NSE"}, "page": {"2"}},
			want:    "https://api.example.com/v1/stocks?exchange=NSE&page=2",
		},
		{
			name:    "missing_leading_slash",
			baseURL: "https://api.example.com/prefix///",
			path:    "v1/status",
			want:    "https://api.example.com/prefix/v1/status",
		},
		{
			name:    "empty_path_and_empty_query",
			baseURL: "https://api.example.com",
			path:    "",
			query:   url.Values{},
			want:    "https://api.example.com",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			c := &Client{baseURL: tc.baseURL}
			if got := c.buildURL(tc.path, tc.query); got != tc.want {
				t.Errorf("buildURL(%q, %v) = %q, want %q", tc.path, tc.query, got, tc.want)
			}
		})
	}
}

func TestClient_MakeRequest_NilContext(t *testing.T) {
	t.Parallel()

	c := newFastTestClient(t, "http://127.0.0.1:1", nil)
	//lint:ignore SA1012 intentionally testing nil context contract
	err := c.makeRequest(nil, "/v1/status", nil, false, nil)
	if !errors.Is(err, ErrInvalidArgument) {
		t.Errorf("makeRequest(nil, ...) err = %v, want ErrInvalidArgument", err)
	}
}

func TestClient_MakeRequest_HeadersAndDecoding(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		isAuth     bool
		apiKey     string
		wantAPIKey string
	}{
		{name: "authenticated", isAuth: true, apiKey: "sk_secret_123", wantAPIKey: "sk_secret_123"},
		{name: "public_omits_api_key", isAuth: false, apiKey: "sk_secret_123", wantAPIKey: ""},
		{name: "auth_with_empty_key_omits_header", isAuth: true, apiKey: "", wantAPIKey: ""},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			var (
				gotMethod    string
				gotPath      string
				gotQuery     string
				gotAccept    string
				gotUserAgent string
				gotAPIKey    string
				hasAPIKey    bool
			)

			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				gotMethod = r.Method
				gotPath = r.URL.Path
				gotQuery = r.URL.RawQuery
				gotAccept = r.Header.Get("Accept")
				gotUserAgent = r.Header.Get("User-Agent")
				_, hasAPIKey = r.Header["X-Api-Key"]
				gotAPIKey = r.Header.Get("X-API-Key")
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`{"symbol":"RELIANCE"}`))
			}))
			t.Cleanup(srv.Close)

			cfg := DefaultConfig()
			cfg.BaseURL = srv.URL
			cfg.UserAgent = "custom-ua/2.0"
			cfg.Retries = 0
			c, err := NewClientWithConfig(tc.apiKey, &cfg)
			if err != nil {
				t.Fatalf("NewClientWithConfig() unexpected error: %v", err)
			}

			var out struct {
				Symbol string `json:"symbol"`
			}
			err = c.makeRequest(t.Context(), "/v1/stocks/RELIANCE", url.Values{"exchange": {"NSE"}}, tc.isAuth, &out)
			if err != nil {
				t.Fatalf("makeRequest() unexpected error: %v", err)
			}

			if gotMethod != http.MethodGet {
				t.Errorf("request method = %q, want GET", gotMethod)
			}
			if gotPath != "/v1/stocks/RELIANCE" {
				t.Errorf("request path = %q, want /v1/stocks/RELIANCE", gotPath)
			}
			if gotQuery != "exchange=NSE" {
				t.Errorf("request query = %q, want exchange=NSE", gotQuery)
			}
			if gotAccept != "application/json" {
				t.Errorf("Accept header = %q, want application/json", gotAccept)
			}
			if gotUserAgent != "custom-ua/2.0" {
				t.Errorf("User-Agent header = %q, want custom-ua/2.0", gotUserAgent)
			}
			if tc.wantAPIKey == "" {
				if hasAPIKey {
					t.Errorf("X-API-Key header present (%q), want omitted", gotAPIKey)
				}
			} else if gotAPIKey != tc.wantAPIKey {
				t.Errorf("X-API-Key header = %q, want %q", gotAPIKey, tc.wantAPIKey)
			}
			if out.Symbol != "RELIANCE" {
				t.Errorf("decoded Symbol = %q, want RELIANCE", out.Symbol)
			}
		})
	}
}

func TestClient_MakeRequest_NilOutputAndMalformedJSON(t *testing.T) {
	t.Parallel()

	t.Run("nil_output_skips_json_decode", func(t *testing.T) {
		t.Parallel()
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("not-json"))
		}))
		t.Cleanup(srv.Close)

		c := newFastTestClient(t, srv.URL, nil)
		if err := c.makeRequest(t.Context(), "/v1/ping", nil, false, nil); err != nil {
			t.Errorf("makeRequest(output=nil) unexpected error: %v", err)
		}
	})

	t.Run("malformed_json_does_not_retry", func(t *testing.T) {
		t.Parallel()
		var attempts atomic.Int32
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			attempts.Add(1)
			_, _ = w.Write([]byte(`{"broken":`))
		}))
		t.Cleanup(srv.Close)

		c := newFastTestClient(t, srv.URL, func(cfg *ClientConfig) { cfg.Retries = 3 })
		var out map[string]any
		err := c.makeRequest(t.Context(), "/v1/status", nil, false, &out)
		if err == nil {
			t.Fatal("makeRequest(malformed JSON) err = nil, want decode error")
		}
		if got := attempts.Load(); got != 1 {
			t.Errorf("attempts on malformed JSON = %d, want 1", got)
		}
	})
}

func TestClient_MakeRequest_ResponseSizeLimit(t *testing.T) {
	t.Parallel()

	t.Run("exact_limit_succeeds", func(t *testing.T) {
		t.Parallel()
		payload := `{"v":"1234"}`
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			_, _ = w.Write([]byte(payload))
		}))
		t.Cleanup(srv.Close)

		c := newFastTestClient(t, srv.URL, nil)
		c.maxResponseBytes = int64(len(payload))

		var out struct {
			V string `json:"v"`
		}
		if err := c.makeRequest(t.Context(), "/v1/status", nil, false, &out); err != nil {
			t.Fatalf("makeRequest(exact limit) unexpected error: %v", err)
		}
		if out.V != "1234" {
			t.Errorf("decoded V = %q, want 1234", out.V)
		}
	})

	t.Run("exceeds_limit_returns_err_response_too_large_without_retry", func(t *testing.T) {
		t.Parallel()
		var attempts atomic.Int32
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			attempts.Add(1)
			_, _ = w.Write([]byte(`{"v":"1234567890"}`))
		}))
		t.Cleanup(srv.Close)

		c := newFastTestClient(t, srv.URL, func(cfg *ClientConfig) { cfg.Retries = 3 })
		c.maxResponseBytes = 8

		var out map[string]any
		err := c.makeRequest(t.Context(), "/v1/status", nil, false, &out)
		if !errors.Is(err, ErrResponseTooLarge) {
			t.Fatalf("makeRequest(oversized 200) err = %v, want ErrResponseTooLarge", err)
		}
		if got := attempts.Load(); got != 1 {
			t.Errorf("attempts on ErrResponseTooLarge = %d, want 1", got)
		}
	})

	t.Run("oversized_error_body_preserves_api_error", func(t *testing.T) {
		t.Parallel()
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(strings.Repeat("e", 64)))
		}))
		t.Cleanup(srv.Close)

		c := newFastTestClient(t, srv.URL, func(cfg *ClientConfig) { cfg.Retries = 0 })
		c.maxResponseBytes = 16

		err := c.makeRequest(t.Context(), "/v1/status", nil, false, nil)
		if !errors.Is(err, ErrBadRequest) {
			t.Fatalf("makeRequest(oversized 400) err = %v, want ErrBadRequest", err)
		}
		if errors.Is(err, ErrResponseTooLarge) {
			t.Errorf("makeRequest(oversized 400) matched ErrResponseTooLarge, want *APIError only")
		}
		ae, ok := errors.AsType[*APIError](err)
		if !ok {
			t.Fatalf("errors.AsType[*APIError] = false, want true")
		}
		if len(ae.Body) != 16 {
			t.Errorf("len(APIError.Body) = %d, want 16", len(ae.Body))
		}
	})

	t.Run("unlimited_when_zero", func(t *testing.T) {
		t.Parallel()
		c := &Client{maxResponseBytes: 0}
		body, exceeded, err := c.readResponse(strings.NewReader("abcdef"))
		if err != nil {
			t.Fatalf("readResponse() unexpected error: %v", err)
		}
		if exceeded {
			t.Errorf("readResponse() exceeded = true, want false")
		}
		if string(body) != "abcdef" {
			t.Errorf("readResponse() body = %q, want abcdef", body)
		}
	})
}

func TestClient_MakeRequest_Retries(t *testing.T) {
	t.Parallel()

	t.Run("retries_5xx_and_succeeds", func(t *testing.T) {
		t.Parallel()
		var attempts atomic.Int32
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			if attempts.Add(1) < 3 {
				w.WriteHeader(http.StatusServiceUnavailable)
				_, _ = w.Write([]byte(`{"detail":"temporary outage"}`))
				return
			}
			_, _ = w.Write([]byte(`{"ok":true}`))
		}))
		t.Cleanup(srv.Close)

		c := newFastTestClient(t, srv.URL, func(cfg *ClientConfig) { cfg.Retries = 2 })
		var out struct {
			OK bool `json:"ok"`
		}
		if err := c.makeRequest(t.Context(), "/v1/status", nil, false, &out); err != nil {
			t.Fatalf("makeRequest() unexpected error: %v", err)
		}
		if !out.OK {
			t.Errorf("decoded OK = false, want true")
		}
		if got := attempts.Load(); got != 3 {
			t.Errorf("attempts = %d, want 3", got)
		}
	})

	t.Run("5xx_retry_after_clamped_by_backoff_max", func(t *testing.T) {
		t.Parallel()
		var attempts atomic.Int32
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			if attempts.Add(1) == 1 {
				w.Header().Set("Retry-After", "10")
				w.WriteHeader(http.StatusServiceUnavailable)
				return
			}
			_, _ = w.Write([]byte(`{"ok":true}`))
		}))
		t.Cleanup(srv.Close)

		c := newFastTestClient(t, srv.URL, func(cfg *ClientConfig) {
			cfg.Retries = 1
			cfg.BackoffMax = 2 * time.Millisecond
		})
		var out struct {
			OK bool `json:"ok"`
		}
		if err := c.makeRequest(t.Context(), "/v1/status", nil, false, &out); err != nil {
			t.Fatalf("makeRequest() unexpected error: %v", err)
		}
		if got := attempts.Load(); got != 2 {
			t.Errorf("attempts = %d, want 2", got)
		}
	})

	t.Run("5xx_exhausts_retries", func(t *testing.T) {
		t.Parallel()
		var attempts atomic.Int32
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			attempts.Add(1)
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte(`{"detail":"still down"}`))
		}))
		t.Cleanup(srv.Close)

		c := newFastTestClient(t, srv.URL, func(cfg *ClientConfig) { cfg.Retries = 2 })
		err := c.makeRequest(t.Context(), "/v1/status", nil, false, nil)
		if !errors.Is(err, ErrServer) {
			t.Fatalf("makeRequest() err = %v, want ErrServer", err)
		}
		if got := attempts.Load(); got != 3 {
			t.Errorf("attempts = %d, want 3 (1 initial + 2 retries)", got)
		}
	})

	t.Run("zero_retries_sends_once", func(t *testing.T) {
		t.Parallel()
		var attempts atomic.Int32
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			attempts.Add(1)
			w.WriteHeader(http.StatusInternalServerError)
		}))
		t.Cleanup(srv.Close)

		c := newFastTestClient(t, srv.URL, func(cfg *ClientConfig) { cfg.Retries = 0 })
		err := c.makeRequest(t.Context(), "/v1/status", nil, false, nil)
		if !errors.Is(err, ErrServer) {
			t.Fatalf("makeRequest() err = %v, want ErrServer", err)
		}
		if got := attempts.Load(); got != 1 {
			t.Errorf("attempts = %d, want 1", got)
		}
	})

	t.Run("non_retryable_4xx_sends_once", func(t *testing.T) {
		t.Parallel()
		for _, tc := range []struct {
			name   string
			status int
			want   error
		}{
			{name: "400", status: http.StatusBadRequest, want: ErrBadRequest},
			{name: "401", status: http.StatusUnauthorized, want: ErrUnauthorized},
			{name: "403", status: http.StatusForbidden, want: ErrForbidden},
			{name: "404", status: http.StatusNotFound, want: ErrNotFound},
			{name: "422", status: http.StatusUnprocessableEntity, want: ErrUnprocessableContent},
		} {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()
				var attempts atomic.Int32
				srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
					attempts.Add(1)
					w.WriteHeader(tc.status)
				}))
				t.Cleanup(srv.Close)

				c := newFastTestClient(t, srv.URL, func(cfg *ClientConfig) { cfg.Retries = 3 })
				err := c.makeRequest(t.Context(), "/v1/stocks", nil, true, nil)
				if !errors.Is(err, tc.want) {
					t.Fatalf("status %d err = %v, want %v", tc.status, err, tc.want)
				}
				if got := attempts.Load(); got != 1 {
					t.Errorf("status %d attempts = %d, want 1", tc.status, got)
				}
			})
		}
	})

	t.Run("429_without_usable_retry_after_does_not_retry", func(t *testing.T) {
		t.Parallel()
		for _, tc := range []struct {
			name        string
			retryAfter  string
			backoffMax  time.Duration
			wantHeaderD time.Duration
		}{
			{name: "no_header", retryAfter: "", backoffMax: 5 * time.Second},
			{name: "exceeds_backoff_max", retryAfter: "60", backoffMax: 5 * time.Second, wantHeaderD: 60 * time.Second},
		} {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()
				var attempts atomic.Int32
				srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
					attempts.Add(1)
					if tc.retryAfter != "" {
						w.Header().Set("Retry-After", tc.retryAfter)
					}
					w.WriteHeader(http.StatusTooManyRequests)
				}))
				t.Cleanup(srv.Close)

				c := newFastTestClient(t, srv.URL, func(cfg *ClientConfig) {
					cfg.Retries = 3
					cfg.BackoffMax = tc.backoffMax
				})
				err := c.makeRequest(t.Context(), "/v1/stocks", nil, true, nil)
				if !errors.Is(err, ErrTooManyRequests) {
					t.Fatalf("429 err = %v, want ErrTooManyRequests", err)
				}
				if got := attempts.Load(); got != 1 {
					t.Errorf("429 attempts = %d, want 1", got)
				}
				if ae, ok := errors.AsType[*APIError](err); !ok || ae.RetryAfter != tc.wantHeaderD {
					t.Errorf("APIError.RetryAfter = %v, want %s", ae, tc.wantHeaderD)
				}
			})
		}
	})

	t.Run("429_within_backoff_max_waits_and_honors_context_cancel", func(t *testing.T) {
		t.Parallel()
		var attempts atomic.Int32
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			attempts.Add(1)
			w.Header().Set("Retry-After", "1")
			w.WriteHeader(http.StatusTooManyRequests)
		}))
		t.Cleanup(srv.Close)

		c := newFastTestClient(t, srv.URL, func(cfg *ClientConfig) {
			cfg.Retries = 2
			cfg.BackoffMax = 2 * time.Second
		})
		ctx, cancel := context.WithTimeout(t.Context(), 20*time.Millisecond)
		defer cancel()

		err := c.makeRequest(ctx, "/v1/stocks", nil, true, nil)
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("makeRequest(429 with short ctx) err = %v, want context.DeadlineExceeded", err)
		}
		if got := attempts.Load(); got != 1 {
			t.Errorf("attempts = %d, want 1", got)
		}
	})

	t.Run("retries_transient_transport_and_body_read_errors", func(t *testing.T) {
		t.Parallel()
		var attempts atomic.Int32
		tr := roundTripFunc(func(_ *http.Request) (*http.Response, error) {
			switch attempts.Add(1) {
			case 1:
				// Per-request timeout error while caller ctx is still live.
				return nil, context.DeadlineExceeded
			case 2:
				return &http.Response{
					StatusCode: http.StatusOK,
					Header:     make(http.Header),
					Body:       failingReadCloser{err: io.ErrUnexpectedEOF},
				}, nil
			default:
				return &http.Response{
					StatusCode: http.StatusOK,
					Header:     make(http.Header),
					Body:       io.NopCloser(strings.NewReader(`{"ok":true}`)),
				}, nil
			}
		})

		c := newFastTestClient(t, "https://api.example.com", func(cfg *ClientConfig) {
			cfg.HTTPClient = &http.Client{Transport: tr}
			cfg.Retries = 2
		})
		var out struct {
			OK bool `json:"ok"`
		}
		if err := c.makeRequest(t.Context(), "/v1/status", nil, false, &out); err != nil {
			t.Fatalf("makeRequest() unexpected error: %v", err)
		}
		if !out.OK {
			t.Errorf("decoded OK = false, want true")
		}
		if got := attempts.Load(); got != 3 {
			t.Errorf("attempts = %d, want 3", got)
		}
	})

	t.Run("does_not_retry_tls_error", func(t *testing.T) {
		t.Parallel()
		var attempts atomic.Int32
		tr := roundTripFunc(func(_ *http.Request) (*http.Response, error) {
			attempts.Add(1)
			return nil, x509.UnknownAuthorityError{}
		})

		c := newFastTestClient(t, "https://api.example.com", func(cfg *ClientConfig) {
			cfg.HTTPClient = &http.Client{Transport: tr}
			cfg.Retries = 3
		})
		err := c.makeRequest(t.Context(), "/v1/status", nil, false, nil)
		if err == nil {
			t.Fatal("makeRequest(TLS error) err = nil, want non-nil")
		}
		if got := attempts.Load(); got != 1 {
			t.Errorf("attempts on TLS error = %d, want 1", got)
		}
	})
}

func TestClient_RetryPolicyUnit(t *testing.T) {
	t.Parallel()

	c := &Client{
		backoffInitial: 100 * time.Millisecond,
		backoffMax:     time.Second,
	}

	t.Run("429_within_backoff_max", func(t *testing.T) {
		t.Parallel()
		delay, ok := c.retry(&APIError{StatusCode: http.StatusTooManyRequests, RetryAfter: 250 * time.Millisecond}, false, 0)
		if !ok || delay != 250*time.Millisecond {
			t.Errorf("retry(429, 250ms) = (%s, %t), want (250ms, true)", delay, ok)
		}
	})

	t.Run("429_exact_backoff_max", func(t *testing.T) {
		t.Parallel()
		delay, ok := c.retry(&APIError{StatusCode: http.StatusTooManyRequests, RetryAfter: time.Second}, false, 0)
		if !ok || delay != time.Second {
			t.Errorf("retry(429, 1s) = (%s, %t), want (1s, true)", delay, ok)
		}
	})

	t.Run("429_over_backoff_max", func(t *testing.T) {
		t.Parallel()
		delay, ok := c.retry(&APIError{StatusCode: http.StatusTooManyRequests, RetryAfter: 2 * time.Second}, false, 0)
		if ok || delay != 0 {
			t.Errorf("retry(429, 2s) = (%s, %t), want (0s, false)", delay, ok)
		}
	})

	t.Run("5xx_retry_after_capped", func(t *testing.T) {
		t.Parallel()
		delay, ok := c.retry(&APIError{StatusCode: http.StatusServiceUnavailable, RetryAfter: 5 * time.Second}, false, 0)
		if !ok || delay != time.Second {
			t.Errorf("retry(503, 5s) = (%s, %t), want (1s, true)", delay, ok)
		}
	})

	t.Run("5xx_retry_after_uncapped_when_backoff_max_zero", func(t *testing.T) {
		t.Parallel()
		uncapped := &Client{backoffInitial: 100 * time.Millisecond, backoffMax: 0}
		delay, ok := uncapped.retry(&APIError{StatusCode: http.StatusServiceUnavailable, RetryAfter: 5 * time.Second}, false, 0)
		if !ok || delay != 5*time.Second {
			t.Errorf("retry(503, 5s, max=0) = (%s, %t), want (5s, true)", delay, ok)
		}
	})

	t.Run("transport_non_retryable", func(t *testing.T) {
		t.Parallel()
		delay, ok := c.retry(errors.New("permanent"), false, 0)
		if ok || delay != 0 {
			t.Errorf("retry(non-retryable) = (%s, %t), want (0s, false)", delay, ok)
		}
	})
}

func TestClient_BackoffDelay(t *testing.T) {
	t.Parallel()

	t.Run("non_positive_initial_returns_zero", func(t *testing.T) {
		t.Parallel()
		c := &Client{backoffInitial: 0, backoffMax: time.Second}
		if got := c.backoffDelay(3); got != 0 {
			t.Errorf("backoffDelay(3) with initial=0 = %s, want 0", got)
		}
	})

	t.Run("bounded_within_jitter_window", func(t *testing.T) {
		t.Parallel()
		c := &Client{backoffInitial: 100 * time.Millisecond, backoffMax: 500 * time.Millisecond}
		for _, tc := range []struct {
			attempt int
			maxCap  time.Duration
		}{
			{attempt: 0, maxCap: 100 * time.Millisecond},
			{attempt: 1, maxCap: 200 * time.Millisecond},
			{attempt: 2, maxCap: 400 * time.Millisecond},
			{attempt: 3, maxCap: 500 * time.Millisecond},
			{attempt: 50, maxCap: 500 * time.Millisecond},
		} {
			got := c.backoffDelay(tc.attempt)
			if got < 0 || got >= tc.maxCap {
				t.Errorf("backoffDelay(%d) = %s, want in [0, %s)", tc.attempt, got, tc.maxCap)
			}
		}
	})

	t.Run("large_attempt_does_not_overflow_when_max_zero", func(t *testing.T) {
		t.Parallel()
		c := &Client{backoffInitial: time.Second, backoffMax: 0}
		got := c.backoffDelay(100)
		if got < 0 || got >= time.Duration(math.MaxInt64) {
			t.Errorf("backoffDelay(100) = %s, want non-negative without overflow", got)
		}
	})
}

func TestIsRetryableError(t *testing.T) {
	t.Parallel()

	liveCtx := t.Context()
	canceledCtx, cancel := context.WithCancel(t.Context())
	cancel()

	tests := []struct {
		name string
		ctx  context.Context
		err  error
		want bool
	}{
		{name: "live_ctx_generic_io_error", ctx: liveCtx, err: io.ErrUnexpectedEOF, want: true},
		{name: "live_ctx_client_timeout", ctx: liveCtx, err: fmt.Errorf("timeout: %w", context.DeadlineExceeded), want: true},
		{name: "live_ctx_context_canceled_err", ctx: liveCtx, err: fmt.Errorf("aborted: %w", context.Canceled), want: false},
		{name: "canceled_ctx", ctx: canceledCtx, err: io.ErrUnexpectedEOF, want: false},
		{name: "unknown_authority", ctx: liveCtx, err: fmt.Errorf("tls: %w", x509.UnknownAuthorityError{}), want: false},
		{name: "certificate_invalid", ctx: liveCtx, err: fmt.Errorf("tls: %w", x509.CertificateInvalidError{}), want: false},
		{name: "hostname_error", ctx: liveCtx, err: fmt.Errorf("tls: %w", x509.HostnameError{}), want: false},
		{name: "record_header_error", ctx: liveCtx, err: fmt.Errorf("tls: %w", tls.RecordHeaderError{}), want: false},
		{name: "system_roots_error", ctx: liveCtx, err: fmt.Errorf("tls: %w", x509.SystemRootsError{}), want: false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := isRetryableError(tc.ctx, tc.err); got != tc.want {
				t.Errorf("isRetryableError(%s) = %t, want %t", tc.name, got, tc.want)
			}
		})
	}
}

func TestSleepContext(t *testing.T) {
	t.Parallel()

	t.Run("zero_delay_live_ctx", func(t *testing.T) {
		t.Parallel()
		if err := sleepContext(t.Context(), 0); err != nil {
			t.Errorf("sleepContext(live, 0) = %v, want nil", err)
		}
	})

	t.Run("zero_delay_canceled_ctx", func(t *testing.T) {
		t.Parallel()
		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		if err := sleepContext(ctx, 0); !errors.Is(err, context.Canceled) {
			t.Errorf("sleepContext(canceled, 0) = %v, want context.Canceled", err)
		}
	})

	t.Run("short_delay_completes", func(t *testing.T) {
		t.Parallel()
		if err := sleepContext(t.Context(), time.Millisecond); err != nil {
			t.Errorf("sleepContext(live, 1ms) = %v, want nil", err)
		}
	})

	t.Run("cancels_before_long_delay", func(t *testing.T) {
		t.Parallel()
		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		if err := sleepContext(ctx, time.Hour); !errors.Is(err, context.Canceled) {
			t.Errorf("sleepContext(canceled, 1h) = %v, want context.Canceled", err)
		}
	})
}

func TestClient_ConcurrentRequests(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = fmt.Fprintf(w, `{"id":%q}`, r.URL.Query().Get("id"))
	}))
	t.Cleanup(srv.Close)

	c := newFastTestClient(t, srv.URL, func(cfg *ClientConfig) { cfg.Retries = 0 })

	const workers = 16
	var wg sync.WaitGroup
	wg.Add(workers)
	for i := range workers {
		go func(id int) {
			defer wg.Done()
			wantID := fmt.Sprintf("w-%d", id)
			var out struct {
				ID string `json:"id"`
			}
			if err := c.makeRequest(t.Context(), "/v1/test", url.Values{"id": {wantID}}, true, &out); err != nil {
				t.Errorf("worker %d makeRequest() error: %v", id, err)
				return
			}
			if out.ID != wantID {
				t.Errorf("worker %d decoded ID = %q, want %q", id, out.ID, wantID)
			}
		}(i)
	}
	wg.Wait()
}
