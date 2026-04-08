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
