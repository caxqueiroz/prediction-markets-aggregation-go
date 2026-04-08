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
