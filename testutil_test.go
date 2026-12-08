package bharatstock_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"testing"

	"github.com/avr-main/bharatstock-go"
)

const testAPIKey = "sk_test_key"

// newTestClient starts an httptest.Server backed by handler and returns a Client
// configured with retries disabled so tests execute deterministically without backoff waits.
func newTestClient(t *testing.T, handler http.HandlerFunc, opts ...bharatstock.Option) *bharatstock.Client {
	t.Helper()

	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)

	allOpts := make([]bharatstock.Option, 0, len(opts)+2)
	allOpts = append(allOpts, bharatstock.WithBaseURL(srv.URL), bharatstock.WithRetries(0))
	allOpts = append(allOpts, opts...)

	c, err := bharatstock.NewClient(testAPIKey, allOpts...)
	if err != nil {
		t.Fatalf("bharatstock.NewClient() unexpected error: %v", err)
	}
	return c
}

// newUnreachableClient returns a Client whose test server fails the test if any HTTP request is sent.
// Use it to verify that local parameter validation fails before touching the network.
func newUnreachableClient(t *testing.T) *bharatstock.Client {
	t.Helper()

	return newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("unexpected HTTP request sent during validation failure: %s %s", r.Method, r.URL.RequestURI())
		w.WriteHeader(http.StatusInternalServerError)
	})
}

// assertRequest verifies HTTP method, escaped path, exact query parameters, Accept header and X-API-Key presence.
func assertRequest(t *testing.T, r *http.Request, wantEscapedPath string, wantQuery url.Values, wantAuth bool) {
	t.Helper()

	if r.Method != http.MethodGet {
		t.Errorf("request method = %q, want %q", r.Method, http.MethodGet)
	}
	if got := r.URL.EscapedPath(); got != wantEscapedPath {
		t.Errorf("request path = %q, want %q", got, wantEscapedPath)
	}
	if got := r.Header.Get("Accept"); got != "application/json" {
		t.Errorf("Accept header = %q, want %q", got, "application/json")
	}

	gotKey, hasKey := r.Header["X-Api-Key"]
	if wantAuth {
		if !hasKey || len(gotKey) != 1 || gotKey[0] != testAPIKey {
			t.Errorf("X-API-Key header = %v (present=%t), want [%q]", gotKey, hasKey, testAPIKey)
		}
	} else if hasKey {
		t.Errorf("X-API-Key header = %v, want omitted on public endpoint", gotKey)
	}

	gotQuery := r.URL.Query()
	if wantQuery == nil {
		wantQuery = url.Values{}
	}
	if len(gotQuery) != len(wantQuery) {
		t.Errorf("query params = %v, want %v", gotQuery, wantQuery)
		return
	}
	for k, wantVals := range wantQuery {
		gotVals, ok := gotQuery[k]
		if !ok || !slices.Equal(gotVals, wantVals) {
			t.Errorf("query param %q = %v (present=%t), want %v", k, gotVals, ok, wantVals)
		}
	}
}

func writeJSON(t *testing.T, w http.ResponseWriter, status int, body string) {
	t.Helper()

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if _, err := w.Write([]byte(body)); err != nil {
		t.Errorf("write test response: %v", err)
	}
}

func assertEqual[T comparable](t *testing.T, label string, got, want T) {
	t.Helper()
	if got != want {
		t.Errorf("%s = %v, want %v", label, got, want)
	}
}

func assertPtrEqual[T comparable](t *testing.T, label string, got *T, want T) {
	t.Helper()
	if got == nil {
		t.Errorf("%s = nil, want %v", label, want)
		return
	}
	if *got != want {
		t.Errorf("*%s = %v, want %v", label, *got, want)
	}
}

func assertNilPtr[T any](t *testing.T, label string, got *T) {
	t.Helper()
	if got != nil {
		t.Errorf("%s = %v, want nil", label, *got)
	}
}
