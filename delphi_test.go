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
