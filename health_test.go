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
