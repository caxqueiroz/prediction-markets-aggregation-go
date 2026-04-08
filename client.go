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
