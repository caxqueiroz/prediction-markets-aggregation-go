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
