# Delphi Terminal Go Client — Design Spec

**Date:** 2026-04-09
**Module:** `github.com/caxqueiroz/pre-markets-agg`
**Status:** Draft for review

## 1. Purpose

A Go client library that provides idiomatic, fully-typed access to the
Delphi Terminal API (`https://api.delphiterminal.co`), an aggregator of
prediction-market data across Kalshi, Polymarket, Limitless, Predict.fun,
Opinion Labs, Gemini, Manifold, ForecastEx, and PredictIt.

The library targets Go applications that consume aggregated and
per-exchange market data, orderbooks, trade history, and cross-exchange
cluster matches.

## 2. Goals & Non-Goals

### Goals
- Cover **all** REST endpoints exposed by the API (~50 across 9 exchanges).
- Hand-written, idiomatic Go — no codegen, no generated boilerplate.
- Built-in client-side rate limiting and automatic retry/backoff.
- Single chokepoint transport so resource files stay thin.
- Hermetic unit tests via `httptest.Server`; opt-in integration smoke test.
- Discoverable, grouped resource API (`c.Kalshi.GetOrderbook(...)`).

### Non-Goals (v1)
- WebSockets / streaming — API is REST-only.
- Client-side caching layer.
- Built-in metrics/tracing — caller can wrap `*http.Client`.
- OpenAPI codegen.
- CLI binary.
- Pagination iterators with auto-fetch — return raw page + cursor; caller loops.

## 3. API Surface (Upstream)

- **Base URL:** `https://api.delphiterminal.co`
- **Auth:** `X-API-Key` header. Test keys 60 req/min, prod keys 300 req/min.
- **Errors:** JSON `{"error": "..."}` with standard HTTP codes; 429 on rate limit.
- **Resources:** Health, Auth (`/test-key`), Search, Delphi clusters, Clusters,
  Kalshi, Polymarket, Limitless, Predict.fun, Opinion, Gemini, Manifold,
  ForecastEx, Predictit.
- All endpoints `GET` except `POST /api/v1/test-key`.

## 4. Package Layout

```
pre-markets-agg/
├── go.mod                       // module github.com/caxqueiroz/pre-markets-agg, go 1.23
├── LICENSE                      // MIT
├── README.md                    // quickstart, auth, rate-limits, errors
├── doc.go                       // package godoc overview
│
├── client.go                    // Client struct, NewClient, service wiring
├── options.go                   // ClientOption funcs
├── transport.go                 // do(), retry, rate-limit, error decoding
├── errors.go                    // APIError + sentinel checks
├── pagination.go                // cursor/offset/limit helpers
├── types_common.go              // shared types (Pagination, Timestamp, Money)
│
├── health.go                    // HealthService
├── auth.go                      // AuthService (CreateTestKey)
├── search.go                    // SearchService
├── delphi.go                    // DelphiService
├── clusters.go                  // ClustersService
│
├── kalshi.go                    // KalshiService (+ types_kalshi.go)
├── polymarket.go                // PolymarketService (+ types_polymarket.go)
├── limitless.go
├── predictfun.go
├── opinion.go
├── gemini.go
├── manifold.go
├── forecastex.go
├── predictit.go
│
├── types_kalshi.go              // KLSIMarket, OrderbookSnapshot, RawDeltaKLSI, ...
├── types_polymarket.go
├── types_<exchange>.go          // one per exchange
│
├── internal/
│   ├── ratelimit/               // small wrapper around golang.org/x/time/rate
│   └── testutil/                // canned-response httptest helper
│
├── examples/
│   ├── quickstart/main.go
│   ├── search/main.go
│   └── orderbook/main.go
│
├── testdata/                    // golden JSON fixtures per exchange
│
└── .github/
    └── workflows/test.yml       // go test + golangci-lint on PRs
```

**Rationale:**
- Top-level package, no `pkg/` — consumers `import delphi "github.com/caxqueiroz/pre-markets-agg"`.
- One file per exchange resource keeps each focused (~5–11 methods).
- `types_<exchange>.go` siblings keep schemas near methods without bloating resource files.
- All HTTP plumbing centralized in `transport.go` so resource files are uniform: every method body is essentially `c.do(ctx, req, &out)`.
- `internal/` keeps helpers unexported.

## 5. Public API

### Client construction

```go
type Client struct {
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
    // unexported transport state
}

func NewClient(apiKey string, opts ...ClientOption) *Client
```

### Options

```go
func WithHTTPClient(h *http.Client) ClientOption
func WithBaseURL(url string) ClientOption                       // tests / staging
func WithRateLimit(rps float64, burst int) ClientOption
func WithRetry(maxAttempts int, baseDelay time.Duration) ClientOption
func WithUserAgent(ua string) ClientOption
```

### Defaults
| Option | Default |
|---|---|
| `httpClient` | `&http.Client{Timeout: 30s}` |
| `baseURL` | `https://api.delphiterminal.co` |
| Rate limit | 5 rps, burst 10 (safe under 300/min prod cap) |
| Retry | 3 attempts, 250ms base delay |
| User-Agent | `pre-markets-agg-go/<version>` |

### Service method conventions
- First parameter is always `ctx context.Context`.
- Required path parameters are positional.
- Optional query parameters bundled in a `*FooOptions` struct (nilable; nil = defaults). Avoids long argument lists.
- Returns `(*Result, error)`. Lists return `*FooPage` carrying items + cursor.
- Time fields decode to `time.Time`; cents-denominated prices to `int64`, others `float64`.

### Example — Kalshi service

```go
type KalshiService struct{ c *Client }

func (s *KalshiService) GetMarket(ctx context.Context, klsiID string) (*KLSIMarket, error)
func (s *KalshiService) GetOrderbook(ctx context.Context, klsiID string, opts *OrderbookOptions) (*OrderbookSnapshot, error)
func (s *KalshiService) GetTradeHistory(ctx context.Context, klsiID string, opts *TradeHistoryOptions) (*TradeHistoryPage, error)
func (s *KalshiService) GetPrices(ctx context.Context, klsiID string, opts *PriceOptions) (*PriceSeries, error)
func (s *KalshiService) GetTopOfBook(ctx context.Context, klsiID string) (*TopOfBookKLSI, error)
func (s *KalshiService) GetRawDeltas(ctx context.Context, klsiID string, opts *DeltaOptions) ([]RawDeltaKLSI, error)
func (s *KalshiService) ListMarkets(ctx context.Context, opts *ListMarketsOptions) (*KLSIMarketsPage, error)
func (s *KalshiService) ListMarketsByCategory(ctx context.Context, category string, opts *ListMarketsOptions) (*KLSIMarketsPage, error)
func (s *KalshiService) GetEvent(ctx context.Context, eventID string) (*KLSIEvent, error)
func (s *KalshiService) GetCluster(ctx context.Context, klsiID string) (*ClusterResponse, error)
func (s *KalshiService) GetOrderbookAnalytics(ctx context.Context, klsiID string, opts *AnalyticsOptions) (*OrderbookAnalytics, error)
func (s *KalshiService) GetBestQuotes(ctx context.Context, klsiID string, opts *AnalyticsOptions) (*BestQuotesSeries, error)
```

The other exchange services follow the same shape, restricted to the
endpoints the API actually exposes for that exchange.

### Usage feel

```go
c := delphi.NewClient(os.Getenv("DELPHI_API_KEY"))

ob, err := c.Kalshi.GetOrderbook(ctx, "KXPRES-24-DJT", nil)
results, err := c.Search.Events(ctx, "election", &delphi.SearchOptions{Limit: 20})
cluster, err := c.Delphi.GetCluster(ctx, "delphi_abc123")
```

## 6. Transport Layer

`transport.go` is the only file that knows about `net/http`. Every service
method calls `c.do(ctx, req, &out)`.

```go
type request struct {
    method string
    path   string                  // e.g. "/api/v1/klsi/{id}/orderbook"
    pathP  map[string]string       // path param substitutions
    query  url.Values              // optional
    body   any                     // optional, only for POST /test-key
}

func (c *Client) do(ctx context.Context, r *request, out any) error
```

### Pipeline
1. **Build URL** — substitute `{path}` params (URL-escaped), append query string, prefix `baseURL`.
2. **Build request** — set `X-API-Key`, `Accept: application/json`, `User-Agent`. Set `Content-Type: application/json` only if body is non-nil.
3. **Rate-limit gate** — `c.limiter.Wait(ctx)`. Cancellable.
4. **Execute with retry loop** — up to `maxAttempts`:
   - Send request via `c.httpClient`.
   - **Retry on:** network error, 429, 502, 503, 504.
   - **Don't retry on:** ctx cancel, other 4xx, 2xx.
   - **Backoff:** exponential with ±20% jitter (`base * 2^attempt`); honor `Retry-After` header on 429/503 if present.
   - Bound total wait by ctx deadline.
5. **Decode response:**
   - 2xx → `json.NewDecoder(resp.Body).Decode(out)` (skip if `out == nil`).
   - non-2xx → decode `{"error": "..."}` body into `*APIError`.
6. **Always** drain and close response body.

### Errors

```go
type APIError struct {
    StatusCode int
    Message    string         // from {"error": "..."}
    Endpoint   string         // method + path for debugging
    RetryAfter time.Duration  // populated on 429 if header present
}
func (e *APIError) Error() string

func IsNotFound(err error) bool      // 404
func IsUnauthorized(err error) bool  // 401
func IsRateLimited(err error) bool   // 429
func IsServerError(err error) bool   // 5xx
```

Service files never construct `*http.Request` directly and never decode
errors themselves.

## 7. Testing Strategy

### Unit tests (default `go test ./...`)
- Per service: `httptest.Server` with handlers asserting method/path/query/headers and returning canned JSON.
- Client wired via `WithBaseURL(srv.URL)` and a high rate limit so tests aren't slowed by throttling.
- Table-driven where possible.

### Transport tests (`transport_test.go`)
The high-value, high-risk surface. Cover:
- `X-API-Key` header injection.
- Path templating + query encoding (incl. URL-escaping IDs like `KXPRES-24-DJT`).
- Retry on 429 with `Retry-After` honored.
- Retry on 5xx with exponential backoff.
- Retry on network error.
- **No** retry on 4xx other than 429.
- Context cancel mid-retry stops the loop promptly.
- Rate limiter enforces RPS budget under burst load.
- Error body decoded into `*APIError`; sentinel helpers behave correctly.

Coverage target: ~90% lines for `transport.go` and `errors.go`.

### Integration smoke test (opt-in)
- File: `integration_test.go` with `//go:build integration`.
- Run via `go test -tags=integration ./...`.
- Requires `DELPHI_API_KEY` env var.
- Hits `Health.Check`, `Auth.CreateTestKey`, one search query, one Kalshi market — confirms wire compatibility only.
- **Not** part of normal CI.

### Test helpers
- `internal/testutil/server.go` — small helper that mounts canned responses keyed by `(method, path)`.
- Golden JSON fixtures under `testdata/<exchange>/<endpoint>.json` keep response-shape tests readable.
- No HTTP-client mocking — real `httptest.Server` exercises the full pipeline.

## 8. Tooling & Conventions

- **Go version:** 1.23 minimum.
- **License:** MIT.
- **Lint:** `golangci-lint` with the project-standard config from the global `CLAUDE.md` (errcheck, gosec, govet, staticcheck, revive, etc.).
- **Logging:** library does not log; errors are returned. Callers wrap `http.Client` for tracing/metrics.
- **Style:** standard Go conventions — `userID` not `userId`, short receivers, error wrapping with `fmt.Errorf("...: %w", err)`, early returns, no `interface{}` in public method parameters.
- **CI:** `.github/workflows/test.yml` runs `go test ./...` and `golangci-lint run` on push and PR.

## 9. Implementation Order

Each step is independently testable; no step depends on a later one.

1. **Skeleton:** `go.mod`, `client.go`, `options.go`, `errors.go`, `internal/ratelimit/`, `transport.go`.
2. **Transport tests** — auth, retry, rate-limit, error decoding. Solidify before any service.
3. **`Health` + `Auth`** — smallest services; prove resource pattern + POST body.
4. **`Search` + `Delphi` + `Clusters`** — cross-exchange endpoints.
5. **Kalshi** — first full-size exchange (~11 methods); becomes the template.
6. **Polymarket, Limitless, Predict.fun** — copy the Kalshi shape.
7. **Opinion, Gemini, Manifold, ForecastEx, Predictit** — long tail.
8. **Examples** — `examples/quickstart`, `examples/search`, `examples/orderbook`.
9. **README + CI** — quickstart, auth, rate-limit notes, error handling; GitHub Actions workflow.

## 10. Risks & Open Questions

- **Schema drift:** Hand-written types will drift from the API spec over time. Mitigation: integration smoke test catches breakages early; consider periodic spec diff in a follow-up.
- **Pagination shape:** API spec summary doesn't fully describe pagination tokens per endpoint. The implementation step will need to inspect actual responses; `*FooPage` types may need adjustment per exchange.
- **Exact response schemas:** OpenAPI summary lists schema names but not full field sets. During implementation, hit each endpoint with a real test key once to capture exact JSON shapes; record as golden fixtures.
- **Field naming for rare exchanges:** Predictit, ForecastEx, Manifold etc. may use snake_case fields the API summary didn't show. Verify during step 7.
