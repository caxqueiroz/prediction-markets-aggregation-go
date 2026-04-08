# Delphi Terminal Go Client — Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build a hand-written, fully-typed Go client library for the Delphi Terminal API (`https://api.delphiterminal.co`), covering all REST endpoints across 9 prediction-market exchanges, with built-in rate limiting and retry/backoff.

**Architecture:** Single `Client` struct holding one `*Service` field per resource. All HTTP I/O funnels through `transport.go::do()` which handles auth, rate-limit, retry/backoff, and error decoding. Service methods are thin: build a `request` struct, call `c.do(ctx, req, &out)`, return.

**Tech Stack:** Go 1.23, `net/http`, `encoding/json`, `golang.org/x/time/rate`, `httptest` for tests.

**Spec:** [`docs/superpowers/specs/2026-04-09-delphi-go-client-design.md`](../specs/2026-04-09-delphi-go-client-design.md)

**Working directory:** `/Users/cq/Dev/TipMarket/prediction-markets-aggregation-go`

> **Note:** This directory currently contains an unrelated `go.mod` (`module prediction-markets-aggregation-go`, `go 1.26`). Task 1 will replace it.

---

## File Structure

```
.
├── go.mod, go.sum
├── LICENSE                              # MIT
├── README.md
├── doc.go
├── client.go                            # Client struct, NewClient, service wiring
├── options.go                           # ClientOption funcs
├── transport.go                         # do(), retry, rate-limit, error decoding
├── transport_test.go
├── errors.go
├── errors_test.go
├── pagination.go
├── types_common.go
│
├── health.go         + health_test.go
├── auth.go           + auth_test.go
├── search.go         + search_test.go
├── delphi.go         + delphi_test.go
├── clusters.go       + clusters_test.go
│
├── kalshi.go         + types_kalshi.go     + kalshi_test.go
├── polymarket.go     + types_polymarket.go + polymarket_test.go
├── limitless.go      + types_limitless.go  + limitless_test.go
├── predictfun.go     + types_predictfun.go + predictfun_test.go
├── opinion.go        + types_opinion.go    + opinion_test.go
├── gemini.go         + types_gemini.go     + gemini_test.go
├── manifold.go       + types_manifold.go   + manifold_test.go
├── forecastex.go     + types_forecastex.go + forecastex_test.go
├── predictit.go      + types_predictit.go  + predictit_test.go
│
├── integration_test.go                  # //go:build integration
│
├── internal/
│   ├── ratelimit/
│   │   ├── ratelimit.go
│   │   └── ratelimit_test.go
│   └── testutil/
│       └── server.go
│
├── examples/
│   ├── quickstart/main.go
│   ├── search/main.go
│   └── orderbook/main.go
│
├── testdata/<exchange>/<endpoint>.json
│
└── .github/workflows/test.yml
```

---

## Task 1: Module skeleton & licensing

**Files:**
- Modify: `go.mod`
- Create: `LICENSE`, `doc.go`, `.gitignore`

- [ ] **Step 1: Replace go.mod**

Overwrite `go.mod`:

```
module github.com/caxqueiroz/pre-markets-agg

go 1.23

require golang.org/x/time v0.5.0
```

- [ ] **Step 2: Create LICENSE (MIT)**

Standard MIT text with copyright `2026 caxqueiroz`.

- [ ] **Step 3: Create doc.go**

```go
// Package delphi is a Go client for the Delphi Terminal API
// (https://api.delphiterminal.co), an aggregator of prediction-market
// data across Kalshi, Polymarket, Limitless, Predict.fun, Opinion Labs,
// Gemini, Manifold, ForecastEx, and PredictIt.
//
// Quickstart:
//
//	c := delphi.NewClient(os.Getenv("DELPHI_API_KEY"))
//	mkt, err := c.Kalshi.GetMarket(ctx, "KXPRES-24-DJT")
package delphi
```

- [ ] **Step 4: Create .gitignore**

```
*.test
*.out
coverage.out
.DS_Store
.idea/
.vscode/
```

- [ ] **Step 5: Run go mod tidy**

```bash
go mod tidy
```

Expected: downloads `golang.org/x/time`, writes `go.sum`. No errors.

- [ ] **Step 6: Init git repo and commit**

```bash
git init
git add .
git commit -m "chore: init delphi go client module"
```

---

## Task 2: APIError type and sentinel helpers (TDD)

**Files:**
- Create: `errors.go`, `errors_test.go`

- [ ] **Step 1: Write failing tests**

`errors_test.go`:

```go
package delphi

import (
	"errors"
	"fmt"
	"testing"
	"time"
)

func TestAPIError_Error(t *testing.T) {
	e := &APIError{
		StatusCode: 404,
		Message:    "market not found",
		Endpoint:   "GET /api/v1/klsi/X/market",
	}
	got := e.Error()
	want := "delphi: GET /api/v1/klsi/X/market: 404 market not found"
	if got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestAPIError_Sentinels(t *testing.T) {
	cases := []struct {
		name  string
		err   error
		check func(error) bool
		want  bool
	}{
		{"404 IsNotFound", &APIError{StatusCode: 404}, IsNotFound, true},
		{"500 IsNotFound", &APIError{StatusCode: 500}, IsNotFound, false},
		{"401 IsUnauthorized", &APIError{StatusCode: 401}, IsUnauthorized, true},
		{"429 IsRateLimited", &APIError{StatusCode: 429}, IsRateLimited, true},
		{"500 IsServerError", &APIError{StatusCode: 500}, IsServerError, true},
		{"503 IsServerError", &APIError{StatusCode: 503}, IsServerError, true},
		{"404 IsServerError", &APIError{StatusCode: 404}, IsServerError, false},
		{"nil IsNotFound", nil, IsNotFound, false},
		{"wrapped 404 IsNotFound", fmt.Errorf("wrap: %w", &APIError{StatusCode: 404}), IsNotFound, true},
		{"non-API IsNotFound", errors.New("nope"), IsNotFound, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.check(tc.err); got != tc.want {
				t.Fatalf("got %v want %v", got, tc.want)
			}
		})
	}
}

func TestAPIError_RetryAfter(t *testing.T) {
	e := &APIError{StatusCode: 429, RetryAfter: 5 * time.Second}
	if e.RetryAfter != 5*time.Second {
		t.Fatalf("retry-after lost")
	}
}
```

- [ ] **Step 2: Run tests, expect FAIL**

```bash
go test ./... -run TestAPIError
```

Expected: build failure (`APIError` undefined).

- [ ] **Step 3: Implement errors.go**

```go
package delphi

import (
	"errors"
	"fmt"
	"time"
)

// APIError is returned by all client methods when the Delphi API responds
// with a non-2xx status.
type APIError struct {
	StatusCode int
	Message    string        // from {"error": "..."} body, or status text
	Endpoint   string        // "<METHOD> <path>" for debugging
	RetryAfter time.Duration // populated on 429/503 if Retry-After header is present
}

func (e *APIError) Error() string {
	return fmt.Sprintf("delphi: %s: %d %s", e.Endpoint, e.StatusCode, e.Message)
}

func asAPIError(err error) (*APIError, bool) {
	var ae *APIError
	if errors.As(err, &ae) {
		return ae, true
	}
	return nil, false
}

// IsNotFound reports whether err is a 404 from the Delphi API.
func IsNotFound(err error) bool {
	if ae, ok := asAPIError(err); ok {
		return ae.StatusCode == 404
	}
	return false
}

// IsUnauthorized reports whether err is a 401.
func IsUnauthorized(err error) bool {
	if ae, ok := asAPIError(err); ok {
		return ae.StatusCode == 401
	}
	return false
}

// IsRateLimited reports whether err is a 429.
func IsRateLimited(err error) bool {
	if ae, ok := asAPIError(err); ok {
		return ae.StatusCode == 429
	}
	return false
}

// IsServerError reports whether err is a 5xx.
func IsServerError(err error) bool {
	if ae, ok := asAPIError(err); ok {
		return ae.StatusCode >= 500 && ae.StatusCode < 600
	}
	return false
}
```

- [ ] **Step 4: Run tests, expect PASS**

```bash
go test ./... -run TestAPIError -v
```

- [ ] **Step 5: Commit**

```bash
git add errors.go errors_test.go
git commit -m "feat(errors): add APIError and sentinel helpers"
```

---

## Task 3: Internal rate limiter (TDD)

**Files:**
- Create: `internal/ratelimit/ratelimit.go`, `internal/ratelimit/ratelimit_test.go`

- [ ] **Step 1: Write failing test**

`internal/ratelimit/ratelimit_test.go`:

```go
package ratelimit

import (
	"context"
	"testing"
	"time"
)

func TestLimiter_BurstAllowsImmediate(t *testing.T) {
	l := New(10, 5) // 10 rps, burst 5
	ctx := context.Background()
	start := time.Now()
	for i := 0; i < 5; i++ {
		if err := l.Wait(ctx); err != nil {
			t.Fatal(err)
		}
	}
	if elapsed := time.Since(start); elapsed > 50*time.Millisecond {
		t.Fatalf("burst should be immediate, took %v", elapsed)
	}
}

func TestLimiter_ThrottlesAfterBurst(t *testing.T) {
	l := New(10, 1) // 10 rps, burst 1
	ctx := context.Background()
	_ = l.Wait(ctx)
	start := time.Now()
	_ = l.Wait(ctx)
	if elapsed := time.Since(start); elapsed < 50*time.Millisecond {
		t.Fatalf("second call should have waited ~100ms, took %v", elapsed)
	}
}

func TestLimiter_ContextCancel(t *testing.T) {
	l := New(0.001, 1) // basically no tokens
	_ = l.Wait(context.Background())
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()
	if err := l.Wait(ctx); err == nil {
		t.Fatal("expected context error")
	}
}
```

- [ ] **Step 2: Run tests, expect FAIL**

```bash
go test ./internal/ratelimit/... -v
```

- [ ] **Step 3: Implement ratelimit.go**

```go
// Package ratelimit is a thin wrapper around golang.org/x/time/rate.
package ratelimit

import (
	"context"

	"golang.org/x/time/rate"
)

type Limiter struct {
	r *rate.Limiter
}

// New creates a token-bucket limiter at rps requests/sec with the given burst.
func New(rps float64, burst int) *Limiter {
	return &Limiter{r: rate.NewLimiter(rate.Limit(rps), burst)}
}

// Wait blocks until a token is available or ctx is done.
func (l *Limiter) Wait(ctx context.Context) error {
	return l.r.Wait(ctx)
}
```

- [ ] **Step 4: Run tests, expect PASS**

```bash
go test ./internal/ratelimit/... -v
```

- [ ] **Step 5: Commit**

```bash
git add internal/ratelimit/
git commit -m "feat(ratelimit): add token-bucket limiter wrapper"
```

---

## Task 4: Client struct and options

**Files:**
- Create: `client.go`, `options.go`

> Note: Service fields are wired now even though most service types don't exist yet. Define empty placeholder service structs to keep this task self-contained; later tasks fill in their methods.

- [ ] **Step 1: Create options.go**

```go
package delphi

import (
	"net/http"
	"time"
)

// ClientOption configures a Client.
type ClientOption func(*Client)

// WithHTTPClient overrides the underlying *http.Client (default: 30s timeout).
func WithHTTPClient(h *http.Client) ClientOption {
	return func(c *Client) { c.httpClient = h }
}

// WithBaseURL overrides the API base URL (default: https://api.delphiterminal.co).
// Useful for tests and staging environments.
func WithBaseURL(u string) ClientOption {
	return func(c *Client) { c.baseURL = u }
}

// WithRateLimit configures the client-side token-bucket limiter.
// Default: 5 rps, burst 10 (safe under the 300/min production cap).
func WithRateLimit(rps float64, burst int) ClientOption {
	return func(c *Client) {
		c.rateRPS = rps
		c.rateBurst = burst
	}
}

// WithRetry configures retry behavior on 429/5xx and network errors.
// Default: 3 attempts, 250ms base delay.
func WithRetry(maxAttempts int, baseDelay time.Duration) ClientOption {
	return func(c *Client) {
		c.retryMax = maxAttempts
		c.retryBase = baseDelay
	}
}

// WithUserAgent overrides the User-Agent header.
func WithUserAgent(ua string) ClientOption {
	return func(c *Client) { c.userAgent = ua }
}
```

- [ ] **Step 2: Create client.go**

```go
package delphi

import (
	"net/http"
	"time"

	"github.com/caxqueiroz/pre-markets-agg/internal/ratelimit"
)

const (
	defaultBaseURL   = "https://api.delphiterminal.co"
	defaultUserAgent = "pre-markets-agg-go/0.1.0"
	defaultTimeout   = 30 * time.Second
	defaultRPS       = 5
	defaultBurst     = 10
	defaultRetryMax  = 3
	defaultRetryBase = 250 * time.Millisecond
)

// Client is the Delphi Terminal API client.
type Client struct {
	// Resource services. One per API resource group.
	Health     *HealthService
	Auth       *AuthService
	Search     *SearchService
	Delphi     *DelphiService
	Clusters   *ClustersService
	Kalshi     *KalshiService
	Polymarket *PolymarketService
	Limitless  *LimitlessService
	Predictfun *PredictfunService
	Opinion    *OpinionService
	Gemini     *GeminiService
	Manifold   *ManifoldService
	ForecastEx *ForecastExService
	Predictit  *PredictitService

	// Transport configuration.
	httpClient *http.Client
	baseURL    string
	apiKey     string
	userAgent  string

	rateRPS   float64
	rateBurst int
	limiter   *ratelimit.Limiter

	retryMax  int
	retryBase time.Duration
}

// NewClient creates a Delphi API client. apiKey is sent as the X-API-Key header
// on every request.
func NewClient(apiKey string, opts ...ClientOption) *Client {
	c := &Client{
		httpClient: &http.Client{Timeout: defaultTimeout},
		baseURL:    defaultBaseURL,
		apiKey:     apiKey,
		userAgent:  defaultUserAgent,
		rateRPS:    defaultRPS,
		rateBurst:  defaultBurst,
		retryMax:   defaultRetryMax,
		retryBase:  defaultRetryBase,
	}
	for _, opt := range opts {
		opt(c)
	}
	c.limiter = ratelimit.New(c.rateRPS, c.rateBurst)

	c.Health = &HealthService{c: c}
	c.Auth = &AuthService{c: c}
	c.Search = &SearchService{c: c}
	c.Delphi = &DelphiService{c: c}
	c.Clusters = &ClustersService{c: c}
	c.Kalshi = &KalshiService{c: c}
	c.Polymarket = &PolymarketService{c: c}
	c.Limitless = &LimitlessService{c: c}
	c.Predictfun = &PredictfunService{c: c}
	c.Opinion = &OpinionService{c: c}
	c.Gemini = &GeminiService{c: c}
	c.Manifold = &ManifoldService{c: c}
	c.ForecastEx = &ForecastExService{c: c}
	c.Predictit = &PredictitService{c: c}

	return c
}

// Placeholder service structs. Each is fleshed out in its dedicated task.
type HealthService struct{ c *Client }
type AuthService struct{ c *Client }
type SearchService struct{ c *Client }
type DelphiService struct{ c *Client }
type ClustersService struct{ c *Client }
type KalshiService struct{ c *Client }
type PolymarketService struct{ c *Client }
type LimitlessService struct{ c *Client }
type PredictfunService struct{ c *Client }
type OpinionService struct{ c *Client }
type GeminiService struct{ c *Client }
type ManifoldService struct{ c *Client }
type ForecastExService struct{ c *Client }
type PredictitService struct{ c *Client }
```

- [ ] **Step 3: Build, expect success**

```bash
go build ./...
```

- [ ] **Step 4: Commit**

```bash
git add client.go options.go
git commit -m "feat(client): add Client struct and options"
```

---

## Task 5: Transport layer (TDD)

**Files:**
- Create: `transport.go`, `transport_test.go`

- [ ] **Step 1: Write failing tests**

`transport_test.go`:

```go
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
		path:   "/api/v1/klsi/{id}/orderbook",
		pathP:  map[string]string{"id": "KXPRES-24-DJT"},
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
```

- [ ] **Step 2: Run tests, expect FAIL**

```bash
go test ./... -run TestDo
```

Expected: undefined `request`, `do`, `baseURL`.

- [ ] **Step 3: Implement transport.go**

```go
package delphi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"math/rand"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// request is the internal representation passed to do().
type request struct {
	method string
	path   string            // template, may contain "{name}" placeholders
	pathP  map[string]string // substitutions for {name}
	query  url.Values
	body   any // marshaled to JSON if non-nil
}

func (c *Client) do(ctx context.Context, r *request, out any) error {
	endpoint := r.method + " " + r.path
	fullURL, err := c.buildURL(r)
	if err != nil {
		return fmt.Errorf("delphi: build url: %w", err)
	}

	var bodyBytes []byte
	if r.body != nil {
		bodyBytes, err = json.Marshal(r.body)
		if err != nil {
			return fmt.Errorf("delphi: marshal body: %w", err)
		}
	}

	for attempt := 0; attempt < c.retryMax; attempt++ {
		if err := c.limiter.Wait(ctx); err != nil {
			return err
		}

		req, err := http.NewRequestWithContext(ctx, r.method, fullURL, bytes.NewReader(bodyBytes))
		if err != nil {
			return fmt.Errorf("delphi: new request: %w", err)
		}
		req.Header.Set("X-API-Key", c.apiKey)
		req.Header.Set("Accept", "application/json")
		req.Header.Set("User-Agent", c.userAgent)
		if r.body != nil {
			req.Header.Set("Content-Type", "application/json")
		}

		resp, doErr := c.httpClient.Do(req)
		if doErr != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			if attempt == c.retryMax-1 {
				return fmt.Errorf("delphi: %s: %w", endpoint, doErr)
			}
			if err := sleep(ctx, c.backoff(attempt)); err != nil {
				return err
			}
			continue
		}

		// Read body so we can decode either success or error.
		bodyBytesResp, _ := io.ReadAll(resp.Body)
		_ = resp.Body.Close()

		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			if out == nil || len(bodyBytesResp) == 0 {
				return nil
			}
			if err := json.Unmarshal(bodyBytesResp, out); err != nil {
				return fmt.Errorf("delphi: %s: decode: %w", endpoint, err)
			}
			return nil
		}

		apiErr := decodeAPIError(resp, bodyBytesResp, endpoint)

		if isRetryable(resp.StatusCode) && attempt < c.retryMax-1 {
			delay := c.backoff(attempt)
			if apiErr.RetryAfter > 0 {
				delay = apiErr.RetryAfter
			}
			if err := sleep(ctx, delay); err != nil {
				return err
			}
			continue
		}
		return apiErr
	}
	return errors.New("delphi: retries exhausted")
}

func (c *Client) buildURL(r *request) (string, error) {
	path := r.path
	for k, v := range r.pathP {
		path = strings.ReplaceAll(path, "{"+k+"}", url.PathEscape(v))
	}
	u, err := url.Parse(c.baseURL + path)
	if err != nil {
		return "", err
	}
	if len(r.query) > 0 {
		u.RawQuery = r.query.Encode()
	}
	return u.String(), nil
}

func decodeAPIError(resp *http.Response, body []byte, endpoint string) *APIError {
	ae := &APIError{StatusCode: resp.StatusCode, Endpoint: endpoint}
	var parsed struct {
		Error string `json:"error"`
	}
	if json.Unmarshal(body, &parsed) == nil && parsed.Error != "" {
		ae.Message = parsed.Error
	} else {
		ae.Message = http.StatusText(resp.StatusCode)
	}
	if ra := resp.Header.Get("Retry-After"); ra != "" {
		if secs, err := strconv.Atoi(ra); err == nil {
			ae.RetryAfter = time.Duration(secs) * time.Second
		} else if t, err := http.ParseTime(ra); err == nil {
			d := time.Until(t)
			if d > 0 {
				ae.RetryAfter = d
			}
		}
	}
	return ae
}

func isRetryable(status int) bool {
	switch status {
	case 429, 502, 503, 504:
		return true
	}
	return false
}

func (c *Client) backoff(attempt int) time.Duration {
	base := float64(c.retryBase) * math.Pow(2, float64(attempt))
	jitter := (rand.Float64()*0.4 - 0.2) * base // ±20%
	return time.Duration(base + jitter)
}

func sleep(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		return nil
	}
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-t.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
```

- [ ] **Step 4: Run tests, expect PASS**

```bash
go test ./... -run TestDo -v
```

- [ ] **Step 5: Commit**

```bash
git add transport.go transport_test.go
git commit -m "feat(transport): add do() with retry, rate-limit, and error decoding"
```

---

## Task 6: Test utility helper

**Files:**
- Create: `internal/testutil/server.go`

- [ ] **Step 1: Implement server.go**

```go
// Package testutil provides test helpers for the delphi client.
package testutil

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// Route registers a single (method, path) -> JSON response.
type Route struct {
	Method string
	Path   string
	Status int    // 0 == 200
	Body   string // JSON
	Assert func(*testing.T, *http.Request)
}

// NewServer returns an httptest.Server matching incoming requests against routes.
// Unmatched requests fail the test.
func NewServer(t *testing.T, routes ...Route) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		for _, rt := range routes {
			if rt.Method == r.Method && rt.Path == r.URL.Path {
				if rt.Assert != nil {
					rt.Assert(t, r)
				}
				w.Header().Set("Content-Type", "application/json")
				if rt.Status != 0 {
					w.WriteHeader(rt.Status)
				}
				_, _ = w.Write([]byte(rt.Body))
				return
			}
		}
		t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		w.WriteHeader(http.StatusNotFound)
	}))
	t.Cleanup(srv.Close)
	return srv
}
```

- [ ] **Step 2: Build, expect success**

```bash
go build ./...
```

- [ ] **Step 3: Commit**

```bash
git add internal/testutil/
git commit -m "feat(testutil): add canned-response httptest helper"
```

---

## Task 7: Common types and pagination helpers

**Files:**
- Create: `types_common.go`, `pagination.go`

- [ ] **Step 1: Create types_common.go**

```go
package delphi

import "time"

// Timestamp wraps time.Time for JSON fields that may be RFC3339 or unix seconds.
// All Delphi API timestamps observed are RFC3339 strings; we keep this type for clarity.
type Timestamp struct {
	time.Time
}

// Side is the side of an order or quote.
type Side string

const (
	SideYes Side = "YES"
	SideNo  Side = "NO"
)

// PriceLevel represents a single bid or ask level (price in cents, size in shares).
type PriceLevel struct {
	Price int64 `json:"price"`
	Size  int64 `json:"size"`
}
```

- [ ] **Step 2: Create pagination.go**

```go
package delphi

import (
	"net/url"
	"strconv"
)

// PageOptions are common pagination parameters supported by list endpoints.
// Endpoints differ in which fields they honor; unset fields are not sent.
type PageOptions struct {
	Limit  int    // page size
	Cursor string // opaque cursor token
	Offset int    // alternative to cursor on some endpoints
}

func (p *PageOptions) apply(q url.Values) {
	if p == nil {
		return
	}
	if p.Limit > 0 {
		q.Set("limit", strconv.Itoa(p.Limit))
	}
	if p.Cursor != "" {
		q.Set("cursor", p.Cursor)
	}
	if p.Offset > 0 {
		q.Set("offset", strconv.Itoa(p.Offset))
	}
}

// PageInfo is embedded in *Page response types when the API returns a next cursor.
type PageInfo struct {
	NextCursor string `json:"next_cursor,omitempty"`
}
```

- [ ] **Step 3: Build, expect success**

```bash
go build ./...
```

- [ ] **Step 4: Commit**

```bash
git add types_common.go pagination.go
git commit -m "feat: add common types and pagination helpers"
```

---

## Task 8: Health service (TDD)

**Files:**
- Modify: `client.go` (remove placeholder `HealthService`)
- Create: `health.go`, `health_test.go`

- [ ] **Step 1: Write failing test**

`health_test.go`:

```go
package delphi

import (
	"context"
	"testing"

	"github.com/caxqueiroz/pre-markets-agg/internal/testutil"
)

func TestHealth_Check(t *testing.T) {
	srv := testutil.NewServer(t, testutil.Route{
		Method: "GET", Path: "/health",
		Body: `{"status":"ok","version":"1.2.3"}`,
	})
	c := NewClient("k", WithBaseURL(srv.URL), WithRateLimit(1000, 1000))
	h, err := c.Health.Check(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if h.Status != "ok" || h.Version != "1.2.3" {
		t.Fatalf("got %+v", h)
	}
}
```

- [ ] **Step 2: Run test, expect FAIL** — `c.Health.Check` undefined.

```bash
go test ./... -run TestHealth -v
```

- [ ] **Step 3: Implement health.go**

```go
package delphi

import "context"

// HealthService accesses the unauthenticated /health endpoint.
//
// Note: HealthService is declared in client.go.

// HealthResponse is returned by Check.
type HealthResponse struct {
	Status  string `json:"status"`
	Version string `json:"version,omitempty"`
}

// Check returns the API health status. Does not require authentication.
func (s *HealthService) Check(ctx context.Context) (*HealthResponse, error) {
	var out HealthResponse
	if err := s.c.do(ctx, &request{method: "GET", path: "/health"}, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
```

- [ ] **Step 4: Run test, expect PASS**

```bash
go test ./... -run TestHealth -v
```

- [ ] **Step 5: Commit**

```bash
git add health.go health_test.go
git commit -m "feat(health): add Health.Check"
```

---

## Task 9: Auth service — CreateTestKey (TDD, POST body)

**Files:**
- Create: `auth.go`, `auth_test.go`

- [ ] **Step 1: Write failing test**

`auth_test.go`:

```go
package delphi

import (
	"context"
	"net/http"
	"testing"

	"github.com/caxqueiroz/pre-markets-agg/internal/testutil"
)

func TestAuth_CreateTestKey(t *testing.T) {
	srv := testutil.NewServer(t, testutil.Route{
		Method: "POST", Path: "/api/v1/test-key",
		Body: `{"api_key":"tk_abc","expires_at":"2026-04-09T00:10:00Z","rate_limit":60}`,
		Assert: func(t *testing.T, r *http.Request) {
			if r.Header.Get("Content-Type") != "application/json" {
				t.Errorf("missing content-type")
			}
		},
	})
	c := NewClient("k", WithBaseURL(srv.URL), WithRateLimit(1000, 1000))
	tk, err := c.Auth.CreateTestKey(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if tk.APIKey != "tk_abc" || tk.RateLimit != 60 {
		t.Fatalf("got %+v", tk)
	}
}
```

- [ ] **Step 2: Run test, expect FAIL**

```bash
go test ./... -run TestAuth -v
```

- [ ] **Step 3: Implement auth.go**

```go
package delphi

import "context"

// TestKey is the response from CreateTestKey.
type TestKey struct {
	APIKey    string `json:"api_key"`
	ExpiresAt string `json:"expires_at"`
	RateLimit int    `json:"rate_limit"`
}

// CreateTestKey requests a temporary test API key (valid 10 minutes, 60 rpm).
func (s *AuthService) CreateTestKey(ctx context.Context) (*TestKey, error) {
	var out TestKey
	req := &request{
		method: "POST",
		path:   "/api/v1/test-key",
		body:   struct{}{},
	}
	if err := s.c.do(ctx, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
```

- [ ] **Step 4: Run test, expect PASS**

```bash
go test ./... -run TestAuth -v
```

- [ ] **Step 5: Commit**

```bash
git add auth.go auth_test.go
git commit -m "feat(auth): add Auth.CreateTestKey"
```

---

## Task 10: Search service (TDD)

**Files:**
- Create: `search.go`, `search_test.go`

The Search resource has three endpoints:
- `GET /api/v1/events/search?q=...&limit=...`
- `GET /api/v1/search/suggest?q=...`
- `GET /api/v1/search/markets?q=...&limit=...`

- [ ] **Step 1: Write failing test**

`search_test.go`:

```go
package delphi

import (
	"context"
	"net/http"
	"testing"

	"github.com/caxqueiroz/pre-markets-agg/internal/testutil"
)

func TestSearch_Events(t *testing.T) {
	srv := testutil.NewServer(t, testutil.Route{
		Method: "GET", Path: "/api/v1/events/search",
		Body: `{"results":[{"id":"e1","title":"Election"}]}`,
		Assert: func(t *testing.T, r *http.Request) {
			if r.URL.Query().Get("q") != "election" {
				t.Errorf("q=%q", r.URL.Query().Get("q"))
			}
			if r.URL.Query().Get("limit") != "20" {
				t.Errorf("limit=%q", r.URL.Query().Get("limit"))
			}
		},
	})
	c := NewClient("k", WithBaseURL(srv.URL), WithRateLimit(1000, 1000))
	res, err := c.Search.Events(context.Background(), "election", &SearchOptions{Limit: 20})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Results) != 1 || res.Results[0].ID != "e1" {
		t.Fatalf("got %+v", res)
	}
}

func TestSearch_Suggest(t *testing.T) {
	srv := testutil.NewServer(t, testutil.Route{
		Method: "GET", Path: "/api/v1/search/suggest",
		Body: `{"suggestions":["trump","trade"]}`,
	})
	c := NewClient("k", WithBaseURL(srv.URL), WithRateLimit(1000, 1000))
	out, err := c.Search.Suggest(context.Background(), "tr")
	if err != nil {
		t.Fatal(err)
	}
	if len(out.Suggestions) != 2 {
		t.Fatalf("got %+v", out)
	}
}

func TestSearch_Markets(t *testing.T) {
	srv := testutil.NewServer(t, testutil.Route{
		Method: "GET", Path: "/api/v1/search/markets",
		Body: `{"results":[{"cluster_id":"c1"}]}`,
	})
	c := NewClient("k", WithBaseURL(srv.URL), WithRateLimit(1000, 1000))
	out, err := c.Search.Markets(context.Background(), "election", nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(out.Results) != 1 {
		t.Fatalf("got %+v", out)
	}
}
```

- [ ] **Step 2: Run, expect FAIL**

- [ ] **Step 3: Implement search.go**

```go
package delphi

import (
	"context"
	"net/url"
	"strconv"
)

// SearchOptions configures search queries.
type SearchOptions struct {
	Limit int
}

func (o *SearchOptions) apply(q url.Values) {
	if o == nil {
		return
	}
	if o.Limit > 0 {
		q.Set("limit", strconv.Itoa(o.Limit))
	}
}

// EventSearchResult is a single hit from Events.
type EventSearchResult struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Exchange string `json:"exchange,omitempty"`
}

// EventsSearchResponse is the response from Events.
type EventsSearchResponse struct {
	Results []EventSearchResult `json:"results"`
}

// SuggestResponse is the response from Suggest.
type SuggestResponse struct {
	Suggestions []string `json:"suggestions"`
}

// MarketSearchResult is a single hit from Markets.
type MarketSearchResult struct {
	ClusterID string `json:"cluster_id"`
	Title     string `json:"title,omitempty"`
}

// MarketsSearchResponse is the response from Markets.
type MarketsSearchResponse struct {
	Results []MarketSearchResult `json:"results"`
}

// Events searches for events matching q across all exchanges.
func (s *SearchService) Events(ctx context.Context, q string, opts *SearchOptions) (*EventsSearchResponse, error) {
	qv := url.Values{}
	qv.Set("q", q)
	opts.apply(qv)
	var out EventsSearchResponse
	if err := s.c.do(ctx, &request{method: "GET", path: "/api/v1/events/search", query: qv}, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Suggest returns autocomplete suggestions for q.
func (s *SearchService) Suggest(ctx context.Context, q string) (*SuggestResponse, error) {
	qv := url.Values{}
	qv.Set("q", q)
	var out SuggestResponse
	if err := s.c.do(ctx, &request{method: "GET", path: "/api/v1/search/suggest", query: qv}, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Markets searches Delphi market clusters matching q.
func (s *SearchService) Markets(ctx context.Context, q string, opts *SearchOptions) (*MarketsSearchResponse, error) {
	qv := url.Values{}
	qv.Set("q", q)
	opts.apply(qv)
	var out MarketsSearchResponse
	if err := s.c.do(ctx, &request{method: "GET", path: "/api/v1/search/markets", query: qv}, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
```

- [ ] **Step 4: Run tests, expect PASS**

```bash
go test ./... -run TestSearch -v
```

- [ ] **Step 5: Commit**

```bash
git add search.go search_test.go
git commit -m "feat(search): add Search service (Events, Suggest, Markets)"
```

---

## Task 11: Delphi & Clusters services (TDD)

**Files:**
- Create: `delphi.go`, `delphi_test.go`, `clusters.go`, `clusters_test.go`

Endpoints:
- `GET /api/v1/delphi/{delphi_id}/cluster`
- `GET /api/v1/delphi/{delphi_id}/markets`
- `GET /api/v1/clusters/{cluster_id}`

- [ ] **Step 1: Write failing tests**

`delphi_test.go`:

```go
package delphi

import (
	"context"
	"testing"

	"github.com/caxqueiroz/pre-markets-agg/internal/testutil"
)

func TestDelphi_GetCluster(t *testing.T) {
	srv := testutil.NewServer(t, testutil.Route{
		Method: "GET", Path: "/api/v1/delphi/d1/cluster",
		Body: `{"cluster_id":"c1","title":"2024 election"}`,
	})
	c := NewClient("k", WithBaseURL(srv.URL), WithRateLimit(1000, 1000))
	out, err := c.Delphi.GetCluster(context.Background(), "d1")
	if err != nil {
		t.Fatal(err)
	}
	if out.ClusterID != "c1" {
		t.Fatalf("got %+v", out)
	}
}

func TestDelphi_GetMarkets(t *testing.T) {
	srv := testutil.NewServer(t, testutil.Route{
		Method: "GET", Path: "/api/v1/delphi/d1/markets",
		Body: `{"markets":[{"exchange":"KLSI","market_id":"K1"}]}`,
	})
	c := NewClient("k", WithBaseURL(srv.URL), WithRateLimit(1000, 1000))
	out, err := c.Delphi.GetMarkets(context.Background(), "d1")
	if err != nil {
		t.Fatal(err)
	}
	if len(out.Markets) != 1 {
		t.Fatalf("got %+v", out)
	}
}
```

`clusters_test.go`:

```go
package delphi

import (
	"context"
	"testing"

	"github.com/caxqueiroz/pre-markets-agg/internal/testutil"
)

func TestClusters_Get(t *testing.T) {
	srv := testutil.NewServer(t, testutil.Route{
		Method: "GET", Path: "/api/v1/clusters/c1",
		Body: `{"cluster_id":"c1","members":[{"exchange":"KLSI","market_id":"K1"}],"siamese":[]}`,
	})
	c := NewClient("k", WithBaseURL(srv.URL), WithRateLimit(1000, 1000))
	out, err := c.Clusters.Get(context.Background(), "c1")
	if err != nil {
		t.Fatal(err)
	}
	if out.ClusterID != "c1" || len(out.Members) != 1 {
		t.Fatalf("got %+v", out)
	}
}
```

- [ ] **Step 2: Run, expect FAIL**

- [ ] **Step 3: Implement delphi.go**

```go
package delphi

import "context"

// ClusterMarket is a single market within a cross-exchange cluster.
type ClusterMarket struct {
	Exchange string `json:"exchange"`
	MarketID string `json:"market_id"`
	Title    string `json:"title,omitempty"`
}

// ClusterResponse is the standard cross-exchange cluster payload.
type ClusterResponse struct {
	ClusterID string          `json:"cluster_id"`
	Title     string          `json:"title,omitempty"`
	Members   []ClusterMarket `json:"members,omitempty"`
	Siamese   []ClusterMarket `json:"siamese,omitempty"`
}

// DelphiMarketsResponse lists matched markets across exchanges for a delphi id.
type DelphiMarketsResponse struct {
	Markets []ClusterMarket `json:"markets"`
}

// GetCluster returns cluster metadata for the given delphi id.
func (s *DelphiService) GetCluster(ctx context.Context, delphiID string) (*ClusterResponse, error) {
	var out ClusterResponse
	req := &request{
		method: "GET",
		path:   "/api/v1/delphi/{id}/cluster",
		pathP:  map[string]string{"id": delphiID},
	}
	if err := s.c.do(ctx, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetMarkets returns matched markets across exchanges for the given delphi id.
func (s *DelphiService) GetMarkets(ctx context.Context, delphiID string) (*DelphiMarketsResponse, error) {
	var out DelphiMarketsResponse
	req := &request{
		method: "GET",
		path:   "/api/v1/delphi/{id}/markets",
		pathP:  map[string]string{"id": delphiID},
	}
	if err := s.c.do(ctx, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
```

- [ ] **Step 4: Implement clusters.go**

```go
package delphi

import "context"

// Get returns cluster members and siamese-twin links for cluster id.
func (s *ClustersService) Get(ctx context.Context, clusterID string) (*ClusterResponse, error) {
	var out ClusterResponse
	req := &request{
		method: "GET",
		path:   "/api/v1/clusters/{id}",
		pathP:  map[string]string{"id": clusterID},
	}
	if err := s.c.do(ctx, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
```

- [ ] **Step 5: Run tests, expect PASS**

```bash
go test ./... -run "TestDelphi|TestClusters" -v
```

- [ ] **Step 6: Commit**

```bash
git add delphi.go delphi_test.go clusters.go clusters_test.go
git commit -m "feat(delphi,clusters): add cross-exchange services"
```

---

## Task 12: Kalshi types (`types_kalshi.go`)

**Files:**
- Create: `types_kalshi.go`

- [ ] **Step 1: Implement types_kalshi.go**

```go
package delphi

// KLSIMarket is a Kalshi market summary.
type KLSIMarket struct {
	MarketID    string `json:"market_id"`
	Ticker      string `json:"ticker,omitempty"`
	Title       string `json:"title"`
	Status      string `json:"status,omitempty"`
	Category    string `json:"category,omitempty"`
	OpenTime    string `json:"open_time,omitempty"`
	CloseTime   string `json:"close_time,omitempty"`
	YesBid      int64  `json:"yes_bid,omitempty"`
	YesAsk      int64  `json:"yes_ask,omitempty"`
	LastPrice   int64  `json:"last_price,omitempty"`
	Volume      int64  `json:"volume,omitempty"`
	OpenInterest int64 `json:"open_interest,omitempty"`
}

// KLSIEvent groups Kalshi markets under one event.
type KLSIEvent struct {
	EventID string       `json:"event_id"`
	Title   string       `json:"title"`
	Markets []KLSIMarket `json:"markets,omitempty"`
}

// OrderbookSnapshot is a full-depth orderbook at a point in time.
type OrderbookSnapshot struct {
	MarketID  string       `json:"market_id"`
	Timestamp string       `json:"timestamp"`
	Bids      []PriceLevel `json:"bids"`
	Asks      []PriceLevel `json:"asks"`
}

// TopOfBookKLSI is the top 5 bid/ask levels.
type TopOfBookKLSI struct {
	MarketID  string       `json:"market_id"`
	Timestamp string       `json:"timestamp"`
	Bids      []PriceLevel `json:"bids"`
	Asks      []PriceLevel `json:"asks"`
}

// TradeKLSI is a single trade record.
type TradeKLSI struct {
	TradeID   string `json:"trade_id"`
	Timestamp string `json:"timestamp"`
	Price     int64  `json:"price"`
	Size      int64  `json:"size"`
	Side      Side   `json:"side,omitempty"`
}

// TradeHistoryPage is a page of trades.
type TradeHistoryPage struct {
	Trades []TradeKLSI `json:"trades"`
	PageInfo
}

// PricePoint is a single price-history sample.
type PricePoint struct {
	Timestamp string `json:"timestamp"`
	Price     int64  `json:"price"`
}

// PriceSeries is a price-history series.
type PriceSeries struct {
	MarketID string       `json:"market_id"`
	Points   []PricePoint `json:"points"`
}

// RawDeltaKLSI is a tick-by-tick orderbook change.
type RawDeltaKLSI struct {
	Timestamp string `json:"timestamp"`
	Side      Side   `json:"side"`
	Price     int64  `json:"price"`
	SizeDelta int64  `json:"size_delta"`
}

// KLSIMarketsPage is a paginated list of Kalshi markets.
type KLSIMarketsPage struct {
	Markets []KLSIMarket `json:"markets"`
	PageInfo
}

// OrderbookAnalytics is the pre-computed metrics payload.
type OrderbookAnalytics struct {
	MarketID         string  `json:"market_id"`
	Timestamp        string  `json:"timestamp"`
	BidAskSpread     int64   `json:"bid_ask_spread"`
	MidPrice         float64 `json:"mid_price"`
	WeightedMidPrice float64 `json:"weighted_mid_price,omitempty"`
}

// BestQuotePoint is a single point in a best-quote time series.
type BestQuotePoint struct {
	Timestamp string `json:"timestamp"`
	BestBid   int64  `json:"best_bid"`
	BestAsk   int64  `json:"best_ask"`
}

// BestQuotesSeries is a time series of best bid/ask quotes.
type BestQuotesSeries struct {
	MarketID string           `json:"market_id"`
	Points   []BestQuotePoint `json:"points"`
}
```

- [ ] **Step 2: Build, expect success**

```bash
go build ./...
```

- [ ] **Step 3: Commit**

```bash
git add types_kalshi.go
git commit -m "feat(kalshi): add response types"
```

---

## Task 13: Kalshi service (TDD)

**Files:**
- Create: `kalshi.go`, `kalshi_test.go`

- [ ] **Step 1: Write failing tests**

`kalshi_test.go`:

```go
package delphi

import (
	"context"
	"net/http"
	"testing"

	"github.com/caxqueiroz/pre-markets-agg/internal/testutil"
)

func TestKalshi_GetMarket(t *testing.T) {
	srv := testutil.NewServer(t, testutil.Route{
		Method: "GET", Path: "/api/v1/klsi/KX-1/market",
		Body: `{"market_id":"KX-1","title":"Test","status":"open"}`,
	})
	c := NewClient("k", WithBaseURL(srv.URL), WithRateLimit(1000, 1000))
	m, err := c.Kalshi.GetMarket(context.Background(), "KX-1")
	if err != nil {
		t.Fatal(err)
	}
	if m.MarketID != "KX-1" {
		t.Fatalf("got %+v", m)
	}
}

func TestKalshi_GetOrderbook(t *testing.T) {
	srv := testutil.NewServer(t, testutil.Route{
		Method: "GET", Path: "/api/v1/klsi/KX-1/orderbook",
		Body: `{"market_id":"KX-1","timestamp":"2026-01-01T00:00:00Z","bids":[{"price":50,"size":100}],"asks":[{"price":51,"size":80}]}`,
	})
	c := NewClient("k", WithBaseURL(srv.URL), WithRateLimit(1000, 1000))
	ob, err := c.Kalshi.GetOrderbook(context.Background(), "KX-1", nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(ob.Bids) != 1 || ob.Bids[0].Price != 50 {
		t.Fatalf("got %+v", ob)
	}
}

func TestKalshi_GetTradeHistory(t *testing.T) {
	srv := testutil.NewServer(t, testutil.Route{
		Method: "GET", Path: "/api/v1/klsi/KX-1/tradehistory",
		Body: `{"trades":[{"trade_id":"t1","timestamp":"2026-01-01T00:00:00Z","price":50,"size":10}]}`,
		Assert: func(t *testing.T, r *http.Request) {
			if r.URL.Query().Get("limit") != "100" {
				t.Errorf("limit=%q", r.URL.Query().Get("limit"))
			}
		},
	})
	c := NewClient("k", WithBaseURL(srv.URL), WithRateLimit(1000, 1000))
	th, err := c.Kalshi.GetTradeHistory(context.Background(), "KX-1", &TradeHistoryOptions{Limit: 100})
	if err != nil {
		t.Fatal(err)
	}
	if len(th.Trades) != 1 {
		t.Fatalf("got %+v", th)
	}
}

func TestKalshi_GetPrices(t *testing.T) {
	srv := testutil.NewServer(t, testutil.Route{
		Method: "GET", Path: "/api/v1/klsi/KX-1/prices",
		Body: `{"market_id":"KX-1","points":[{"timestamp":"2026-01-01T00:00:00Z","price":50}]}`,
	})
	c := NewClient("k", WithBaseURL(srv.URL), WithRateLimit(1000, 1000))
	out, err := c.Kalshi.GetPrices(context.Background(), "KX-1", nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(out.Points) != 1 {
		t.Fatalf("got %+v", out)
	}
}

func TestKalshi_GetTopOfBook(t *testing.T) {
	srv := testutil.NewServer(t, testutil.Route{
		Method: "GET", Path: "/api/v1/klsi/KX-1/top_of_book",
		Body: `{"market_id":"KX-1","timestamp":"2026-01-01T00:00:00Z","bids":[],"asks":[]}`,
	})
	c := NewClient("k", WithBaseURL(srv.URL), WithRateLimit(1000, 1000))
	if _, err := c.Kalshi.GetTopOfBook(context.Background(), "KX-1"); err != nil {
		t.Fatal(err)
	}
}

func TestKalshi_GetRawDeltas(t *testing.T) {
	srv := testutil.NewServer(t, testutil.Route{
		Method: "GET", Path: "/api/v1/klsi/KX-1/raw_deltas",
		Body: `[{"timestamp":"2026-01-01T00:00:00Z","side":"YES","price":50,"size_delta":10}]`,
	})
	c := NewClient("k", WithBaseURL(srv.URL), WithRateLimit(1000, 1000))
	d, err := c.Kalshi.GetRawDeltas(context.Background(), "KX-1", nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(d) != 1 {
		t.Fatalf("got %+v", d)
	}
}

func TestKalshi_ListMarkets(t *testing.T) {
	srv := testutil.NewServer(t, testutil.Route{
		Method: "GET", Path: "/api/v1/klsi/markets",
		Body: `{"markets":[{"market_id":"KX-1","title":"a"}]}`,
	})
	c := NewClient("k", WithBaseURL(srv.URL), WithRateLimit(1000, 1000))
	p, err := c.Kalshi.ListMarkets(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Markets) != 1 {
		t.Fatalf("got %+v", p)
	}
}

func TestKalshi_ListMarketsByCategory(t *testing.T) {
	srv := testutil.NewServer(t, testutil.Route{
		Method: "GET", Path: "/api/v1/klsi/markets/category/politics",
		Body: `{"markets":[]}`,
	})
	c := NewClient("k", WithBaseURL(srv.URL), WithRateLimit(1000, 1000))
	if _, err := c.Kalshi.ListMarketsByCategory(context.Background(), "politics", nil); err != nil {
		t.Fatal(err)
	}
}

func TestKalshi_GetEvent(t *testing.T) {
	srv := testutil.NewServer(t, testutil.Route{
		Method: "GET", Path: "/api/v1/klsi/event/E1",
		Body: `{"event_id":"E1","title":"Election"}`,
	})
	c := NewClient("k", WithBaseURL(srv.URL), WithRateLimit(1000, 1000))
	e, err := c.Kalshi.GetEvent(context.Background(), "E1")
	if err != nil {
		t.Fatal(err)
	}
	if e.EventID != "E1" {
		t.Fatalf("got %+v", e)
	}
}

func TestKalshi_GetCluster(t *testing.T) {
	srv := testutil.NewServer(t, testutil.Route{
		Method: "GET", Path: "/api/v1/klsi/KX-1/cluster",
		Body: `{"cluster_id":"c1","members":[]}`,
	})
	c := NewClient("k", WithBaseURL(srv.URL), WithRateLimit(1000, 1000))
	if _, err := c.Kalshi.GetCluster(context.Background(), "KX-1"); err != nil {
		t.Fatal(err)
	}
}

func TestKalshi_GetOrderbookAnalytics(t *testing.T) {
	srv := testutil.NewServer(t, testutil.Route{
		Method: "GET", Path: "/api/v1/klsi/KX-1/orderbook_analytics",
		Body: `{"market_id":"KX-1","timestamp":"2026-01-01T00:00:00Z","bid_ask_spread":1,"mid_price":50.5}`,
	})
	c := NewClient("k", WithBaseURL(srv.URL), WithRateLimit(1000, 1000))
	if _, err := c.Kalshi.GetOrderbookAnalytics(context.Background(), "KX-1", nil); err != nil {
		t.Fatal(err)
	}
}

func TestKalshi_GetBestQuotes(t *testing.T) {
	srv := testutil.NewServer(t, testutil.Route{
		Method: "GET", Path: "/api/v1/klsi/KX-1/orderbook_analytics/best_quotes",
		Body: `{"market_id":"KX-1","points":[]}`,
	})
	c := NewClient("k", WithBaseURL(srv.URL), WithRateLimit(1000, 1000))
	if _, err := c.Kalshi.GetBestQuotes(context.Background(), "KX-1", nil); err != nil {
		t.Fatal(err)
	}
}
```

- [ ] **Step 2: Run tests, expect FAIL**

```bash
go test ./... -run TestKalshi -v
```

- [ ] **Step 3: Implement kalshi.go**

```go
package delphi

import (
	"context"
	"net/url"
	"strconv"
)

// OrderbookOptions configures orderbook queries.
type OrderbookOptions struct {
	Depth int // optional max levels per side
}

func (o *OrderbookOptions) apply(q url.Values) {
	if o == nil {
		return
	}
	if o.Depth > 0 {
		q.Set("depth", strconv.Itoa(o.Depth))
	}
}

// TradeHistoryOptions configures trade-history queries.
type TradeHistoryOptions struct {
	Limit  int
	Cursor string
	Since  string // RFC3339
	Until  string
}

func (o *TradeHistoryOptions) apply(q url.Values) {
	if o == nil {
		return
	}
	if o.Limit > 0 {
		q.Set("limit", strconv.Itoa(o.Limit))
	}
	if o.Cursor != "" {
		q.Set("cursor", o.Cursor)
	}
	if o.Since != "" {
		q.Set("since", o.Since)
	}
	if o.Until != "" {
		q.Set("until", o.Until)
	}
}

// PriceOptions configures price-history queries.
type PriceOptions struct {
	Since      string
	Until      string
	Resolution string // e.g., "1m", "5m", "1h"
}

func (o *PriceOptions) apply(q url.Values) {
	if o == nil {
		return
	}
	if o.Since != "" {
		q.Set("since", o.Since)
	}
	if o.Until != "" {
		q.Set("until", o.Until)
	}
	if o.Resolution != "" {
		q.Set("resolution", o.Resolution)
	}
}

// DeltaOptions configures raw-deltas queries.
type DeltaOptions struct {
	Limit int
	Since string
	Until string
}

func (o *DeltaOptions) apply(q url.Values) {
	if o == nil {
		return
	}
	if o.Limit > 0 {
		q.Set("limit", strconv.Itoa(o.Limit))
	}
	if o.Since != "" {
		q.Set("since", o.Since)
	}
	if o.Until != "" {
		q.Set("until", o.Until)
	}
}

// ListMarketsOptions configures the markets-list endpoints.
type ListMarketsOptions struct {
	PageOptions
	Status string
}

func (o *ListMarketsOptions) apply(q url.Values) {
	if o == nil {
		return
	}
	o.PageOptions.apply(q)
	if o.Status != "" {
		q.Set("status", o.Status)
	}
}

// AnalyticsOptions configures the analytics endpoints.
type AnalyticsOptions struct {
	Since string
	Until string
}

func (o *AnalyticsOptions) apply(q url.Values) {
	if o == nil {
		return
	}
	if o.Since != "" {
		q.Set("since", o.Since)
	}
	if o.Until != "" {
		q.Set("until", o.Until)
	}
}

// --- Service methods ---

func (s *KalshiService) GetMarket(ctx context.Context, klsiID string) (*KLSIMarket, error) {
	var out KLSIMarket
	req := &request{method: "GET", path: "/api/v1/klsi/{id}/market", pathP: map[string]string{"id": klsiID}}
	if err := s.c.do(ctx, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *KalshiService) GetOrderbook(ctx context.Context, klsiID string, opts *OrderbookOptions) (*OrderbookSnapshot, error) {
	q := url.Values{}
	opts.apply(q)
	var out OrderbookSnapshot
	req := &request{method: "GET", path: "/api/v1/klsi/{id}/orderbook", pathP: map[string]string{"id": klsiID}, query: q}
	if err := s.c.do(ctx, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *KalshiService) GetTradeHistory(ctx context.Context, klsiID string, opts *TradeHistoryOptions) (*TradeHistoryPage, error) {
	q := url.Values{}
	opts.apply(q)
	var out TradeHistoryPage
	req := &request{method: "GET", path: "/api/v1/klsi/{id}/tradehistory", pathP: map[string]string{"id": klsiID}, query: q}
	if err := s.c.do(ctx, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *KalshiService) GetPrices(ctx context.Context, klsiID string, opts *PriceOptions) (*PriceSeries, error) {
	q := url.Values{}
	opts.apply(q)
	var out PriceSeries
	req := &request{method: "GET", path: "/api/v1/klsi/{id}/prices", pathP: map[string]string{"id": klsiID}, query: q}
	if err := s.c.do(ctx, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *KalshiService) GetTopOfBook(ctx context.Context, klsiID string) (*TopOfBookKLSI, error) {
	var out TopOfBookKLSI
	req := &request{method: "GET", path: "/api/v1/klsi/{id}/top_of_book", pathP: map[string]string{"id": klsiID}}
	if err := s.c.do(ctx, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *KalshiService) GetRawDeltas(ctx context.Context, klsiID string, opts *DeltaOptions) ([]RawDeltaKLSI, error) {
	q := url.Values{}
	opts.apply(q)
	var out []RawDeltaKLSI
	req := &request{method: "GET", path: "/api/v1/klsi/{id}/raw_deltas", pathP: map[string]string{"id": klsiID}, query: q}
	if err := s.c.do(ctx, req, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *KalshiService) ListMarkets(ctx context.Context, opts *ListMarketsOptions) (*KLSIMarketsPage, error) {
	q := url.Values{}
	opts.apply(q)
	var out KLSIMarketsPage
	req := &request{method: "GET", path: "/api/v1/klsi/markets", query: q}
	if err := s.c.do(ctx, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *KalshiService) ListMarketsByCategory(ctx context.Context, category string, opts *ListMarketsOptions) (*KLSIMarketsPage, error) {
	q := url.Values{}
	opts.apply(q)
	var out KLSIMarketsPage
	req := &request{
		method: "GET",
		path:   "/api/v1/klsi/markets/category/{cat}",
		pathP:  map[string]string{"cat": category},
		query:  q,
	}
	if err := s.c.do(ctx, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *KalshiService) GetEvent(ctx context.Context, eventID string) (*KLSIEvent, error) {
	var out KLSIEvent
	req := &request{method: "GET", path: "/api/v1/klsi/event/{id}", pathP: map[string]string{"id": eventID}}
	if err := s.c.do(ctx, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *KalshiService) GetCluster(ctx context.Context, klsiID string) (*ClusterResponse, error) {
	var out ClusterResponse
	req := &request{method: "GET", path: "/api/v1/klsi/{id}/cluster", pathP: map[string]string{"id": klsiID}}
	if err := s.c.do(ctx, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *KalshiService) GetOrderbookAnalytics(ctx context.Context, klsiID string, opts *AnalyticsOptions) (*OrderbookAnalytics, error) {
	q := url.Values{}
	opts.apply(q)
	var out OrderbookAnalytics
	req := &request{method: "GET", path: "/api/v1/klsi/{id}/orderbook_analytics", pathP: map[string]string{"id": klsiID}, query: q}
	if err := s.c.do(ctx, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *KalshiService) GetBestQuotes(ctx context.Context, klsiID string, opts *AnalyticsOptions) (*BestQuotesSeries, error) {
	q := url.Values{}
	opts.apply(q)
	var out BestQuotesSeries
	req := &request{method: "GET", path: "/api/v1/klsi/{id}/orderbook_analytics/best_quotes", pathP: map[string]string{"id": klsiID}, query: q}
	if err := s.c.do(ctx, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
```

- [ ] **Step 4: Run tests, expect PASS**

```bash
go test ./... -run TestKalshi -v
```

- [ ] **Step 5: Commit**

```bash
git add kalshi.go kalshi_test.go
git commit -m "feat(kalshi): add Kalshi service (12 endpoints)"
```

---

## Task 14: Polymarket types and service (TDD)

> Polymarket has the same shape as Kalshi minus event/cluster/analytics endpoints. Endpoints:
> - `GET /api/v1/poly/{id}/market`
> - `GET /api/v1/poly/{id}/orderbook`
> - `GET /api/v1/poly/{id}/tradehistory`
> - `GET /api/v1/poly/{id}/prices`
> - `GET /api/v1/poly/{id}/top_of_book`
> - `GET /api/v1/poly/{id}/raw_deltas`
> - `GET /api/v1/poly/markets`
> - `GET /api/v1/poly/markets/category/{category}`

**Files:**
- Create: `types_polymarket.go`, `polymarket.go`, `polymarket_test.go`

- [ ] **Step 1: Create types_polymarket.go**

```go
package delphi

// PolyMarket is a Polymarket market summary.
type PolyMarket struct {
	MarketID    string  `json:"market_id"`
	ConditionID string  `json:"condition_id,omitempty"`
	Title       string  `json:"title"`
	Status      string  `json:"status,omitempty"`
	Category    string  `json:"category,omitempty"`
	YesBid      float64 `json:"yes_bid,omitempty"`
	YesAsk      float64 `json:"yes_ask,omitempty"`
	LastPrice   float64 `json:"last_price,omitempty"`
	Volume      float64 `json:"volume,omitempty"`
	Liquidity   float64 `json:"liquidity,omitempty"`
}

// PolyPriceLevel uses sub-cent precision.
type PolyPriceLevel struct {
	Price float64 `json:"price"`
	Size  float64 `json:"size"`
}

// PolyOrderbook is a Polymarket orderbook snapshot.
type PolyOrderbook struct {
	MarketID  string           `json:"market_id"`
	Timestamp string           `json:"timestamp"`
	Bids      []PolyPriceLevel `json:"bids"`
	Asks      []PolyPriceLevel `json:"asks"`
}

// TopOfBookPoly is the top 5 bid/ask levels for a Polymarket market.
type TopOfBookPoly struct {
	MarketID  string           `json:"market_id"`
	Timestamp string           `json:"timestamp"`
	Bids      []PolyPriceLevel `json:"bids"`
	Asks      []PolyPriceLevel `json:"asks"`
}

// PolyTrade is a Polymarket trade record.
type PolyTrade struct {
	TradeID   string  `json:"trade_id"`
	Timestamp string  `json:"timestamp"`
	Price     float64 `json:"price"`
	Size      float64 `json:"size"`
	Side      Side    `json:"side,omitempty"`
}

// PolyTradeHistoryPage is a page of Polymarket trades.
type PolyTradeHistoryPage struct {
	Trades []PolyTrade `json:"trades"`
	PageInfo
}

// PolyPricePoint is a single price-history sample.
type PolyPricePoint struct {
	Timestamp string  `json:"timestamp"`
	Price     float64 `json:"price"`
}

// PolyPriceSeries is a Polymarket price-history series.
type PolyPriceSeries struct {
	MarketID string           `json:"market_id"`
	Points   []PolyPricePoint `json:"points"`
}

// RawDeltaPoly is a raw orderbook delta.
type RawDeltaPoly struct {
	Timestamp string  `json:"timestamp"`
	Side      Side    `json:"side"`
	Price     float64 `json:"price"`
	SizeDelta float64 `json:"size_delta"`
}

// PolyMarketsPage is a paginated list of Polymarket markets.
type PolyMarketsPage struct {
	Markets []PolyMarket `json:"markets"`
	PageInfo
}
```

- [ ] **Step 2: Write failing tests**

`polymarket_test.go`:

```go
package delphi

import (
	"context"
	"testing"

	"github.com/caxqueiroz/pre-markets-agg/internal/testutil"
)

func TestPoly_GetMarket(t *testing.T) {
	srv := testutil.NewServer(t, testutil.Route{
		Method: "GET", Path: "/api/v1/poly/P1/market",
		Body: `{"market_id":"P1","title":"Test","yes_bid":0.55}`,
	})
	c := NewClient("k", WithBaseURL(srv.URL), WithRateLimit(1000, 1000))
	m, err := c.Polymarket.GetMarket(context.Background(), "P1")
	if err != nil {
		t.Fatal(err)
	}
	if m.MarketID != "P1" || m.YesBid != 0.55 {
		t.Fatalf("got %+v", m)
	}
}

func TestPoly_GetOrderbook(t *testing.T) {
	srv := testutil.NewServer(t, testutil.Route{
		Method: "GET", Path: "/api/v1/poly/P1/orderbook",
		Body: `{"market_id":"P1","timestamp":"2026-01-01T00:00:00Z","bids":[{"price":0.55,"size":100}],"asks":[]}`,
	})
	c := NewClient("k", WithBaseURL(srv.URL), WithRateLimit(1000, 1000))
	ob, err := c.Polymarket.GetOrderbook(context.Background(), "P1", nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(ob.Bids) != 1 || ob.Bids[0].Price != 0.55 {
		t.Fatalf("got %+v", ob)
	}
}

func TestPoly_GetTradeHistory(t *testing.T) {
	srv := testutil.NewServer(t, testutil.Route{
		Method: "GET", Path: "/api/v1/poly/P1/tradehistory",
		Body: `{"trades":[]}`,
	})
	c := NewClient("k", WithBaseURL(srv.URL), WithRateLimit(1000, 1000))
	if _, err := c.Polymarket.GetTradeHistory(context.Background(), "P1", nil); err != nil {
		t.Fatal(err)
	}
}

func TestPoly_GetPrices(t *testing.T) {
	srv := testutil.NewServer(t, testutil.Route{
		Method: "GET", Path: "/api/v1/poly/P1/prices",
		Body: `{"market_id":"P1","points":[]}`,
	})
	c := NewClient("k", WithBaseURL(srv.URL), WithRateLimit(1000, 1000))
	if _, err := c.Polymarket.GetPrices(context.Background(), "P1", nil); err != nil {
		t.Fatal(err)
	}
}

func TestPoly_GetTopOfBook(t *testing.T) {
	srv := testutil.NewServer(t, testutil.Route{
		Method: "GET", Path: "/api/v1/poly/P1/top_of_book",
		Body: `{"market_id":"P1","timestamp":"2026-01-01T00:00:00Z","bids":[],"asks":[]}`,
	})
	c := NewClient("k", WithBaseURL(srv.URL), WithRateLimit(1000, 1000))
	if _, err := c.Polymarket.GetTopOfBook(context.Background(), "P1"); err != nil {
		t.Fatal(err)
	}
}

func TestPoly_GetRawDeltas(t *testing.T) {
	srv := testutil.NewServer(t, testutil.Route{
		Method: "GET", Path: "/api/v1/poly/P1/raw_deltas",
		Body: `[]`,
	})
	c := NewClient("k", WithBaseURL(srv.URL), WithRateLimit(1000, 1000))
	if _, err := c.Polymarket.GetRawDeltas(context.Background(), "P1", nil); err != nil {
		t.Fatal(err)
	}
}

func TestPoly_ListMarkets(t *testing.T) {
	srv := testutil.NewServer(t, testutil.Route{
		Method: "GET", Path: "/api/v1/poly/markets",
		Body: `{"markets":[]}`,
	})
	c := NewClient("k", WithBaseURL(srv.URL), WithRateLimit(1000, 1000))
	if _, err := c.Polymarket.ListMarkets(context.Background(), nil); err != nil {
		t.Fatal(err)
	}
}

func TestPoly_ListMarketsByCategory(t *testing.T) {
	srv := testutil.NewServer(t, testutil.Route{
		Method: "GET", Path: "/api/v1/poly/markets/category/sports",
		Body: `{"markets":[]}`,
	})
	c := NewClient("k", WithBaseURL(srv.URL), WithRateLimit(1000, 1000))
	if _, err := c.Polymarket.ListMarketsByCategory(context.Background(), "sports", nil); err != nil {
		t.Fatal(err)
	}
}
```

- [ ] **Step 3: Implement polymarket.go**

```go
package delphi

import (
	"context"
	"net/url"
)

func (s *PolymarketService) GetMarket(ctx context.Context, polyID string) (*PolyMarket, error) {
	var out PolyMarket
	req := &request{method: "GET", path: "/api/v1/poly/{id}/market", pathP: map[string]string{"id": polyID}}
	if err := s.c.do(ctx, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *PolymarketService) GetOrderbook(ctx context.Context, polyID string, opts *OrderbookOptions) (*PolyOrderbook, error) {
	q := url.Values{}
	opts.apply(q)
	var out PolyOrderbook
	req := &request{method: "GET", path: "/api/v1/poly/{id}/orderbook", pathP: map[string]string{"id": polyID}, query: q}
	if err := s.c.do(ctx, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *PolymarketService) GetTradeHistory(ctx context.Context, polyID string, opts *TradeHistoryOptions) (*PolyTradeHistoryPage, error) {
	q := url.Values{}
	opts.apply(q)
	var out PolyTradeHistoryPage
	req := &request{method: "GET", path: "/api/v1/poly/{id}/tradehistory", pathP: map[string]string{"id": polyID}, query: q}
	if err := s.c.do(ctx, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *PolymarketService) GetPrices(ctx context.Context, polyID string, opts *PriceOptions) (*PolyPriceSeries, error) {
	q := url.Values{}
	opts.apply(q)
	var out PolyPriceSeries
	req := &request{method: "GET", path: "/api/v1/poly/{id}/prices", pathP: map[string]string{"id": polyID}, query: q}
	if err := s.c.do(ctx, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *PolymarketService) GetTopOfBook(ctx context.Context, polyID string) (*TopOfBookPoly, error) {
	var out TopOfBookPoly
	req := &request{method: "GET", path: "/api/v1/poly/{id}/top_of_book", pathP: map[string]string{"id": polyID}}
	if err := s.c.do(ctx, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *PolymarketService) GetRawDeltas(ctx context.Context, polyID string, opts *DeltaOptions) ([]RawDeltaPoly, error) {
	q := url.Values{}
	opts.apply(q)
	var out []RawDeltaPoly
	req := &request{method: "GET", path: "/api/v1/poly/{id}/raw_deltas", pathP: map[string]string{"id": polyID}, query: q}
	if err := s.c.do(ctx, req, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *PolymarketService) ListMarkets(ctx context.Context, opts *ListMarketsOptions) (*PolyMarketsPage, error) {
	q := url.Values{}
	opts.apply(q)
	var out PolyMarketsPage
	req := &request{method: "GET", path: "/api/v1/poly/markets", query: q}
	if err := s.c.do(ctx, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *PolymarketService) ListMarketsByCategory(ctx context.Context, category string, opts *ListMarketsOptions) (*PolyMarketsPage, error) {
	q := url.Values{}
	opts.apply(q)
	var out PolyMarketsPage
	req := &request{
		method: "GET",
		path:   "/api/v1/poly/markets/category/{cat}",
		pathP:  map[string]string{"cat": category},
		query:  q,
	}
	if err := s.c.do(ctx, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
```

- [ ] **Step 4: Run tests, expect PASS**

```bash
go test ./... -run TestPoly -v
```

- [ ] **Step 5: Commit**

```bash
git add types_polymarket.go polymarket.go polymarket_test.go
git commit -m "feat(polymarket): add Polymarket service (8 endpoints)"
```

---

## Task 15: Limitless service

**Files:** `types_limitless.go`, `limitless.go`, `limitless_test.go`

Endpoints (per spec):
- `GET /api/v1/limitless/{id}/market`
- `GET /api/v1/limitless/{id}/orderbook`
- `GET /api/v1/limitless/{id}/exchange_prices`
- `GET /api/v1/limitless/{id}/tradehistory`
- `GET /api/v1/limitless/{id}/top_of_book`
- `GET /api/v1/limitless/markets`

- [ ] **Step 1: Create types_limitless.go**

```go
package delphi

type LimitlessMarket struct {
	MarketID  string  `json:"market_id"`
	Title     string  `json:"title"`
	Status    string  `json:"status,omitempty"`
	YesPrice  float64 `json:"yes_price,omitempty"`
	NoPrice   float64 `json:"no_price,omitempty"`
	Volume    float64 `json:"volume,omitempty"`
	Liquidity float64 `json:"liquidity,omitempty"`
}

type LimitlessOrderbook struct {
	MarketID  string           `json:"market_id"`
	Timestamp string           `json:"timestamp"`
	Bids      []PolyPriceLevel `json:"bids"`
	Asks      []PolyPriceLevel `json:"asks"`
}

type LimitlessTrade struct {
	TradeID   string  `json:"trade_id"`
	Timestamp string  `json:"timestamp"`
	Price     float64 `json:"price"`
	Size      float64 `json:"size"`
}

type LimitlessTradeHistoryPage struct {
	Trades []LimitlessTrade `json:"trades"`
	PageInfo
}

type LimitlessPricePoint struct {
	Timestamp string  `json:"timestamp"`
	Price     float64 `json:"price"`
}

type LimitlessPriceSeries struct {
	MarketID string                `json:"market_id"`
	Points   []LimitlessPricePoint `json:"points"`
}

type LimitlessTopOfBook struct {
	MarketID  string           `json:"market_id"`
	Timestamp string           `json:"timestamp"`
	Bids      []PolyPriceLevel `json:"bids"`
	Asks      []PolyPriceLevel `json:"asks"`
}

type LimitlessMarketsPage struct {
	Markets []LimitlessMarket `json:"markets"`
	PageInfo
}
```

- [ ] **Step 2: Write failing test**

`limitless_test.go`:

```go
package delphi

import (
	"context"
	"testing"

	"github.com/caxqueiroz/pre-markets-agg/internal/testutil"
)

func TestLimitless_AllEndpoints(t *testing.T) {
	srv := testutil.NewServer(t,
		testutil.Route{Method: "GET", Path: "/api/v1/limitless/L1/market", Body: `{"market_id":"L1","title":"x"}`},
		testutil.Route{Method: "GET", Path: "/api/v1/limitless/L1/orderbook", Body: `{"market_id":"L1","timestamp":"t","bids":[],"asks":[]}`},
		testutil.Route{Method: "GET", Path: "/api/v1/limitless/L1/exchange_prices", Body: `{"market_id":"L1","points":[]}`},
		testutil.Route{Method: "GET", Path: "/api/v1/limitless/L1/tradehistory", Body: `{"trades":[]}`},
		testutil.Route{Method: "GET", Path: "/api/v1/limitless/L1/top_of_book", Body: `{"market_id":"L1","timestamp":"t","bids":[],"asks":[]}`},
		testutil.Route{Method: "GET", Path: "/api/v1/limitless/markets", Body: `{"markets":[]}`},
	)
	c := NewClient("k", WithBaseURL(srv.URL), WithRateLimit(1000, 1000))
	ctx := context.Background()
	if _, err := c.Limitless.GetMarket(ctx, "L1"); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Limitless.GetOrderbook(ctx, "L1", nil); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Limitless.GetExchangePrices(ctx, "L1", nil); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Limitless.GetTradeHistory(ctx, "L1", nil); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Limitless.GetTopOfBook(ctx, "L1"); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Limitless.ListMarkets(ctx, nil); err != nil {
		t.Fatal(err)
	}
}
```

- [ ] **Step 3: Implement limitless.go**

```go
package delphi

import (
	"context"
	"net/url"
)

func (s *LimitlessService) GetMarket(ctx context.Context, id string) (*LimitlessMarket, error) {
	var out LimitlessMarket
	req := &request{method: "GET", path: "/api/v1/limitless/{id}/market", pathP: map[string]string{"id": id}}
	if err := s.c.do(ctx, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *LimitlessService) GetOrderbook(ctx context.Context, id string, opts *OrderbookOptions) (*LimitlessOrderbook, error) {
	q := url.Values{}
	opts.apply(q)
	var out LimitlessOrderbook
	req := &request{method: "GET", path: "/api/v1/limitless/{id}/orderbook", pathP: map[string]string{"id": id}, query: q}
	if err := s.c.do(ctx, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *LimitlessService) GetExchangePrices(ctx context.Context, id string, opts *PriceOptions) (*LimitlessPriceSeries, error) {
	q := url.Values{}
	opts.apply(q)
	var out LimitlessPriceSeries
	req := &request{method: "GET", path: "/api/v1/limitless/{id}/exchange_prices", pathP: map[string]string{"id": id}, query: q}
	if err := s.c.do(ctx, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *LimitlessService) GetTradeHistory(ctx context.Context, id string, opts *TradeHistoryOptions) (*LimitlessTradeHistoryPage, error) {
	q := url.Values{}
	opts.apply(q)
	var out LimitlessTradeHistoryPage
	req := &request{method: "GET", path: "/api/v1/limitless/{id}/tradehistory", pathP: map[string]string{"id": id}, query: q}
	if err := s.c.do(ctx, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *LimitlessService) GetTopOfBook(ctx context.Context, id string) (*LimitlessTopOfBook, error) {
	var out LimitlessTopOfBook
	req := &request{method: "GET", path: "/api/v1/limitless/{id}/top_of_book", pathP: map[string]string{"id": id}}
	if err := s.c.do(ctx, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *LimitlessService) ListMarkets(ctx context.Context, opts *ListMarketsOptions) (*LimitlessMarketsPage, error) {
	q := url.Values{}
	opts.apply(q)
	var out LimitlessMarketsPage
	req := &request{method: "GET", path: "/api/v1/limitless/markets", query: q}
	if err := s.c.do(ctx, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
```

- [ ] **Step 4: Run tests, expect PASS**

```bash
go test ./... -run TestLimitless -v
```

- [ ] **Step 5: Commit**

```bash
git add types_limitless.go limitless.go limitless_test.go
git commit -m "feat(limitless): add Limitless service"
```

---

## Task 16: Predict.fun service

**Files:** `types_predictfun.go`, `predictfun.go`, `predictfun_test.go`

Endpoints (mirror Limitless, with `/pfun/` prefix):
- `GET /api/v1/pfun/{id}/market`
- `GET /api/v1/pfun/{id}/orderbook`
- `GET /api/v1/pfun/{id}/exchange_prices`
- `GET /api/v1/pfun/{id}/tradehistory`
- `GET /api/v1/pfun/{id}/top_of_book`
- `GET /api/v1/pfun/markets`

- [ ] **Step 1: Create types_predictfun.go**

```go
package delphi

type PfunMarket struct {
	MarketID string  `json:"market_id"`
	Title    string  `json:"title"`
	Status   string  `json:"status,omitempty"`
	YesPrice float64 `json:"yes_price,omitempty"`
	NoPrice  float64 `json:"no_price,omitempty"`
	Volume   float64 `json:"volume,omitempty"`
}

type PfunOrderbook struct {
	MarketID  string           `json:"market_id"`
	Timestamp string           `json:"timestamp"`
	Bids      []PolyPriceLevel `json:"bids"`
	Asks      []PolyPriceLevel `json:"asks"`
}

type PfunTrade struct {
	TradeID   string  `json:"trade_id"`
	Timestamp string  `json:"timestamp"`
	Price     float64 `json:"price"`
	Size      float64 `json:"size"`
}

type PfunTradeHistoryPage struct {
	Trades []PfunTrade `json:"trades"`
	PageInfo
}

type PfunPricePoint struct {
	Timestamp string  `json:"timestamp"`
	Price     float64 `json:"price"`
}

type PfunPriceSeries struct {
	MarketID string           `json:"market_id"`
	Points   []PfunPricePoint `json:"points"`
}

type PfunTopOfBook struct {
	MarketID  string           `json:"market_id"`
	Timestamp string           `json:"timestamp"`
	Bids      []PolyPriceLevel `json:"bids"`
	Asks      []PolyPriceLevel `json:"asks"`
}

type PfunMarketsPage struct {
	Markets []PfunMarket `json:"markets"`
	PageInfo
}
```

- [ ] **Step 2: Write failing test**

`predictfun_test.go`:

```go
package delphi

import (
	"context"
	"testing"

	"github.com/caxqueiroz/pre-markets-agg/internal/testutil"
)

func TestPfun_AllEndpoints(t *testing.T) {
	srv := testutil.NewServer(t,
		testutil.Route{Method: "GET", Path: "/api/v1/pfun/F1/market", Body: `{"market_id":"F1","title":"x"}`},
		testutil.Route{Method: "GET", Path: "/api/v1/pfun/F1/orderbook", Body: `{"market_id":"F1","timestamp":"t","bids":[],"asks":[]}`},
		testutil.Route{Method: "GET", Path: "/api/v1/pfun/F1/exchange_prices", Body: `{"market_id":"F1","points":[]}`},
		testutil.Route{Method: "GET", Path: "/api/v1/pfun/F1/tradehistory", Body: `{"trades":[]}`},
		testutil.Route{Method: "GET", Path: "/api/v1/pfun/F1/top_of_book", Body: `{"market_id":"F1","timestamp":"t","bids":[],"asks":[]}`},
		testutil.Route{Method: "GET", Path: "/api/v1/pfun/markets", Body: `{"markets":[]}`},
	)
	c := NewClient("k", WithBaseURL(srv.URL), WithRateLimit(1000, 1000))
	ctx := context.Background()
	if _, err := c.Predictfun.GetMarket(ctx, "F1"); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Predictfun.GetOrderbook(ctx, "F1", nil); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Predictfun.GetExchangePrices(ctx, "F1", nil); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Predictfun.GetTradeHistory(ctx, "F1", nil); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Predictfun.GetTopOfBook(ctx, "F1"); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Predictfun.ListMarkets(ctx, nil); err != nil {
		t.Fatal(err)
	}
}
```

- [ ] **Step 3: Implement predictfun.go**

```go
package delphi

import (
	"context"
	"net/url"
)

func (s *PredictfunService) GetMarket(ctx context.Context, id string) (*PfunMarket, error) {
	var out PfunMarket
	req := &request{method: "GET", path: "/api/v1/pfun/{id}/market", pathP: map[string]string{"id": id}}
	if err := s.c.do(ctx, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *PredictfunService) GetOrderbook(ctx context.Context, id string, opts *OrderbookOptions) (*PfunOrderbook, error) {
	q := url.Values{}
	opts.apply(q)
	var out PfunOrderbook
	req := &request{method: "GET", path: "/api/v1/pfun/{id}/orderbook", pathP: map[string]string{"id": id}, query: q}
	if err := s.c.do(ctx, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *PredictfunService) GetExchangePrices(ctx context.Context, id string, opts *PriceOptions) (*PfunPriceSeries, error) {
	q := url.Values{}
	opts.apply(q)
	var out PfunPriceSeries
	req := &request{method: "GET", path: "/api/v1/pfun/{id}/exchange_prices", pathP: map[string]string{"id": id}, query: q}
	if err := s.c.do(ctx, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *PredictfunService) GetTradeHistory(ctx context.Context, id string, opts *TradeHistoryOptions) (*PfunTradeHistoryPage, error) {
	q := url.Values{}
	opts.apply(q)
	var out PfunTradeHistoryPage
	req := &request{method: "GET", path: "/api/v1/pfun/{id}/tradehistory", pathP: map[string]string{"id": id}, query: q}
	if err := s.c.do(ctx, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *PredictfunService) GetTopOfBook(ctx context.Context, id string) (*PfunTopOfBook, error) {
	var out PfunTopOfBook
	req := &request{method: "GET", path: "/api/v1/pfun/{id}/top_of_book", pathP: map[string]string{"id": id}}
	if err := s.c.do(ctx, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *PredictfunService) ListMarkets(ctx context.Context, opts *ListMarketsOptions) (*PfunMarketsPage, error) {
	q := url.Values{}
	opts.apply(q)
	var out PfunMarketsPage
	req := &request{method: "GET", path: "/api/v1/pfun/markets", query: q}
	if err := s.c.do(ctx, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
```

- [ ] **Step 4: Run tests, expect PASS**

```bash
go test ./... -run TestPfun -v
```

- [ ] **Step 5: Commit**

```bash
git add types_predictfun.go predictfun.go predictfun_test.go
git commit -m "feat(predictfun): add Predict.fun service"
```

---

## Task 17: Opinion Labs service

**Files:** `types_opinion.go`, `opinion.go`, `opinion_test.go`

Endpoints:
- `GET /api/v1/opinion/{id}/market`
- `GET /api/v1/opinion/{id}/orderbook`
- `GET /api/v1/opinion/{id}/prices`
- `GET /api/v1/opinion/{id}/tradehistory`

- [ ] **Step 1: Create types_opinion.go**

```go
package delphi

type OpinionMarket struct {
	MarketID string  `json:"market_id"`
	Title    string  `json:"title"`
	Status   string  `json:"status,omitempty"`
	YesPrice float64 `json:"yes_price,omitempty"`
	NoPrice  float64 `json:"no_price,omitempty"`
}

type OpinionOrderbook struct {
	MarketID  string           `json:"market_id"`
	Timestamp string           `json:"timestamp"`
	Bids      []PolyPriceLevel `json:"bids"`
	Asks      []PolyPriceLevel `json:"asks"`
}

type OpinionTrade struct {
	TradeID   string  `json:"trade_id"`
	Timestamp string  `json:"timestamp"`
	Price     float64 `json:"price"`
	Size      float64 `json:"size"`
}

type OpinionTradeHistoryPage struct {
	Trades []OpinionTrade `json:"trades"`
	PageInfo
}

type OpinionPricePoint struct {
	Timestamp string  `json:"timestamp"`
	Price     float64 `json:"price"`
}

type OpinionPriceSeries struct {
	MarketID string              `json:"market_id"`
	Points   []OpinionPricePoint `json:"points"`
}
```

- [ ] **Step 2: Write failing test**

`opinion_test.go`:

```go
package delphi

import (
	"context"
	"testing"

	"github.com/caxqueiroz/pre-markets-agg/internal/testutil"
)

func TestOpinion_AllEndpoints(t *testing.T) {
	srv := testutil.NewServer(t,
		testutil.Route{Method: "GET", Path: "/api/v1/opinion/O1/market", Body: `{"market_id":"O1","title":"x"}`},
		testutil.Route{Method: "GET", Path: "/api/v1/opinion/O1/orderbook", Body: `{"market_id":"O1","timestamp":"t","bids":[],"asks":[]}`},
		testutil.Route{Method: "GET", Path: "/api/v1/opinion/O1/prices", Body: `{"market_id":"O1","points":[]}`},
		testutil.Route{Method: "GET", Path: "/api/v1/opinion/O1/tradehistory", Body: `{"trades":[]}`},
	)
	c := NewClient("k", WithBaseURL(srv.URL), WithRateLimit(1000, 1000))
	ctx := context.Background()
	if _, err := c.Opinion.GetMarket(ctx, "O1"); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Opinion.GetOrderbook(ctx, "O1", nil); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Opinion.GetPrices(ctx, "O1", nil); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Opinion.GetTradeHistory(ctx, "O1", nil); err != nil {
		t.Fatal(err)
	}
}
```

- [ ] **Step 3: Implement opinion.go**

```go
package delphi

import (
	"context"
	"net/url"
)

func (s *OpinionService) GetMarket(ctx context.Context, id string) (*OpinionMarket, error) {
	var out OpinionMarket
	req := &request{method: "GET", path: "/api/v1/opinion/{id}/market", pathP: map[string]string{"id": id}}
	if err := s.c.do(ctx, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *OpinionService) GetOrderbook(ctx context.Context, id string, opts *OrderbookOptions) (*OpinionOrderbook, error) {
	q := url.Values{}
	opts.apply(q)
	var out OpinionOrderbook
	req := &request{method: "GET", path: "/api/v1/opinion/{id}/orderbook", pathP: map[string]string{"id": id}, query: q}
	if err := s.c.do(ctx, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *OpinionService) GetPrices(ctx context.Context, id string, opts *PriceOptions) (*OpinionPriceSeries, error) {
	q := url.Values{}
	opts.apply(q)
	var out OpinionPriceSeries
	req := &request{method: "GET", path: "/api/v1/opinion/{id}/prices", pathP: map[string]string{"id": id}, query: q}
	if err := s.c.do(ctx, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *OpinionService) GetTradeHistory(ctx context.Context, id string, opts *TradeHistoryOptions) (*OpinionTradeHistoryPage, error) {
	q := url.Values{}
	opts.apply(q)
	var out OpinionTradeHistoryPage
	req := &request{method: "GET", path: "/api/v1/opinion/{id}/tradehistory", pathP: map[string]string{"id": id}, query: q}
	if err := s.c.do(ctx, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
```

- [ ] **Step 4: Run tests, expect PASS**

```bash
go test ./... -run TestOpinion -v
```

- [ ] **Step 5: Commit**

```bash
git add types_opinion.go opinion.go opinion_test.go
git commit -m "feat(opinion): add Opinion Labs service"
```

---

## Task 18: Long-tail exchanges (Gemini, Manifold, ForecastEx, Predictit)

> Each follows the same pattern as Opinion (4 endpoints: market, orderbook, prices, tradehistory). The OpenAPI summary doesn't enumerate every field, so define types with the common fields and add more once integration smoke testing reveals them.

For each exchange below, the path prefix and minimum endpoints are:

| Exchange | Service | Prefix | Endpoints |
|---|---|---|---|
| Gemini | `GeminiService` | `/api/v1/gemini` | market, orderbook, prices, tradehistory, markets list |
| Manifold | `ManifoldService` | `/api/v1/manifold` | market, orderbook, prices, tradehistory, markets list |
| ForecastEx | `ForecastExService` | `/api/v1/forecastex` | market, orderbook, prices, tradehistory, markets list |
| Predictit | `PredictitService` | `/api/v1/predictit` | market, orderbook, prices, tradehistory, markets list |

For each exchange `<X>` (lowercase package-level prefix `<x>`), do steps 1–6 below.

- [ ] **Step 1 (per exchange): Create `types_<x>.go`**

Template (substitute names; for Gemini, replace `<X>` with `Gemini`, type prefix with `Gemini`):

```go
package delphi

type <X>Market struct {
	MarketID string  `json:"market_id"`
	Title    string  `json:"title"`
	Status   string  `json:"status,omitempty"`
	YesPrice float64 `json:"yes_price,omitempty"`
	NoPrice  float64 `json:"no_price,omitempty"`
	Volume   float64 `json:"volume,omitempty"`
}

type <X>Orderbook struct {
	MarketID  string           `json:"market_id"`
	Timestamp string           `json:"timestamp"`
	Bids      []PolyPriceLevel `json:"bids"`
	Asks      []PolyPriceLevel `json:"asks"`
}

type <X>Trade struct {
	TradeID   string  `json:"trade_id"`
	Timestamp string  `json:"timestamp"`
	Price     float64 `json:"price"`
	Size      float64 `json:"size"`
}

type <X>TradeHistoryPage struct {
	Trades []<X>Trade `json:"trades"`
	PageInfo
}

type <X>PricePoint struct {
	Timestamp string  `json:"timestamp"`
	Price     float64 `json:"price"`
}

type <X>PriceSeries struct {
	MarketID string         `json:"market_id"`
	Points   []<X>PricePoint `json:"points"`
}

type <X>MarketsPage struct {
	Markets []<X>Market `json:"markets"`
	PageInfo
}
```

- [ ] **Step 2 (per exchange): Write `<x>_test.go`**

Template (for Gemini, prefix `/api/v1/gemini`, service `c.Gemini`):

```go
package delphi

import (
	"context"
	"testing"

	"github.com/caxqueiroz/pre-markets-agg/internal/testutil"
)

func Test<X>_AllEndpoints(t *testing.T) {
	srv := testutil.NewServer(t,
		testutil.Route{Method: "GET", Path: "<PREFIX>/X1/market", Body: `{"market_id":"X1","title":"x"}`},
		testutil.Route{Method: "GET", Path: "<PREFIX>/X1/orderbook", Body: `{"market_id":"X1","timestamp":"t","bids":[],"asks":[]}`},
		testutil.Route{Method: "GET", Path: "<PREFIX>/X1/prices", Body: `{"market_id":"X1","points":[]}`},
		testutil.Route{Method: "GET", Path: "<PREFIX>/X1/tradehistory", Body: `{"trades":[]}`},
		testutil.Route{Method: "GET", Path: "<PREFIX>/markets", Body: `{"markets":[]}`},
	)
	c := NewClient("k", WithBaseURL(srv.URL), WithRateLimit(1000, 1000))
	ctx := context.Background()
	if _, err := c.<X>.GetMarket(ctx, "X1"); err != nil {
		t.Fatal(err)
	}
	if _, err := c.<X>.GetOrderbook(ctx, "X1", nil); err != nil {
		t.Fatal(err)
	}
	if _, err := c.<X>.GetPrices(ctx, "X1", nil); err != nil {
		t.Fatal(err)
	}
	if _, err := c.<X>.GetTradeHistory(ctx, "X1", nil); err != nil {
		t.Fatal(err)
	}
	if _, err := c.<X>.ListMarkets(ctx, nil); err != nil {
		t.Fatal(err)
	}
}
```

- [ ] **Step 3 (per exchange): Implement `<x>.go`**

Template (substitute `<X>` and `<PREFIX>`):

```go
package delphi

import (
	"context"
	"net/url"
)

func (s *<X>Service) GetMarket(ctx context.Context, id string) (*<X>Market, error) {
	var out <X>Market
	req := &request{method: "GET", path: "<PREFIX>/{id}/market", pathP: map[string]string{"id": id}}
	if err := s.c.do(ctx, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *<X>Service) GetOrderbook(ctx context.Context, id string, opts *OrderbookOptions) (*<X>Orderbook, error) {
	q := url.Values{}
	opts.apply(q)
	var out <X>Orderbook
	req := &request{method: "GET", path: "<PREFIX>/{id}/orderbook", pathP: map[string]string{"id": id}, query: q}
	if err := s.c.do(ctx, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *<X>Service) GetPrices(ctx context.Context, id string, opts *PriceOptions) (*<X>PriceSeries, error) {
	q := url.Values{}
	opts.apply(q)
	var out <X>PriceSeries
	req := &request{method: "GET", path: "<PREFIX>/{id}/prices", pathP: map[string]string{"id": id}, query: q}
	if err := s.c.do(ctx, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *<X>Service) GetTradeHistory(ctx context.Context, id string, opts *TradeHistoryOptions) (*<X>TradeHistoryPage, error) {
	q := url.Values{}
	opts.apply(q)
	var out <X>TradeHistoryPage
	req := &request{method: "GET", path: "<PREFIX>/{id}/tradehistory", pathP: map[string]string{"id": id}, query: q}
	if err := s.c.do(ctx, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *<X>Service) ListMarkets(ctx context.Context, opts *ListMarketsOptions) (*<X>MarketsPage, error) {
	q := url.Values{}
	opts.apply(q)
	var out <X>MarketsPage
	req := &request{method: "GET", path: "<PREFIX>/markets", query: q}
	if err := s.c.do(ctx, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
```

- [ ] **Step 4 (per exchange): Run tests, expect PASS**

```bash
go test ./... -run "Test<X>" -v
```

- [ ] **Step 5 (per exchange): Commit**

```bash
git add types_<x>.go <x>.go <x>_test.go
git commit -m "feat(<x>): add <X> service"
```

- [ ] **Step 6: Repeat steps 1–5 for each exchange**

| Exchange | `<X>` | `<x>` | `<PREFIX>` |
|---|---|---|---|
| Gemini | `Gemini` | `gemini` | `/api/v1/gemini` |
| Manifold | `Manifold` | `manifold` | `/api/v1/manifold` |
| ForecastEx | `ForecastEx` | `forecastex` | `/api/v1/forecastex` |
| Predictit | `Predictit` | `predictit` | `/api/v1/predictit` |

After all four are committed, run the full suite:

```bash
go test ./... -v
```

Expected: every test passes.

---

## Task 19: Examples

**Files:**
- Create: `examples/quickstart/main.go`, `examples/search/main.go`, `examples/orderbook/main.go`

> Examples live under `examples/` and each has its own `main` package; they are not built by `go test ./...` but should compile via `go build ./examples/...`.

- [ ] **Step 1: Create examples/quickstart/main.go**

```go
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	delphi "github.com/caxqueiroz/pre-markets-agg"
)

func main() {
	apiKey := os.Getenv("DELPHI_API_KEY")
	if apiKey == "" {
		log.Fatal("set DELPHI_API_KEY")
	}
	c := delphi.NewClient(apiKey)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	h, err := c.Health.Check(ctx)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("API status: %s\n", h.Status)
}
```

- [ ] **Step 2: Create examples/search/main.go**

```go
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	delphi "github.com/caxqueiroz/pre-markets-agg"
)

func main() {
	c := delphi.NewClient(os.Getenv("DELPHI_API_KEY"))
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	res, err := c.Search.Events(ctx, "election", &delphi.SearchOptions{Limit: 10})
	if err != nil {
		log.Fatal(err)
	}
	for _, r := range res.Results {
		fmt.Printf("%s\t%s\n", r.ID, r.Title)
	}
}
```

- [ ] **Step 3: Create examples/orderbook/main.go**

```go
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	delphi "github.com/caxqueiroz/pre-markets-agg"
)

func main() {
	if len(os.Args) < 2 {
		log.Fatal("usage: orderbook <kalshi-market-id>")
	}
	id := os.Args[1]
	c := delphi.NewClient(os.Getenv("DELPHI_API_KEY"))
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	ob, err := c.Kalshi.GetOrderbook(ctx, id, nil)
	if err != nil {
		if delphi.IsNotFound(err) {
			log.Fatalf("market %s not found", id)
		}
		log.Fatal(err)
	}
	fmt.Printf("Top bid: %+v\nTop ask: %+v\n", ob.Bids[0], ob.Asks[0])
}
```

- [ ] **Step 4: Build, expect success**

```bash
go build ./examples/...
```

- [ ] **Step 5: Commit**

```bash
git add examples/
git commit -m "docs(examples): add quickstart, search, orderbook examples"
```

---

## Task 20: Integration smoke test (build-tag gated)

**Files:**
- Create: `integration_test.go`

- [ ] **Step 1: Create integration_test.go**

```go
//go:build integration

package delphi

import (
	"context"
	"os"
	"testing"
	"time"
)

func TestIntegration_Smoke(t *testing.T) {
	apiKey := os.Getenv("DELPHI_API_KEY")
	if apiKey == "" {
		t.Skip("DELPHI_API_KEY not set")
	}
	c := NewClient(apiKey)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	t.Run("health", func(t *testing.T) {
		if _, err := c.Health.Check(ctx); err != nil {
			t.Fatal(err)
		}
	})

	t.Run("test-key", func(t *testing.T) {
		if _, err := c.Auth.CreateTestKey(ctx); err != nil {
			t.Logf("create test key (may fail if not allowed for prod keys): %v", err)
		}
	})

	t.Run("search", func(t *testing.T) {
		if _, err := c.Search.Events(ctx, "election", &SearchOptions{Limit: 5}); err != nil {
			t.Fatal(err)
		}
	})
}
```

- [ ] **Step 2: Verify it does not run under default `go test`**

```bash
go test ./... 2>&1 | grep -i integration || echo "ok: integration test skipped by default"
```

Expected: `ok: integration test skipped by default`.

- [ ] **Step 3: Commit**

```bash
git add integration_test.go
git commit -m "test: add opt-in integration smoke test (build tag: integration)"
```

---

## Task 21: README

**Files:**
- Create: `README.md`

- [ ] **Step 1: Create README.md**

```markdown
# pre-markets-agg

A Go client library for the [Delphi Terminal API](https://api.delphiterminal.co), an aggregator of prediction-market data across **Kalshi, Polymarket, Limitless, Predict.fun, Opinion Labs, Gemini, Manifold, ForecastEx, and PredictIt**.

## Install

```bash
go get github.com/caxqueiroz/pre-markets-agg
```

## Quickstart

```go
package main

import (
    "context"
    "fmt"
    "log"
    "os"

    delphi "github.com/caxqueiroz/pre-markets-agg"
)

func main() {
    c := delphi.NewClient(os.Getenv("DELPHI_API_KEY"))
    ctx := context.Background()

    mkt, err := c.Kalshi.GetMarket(ctx, "KXPRES-24-DJT")
    if err != nil {
        log.Fatal(err)
    }
    fmt.Printf("%s: yes_bid=%d yes_ask=%d\n", mkt.Title, mkt.YesBid, mkt.YesAsk)
}
```

## Authentication

All requests require an API key sent as `X-API-Key`. Generate a 10-minute test key:

```go
tk, _ := c.Auth.CreateTestKey(ctx)
```

## Rate Limiting

The client enforces a token-bucket limiter (default 5 rps, burst 10) safely under the 300 req/min production cap. Override with `WithRateLimit`:

```go
c := delphi.NewClient(key, delphi.WithRateLimit(20, 40))
```

The client also retries on `429`, `502`, `503`, `504`, and network errors with exponential backoff (default 3 attempts). Honors `Retry-After` headers.

## Error Handling

```go
mkt, err := c.Kalshi.GetMarket(ctx, "missing")
switch {
case delphi.IsNotFound(err):
    // 404
case delphi.IsRateLimited(err):
    // 429
case delphi.IsUnauthorized(err):
    // 401
case delphi.IsServerError(err):
    // 5xx
case err != nil:
    // other
}
```

All API errors are `*delphi.APIError` carrying `StatusCode`, `Message`, `Endpoint`, and `RetryAfter`.

## Options

| Option | Default | Purpose |
|---|---|---|
| `WithHTTPClient` | 30s timeout | Use a custom `*http.Client` (instrumentation, proxies) |
| `WithBaseURL` | `https://api.delphiterminal.co` | Override base URL for tests |
| `WithRateLimit` | 5 rps, burst 10 | Token-bucket throttle |
| `WithRetry` | 3 attempts, 250ms base | Retry policy |
| `WithUserAgent` | `pre-markets-agg-go/0.1.0` | Custom UA string |

## Resources

| Service | Highlights |
|---|---|
| `c.Health` | `Check` |
| `c.Auth` | `CreateTestKey` |
| `c.Search` | `Events`, `Suggest`, `Markets` |
| `c.Delphi` | `GetCluster`, `GetMarkets` (cross-exchange) |
| `c.Clusters` | `Get` |
| `c.Kalshi` | Market, orderbook, prices, trades, deltas, events, analytics |
| `c.Polymarket` | Market, orderbook, prices, trades, deltas |
| `c.Limitless` / `c.Predictfun` / `c.Opinion` / `c.Gemini` / `c.Manifold` / `c.ForecastEx` / `c.Predictit` | Market, orderbook, prices, trades |

See `examples/` for runnable programs.

## Testing

```bash
go test ./...                          # unit tests (hermetic, fast)
go test -tags=integration ./...        # opt-in smoke against the live API
```

Set `DELPHI_API_KEY` for integration tests.

## License

MIT
```

- [ ] **Step 2: Commit**

```bash
git add README.md
git commit -m "docs: add README"
```

---

## Task 22: CI workflow and lint config

**Files:**
- Create: `.github/workflows/test.yml`, `.golangci.yml`

- [ ] **Step 1: Create .golangci.yml**

```yaml
run:
  timeout: 5m

linters:
  enable:
    - errcheck
    - govet
    - staticcheck
    - revive
    - gosec
    - ineffassign
    - unused
    - misspell

issues:
  exclude-rules:
    - path: _test\.go
      linters:
        - gosec
        - errcheck
```

- [ ] **Step 2: Create .github/workflows/test.yml**

```yaml
name: test

on:
  push:
    branches: [main]
  pull_request:

jobs:
  test:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
        with:
          go-version: '1.23'
      - run: go mod download
      - run: go build ./...
      - run: go test -race -coverprofile=coverage.out ./...
      - uses: actions/upload-artifact@v4
        with:
          name: coverage
          path: coverage.out

  lint:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
        with:
          go-version: '1.23'
      - uses: golangci/golangci-lint-action@v6
        with:
          version: latest
```

- [ ] **Step 3: Run full local verification**

```bash
go build ./...
go test -race ./...
```

Expected: builds clean, all tests pass with `-race`.

- [ ] **Step 4: Commit**

```bash
git add .golangci.yml .github/
git commit -m "ci: add GitHub Actions test+lint workflow"
```

---

## Task 23: Final verification

- [ ] **Step 1: Run the entire suite with race detector and coverage**

```bash
go test -race -cover ./...
```

Expected: every package passes; transport/errors coverage ≥85%.

- [ ] **Step 2: Confirm `go vet` is clean**

```bash
go vet ./...
```

- [ ] **Step 3: Confirm examples build**

```bash
go build ./examples/...
```

- [ ] **Step 4: Tag v0.1.0**

```bash
git tag v0.1.0
```

- [ ] **Step 5: Final summary commit (if any uncommitted housekeeping)**

```bash
git status
```

Expected: working tree clean.

---

## Spec Coverage Matrix

| Spec section | Covered by |
|---|---|
| §4 Package layout | Tasks 1, 4, 6, 7, 8–18 |
| §5 Public API (Client + options) | Tasks 4 |
| §5 Service method conventions | Tasks 8–18 |
| §6 Transport pipeline (auth, retry, rate-limit, error decode) | Tasks 3, 5 |
| §6 APIError + sentinels | Task 2 |
| §7 Unit tests via httptest | Tasks 5, 8–18 |
| §7 Transport tests | Task 5 |
| §7 Integration smoke | Task 20 |
| §7 testutil helper | Task 6 |
| §8 Tooling (Go 1.23, MIT, golangci, CI) | Tasks 1, 22 |
| §9 Implementation order | Task ordering |
| §10 Risks (pagination, schemas) | Acknowledged in long-tail tasks |
