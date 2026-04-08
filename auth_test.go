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
