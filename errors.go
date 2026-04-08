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
