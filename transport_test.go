package delphi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sync/atomic"
	"testing"
	"time"
)

func newTestClient(t *testing.T, h http.HandlerFunc) *Client {
	t.Helper()
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	return NewClient("test-key",
		WithBaseURL(srv.URL),
		WithRateLimit(1000, 1000),
		WithRetry(3, time.Millisecond),
	)
}

func TestDo_AuthHeader(t *testing.T) {
	var got string
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		got = r.Header.Get("X-API-Key")
		w.Write([]byte(`{}`))
	})
	var out map[string]any
	if err := c.do(context.Background(), &request{method: "GET", path: "/x"}, &out); err != nil {
		t.Fatal(err)
	}
	if got != "test-key" {
		t.Fatalf("got %q", got)
	}
}

func TestDo_PathAndQuery(t *testing.T) {
	var gotPath, gotQuery string
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotQuery = r.URL.RawQuery
		w.Write([]byte(`{}`))
	})
	q := url.Values{}
	q.Set("limit", "20")
	var out map[string]any
	err := c.do(context.Background(), &request{
		method: "GET",
		path:   "/api/v1/klsi/{klsi_id}/orderbook",
		pathP:  map[string]string{"klsi_id": "KXPRES-24-DJT"},
		query:  q,
	}, &out)
	if err != nil {
		t.Fatal(err)
	}
	if gotPath != "/api/v1/klsi/KXPRES-24-DJT/orderbook" {
		t.Fatalf("path: %q", gotPath)
	}
	if gotQuery != "limit=20" {
		t.Fatalf("query: %q", gotQuery)
	}
}

func TestDo_RetryOn429WithRetryAfter(t *testing.T) {
	var calls int32
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		n := atomic.AddInt32(&calls, 1)
		if n == 1 {
			w.Header().Set("Retry-After", "0")
			w.WriteHeader(429)
			w.Write([]byte(`{"error":"slow down"}`))
			return
		}
		w.Write([]byte(`{}`))
	})
	var out map[string]any
	if err := c.do(context.Background(), &request{method: "GET", path: "/x"}, &out); err != nil {
		t.Fatal(err)
	}
	if atomic.LoadInt32(&calls) != 2 {
		t.Fatalf("calls=%d", calls)
	}
}

func TestDo_RetryOn5xx(t *testing.T) {
	var calls int32
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		n := atomic.AddInt32(&calls, 1)
		if n < 3 {
			w.WriteHeader(503)
			return
		}
		w.Write([]byte(`{}`))
	})
	var out map[string]any
	if err := c.do(context.Background(), &request{method: "GET", path: "/x"}, &out); err != nil {
		t.Fatal(err)
	}
	if atomic.LoadInt32(&calls) != 3 {
		t.Fatalf("calls=%d", calls)
	}
}

func TestDo_NoRetryOn4xx(t *testing.T) {
	var calls int32
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&calls, 1)
		w.WriteHeader(404)
		w.Write([]byte(`{"error":"nope"}`))
	})
	err := c.do(context.Background(), &request{method: "GET", path: "/x"}, nil)
	if !IsNotFound(err) {
		t.Fatalf("want NotFound, got %v", err)
	}
	if atomic.LoadInt32(&calls) != 1 {
		t.Fatalf("calls=%d", calls)
	}
}

func TestDo_DecodesAPIError(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(401)
		w.Write([]byte(`{"error":"bad key"}`))
	})
	err := c.do(context.Background(), &request{method: "GET", path: "/x"}, nil)
	var ae *APIError
	if !errors.As(err, &ae) {
		t.Fatalf("want APIError, got %T", err)
	}
	if ae.StatusCode != 401 || ae.Message != "bad key" {
		t.Fatalf("got %+v", ae)
	}
	if ae.Endpoint != "GET /x" {
		t.Fatalf("endpoint %q", ae.Endpoint)
	}
}

func TestDo_ContextCancelStopsRetry(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(503)
	})
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Millisecond)
	defer cancel()
	err := c.do(ctx, &request{method: "GET", path: "/x"}, nil)
	if err == nil {
		t.Fatal("want error")
	}
}

func TestDo_PostBody(t *testing.T) {
	type req struct{ Name string }
	var gotCT string
	var gotBody req
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotCT = r.Header.Get("Content-Type")
		b, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(b, &gotBody)
		w.Write([]byte(`{"key":"abc"}`))
	})
	var out struct{ Key string }
	err := c.do(context.Background(), &request{
		method: "POST",
		path:   "/api/v1/test-key",
		body:   req{Name: "x"},
	}, &out)
	if err != nil {
		t.Fatal(err)
	}
	if gotCT != "application/json" {
		t.Fatalf("ct=%q", gotCT)
	}
	if gotBody.Name != "x" {
		t.Fatalf("body=%+v", gotBody)
	}
	if out.Key != "abc" {
		t.Fatalf("out=%+v", out)
	}
}

func TestDo_NetworkErrorRetried(t *testing.T) {
	// Server that closes immediately to force a connection error.
	var calls int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := atomic.AddInt32(&calls, 1)
		if n < 2 {
			hj, _ := w.(http.Hijacker)
			conn, _, _ := hj.Hijack()
			conn.Close()
			return
		}
		w.Write([]byte(`{}`))
	}))
	t.Cleanup(srv.Close)
	c := NewClient("k", WithBaseURL(srv.URL), WithRateLimit(1000, 1000), WithRetry(5, time.Millisecond))
	if err := c.do(context.Background(), &request{method: "GET", path: "/x"}, nil); err != nil {
		t.Fatal(err)
	}
	if atomic.LoadInt32(&calls) < 2 {
		t.Fatalf("calls=%d", calls)
	}
}

func TestDo_RetryAfterSeconds(t *testing.T) {
	// Verify Retry-After in seconds populates APIError.RetryAfter when retries exhaust.
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Retry-After", "2")
		w.WriteHeader(429)
		w.Write([]byte(`{"error":"rl"}`))
	})
	// Force only one attempt so we surface the error.
	c2 := NewClient("k", WithBaseURL(c.baseURL), WithRateLimit(1000, 1000), WithRetry(1, time.Millisecond))
	err := c2.do(context.Background(), &request{method: "GET", path: "/x"}, nil)
	var ae *APIError
	if !errors.As(err, &ae) {
		t.Fatalf("want APIError")
	}
	if ae.RetryAfter != 2*time.Second {
		t.Fatalf("retry-after=%v", ae.RetryAfter)
	}
}
