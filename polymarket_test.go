package delphi

import (
	"context"
	"testing"

	"github.com/caxqueiroz/pre-markets-agg/internal/testutil"
)

func TestPoly_GetMarket(t *testing.T) {
	srv := testutil.NewServer(t, testutil.Route{
		Method: "GET", Path: "/api/v1/poly/P1/market",
		Body: `{"poly_id":"P1","title":"Test"}`,
	})
	c := NewClient("k", WithBaseURL(srv.URL), WithRateLimit(1000, 1000))
	m, err := c.Polymarket.GetMarket(context.Background(), "P1")
	if err != nil {
		t.Fatal(err)
	}
	if m.PolyID != "P1" {
		t.Fatalf("got %+v", m)
	}
}

func TestPoly_GetOrderbook(t *testing.T) {
	srv := testutil.NewServer(t, testutil.Route{
		Method: "GET", Path: "/api/v1/poly/P1/orderbook",
		Body: `[{"token_id":"t1","outcome":"Yes","bid_side":[0,0.5],"ask_side":[0,0.6],"snapshot_time":"2026-01-01T00:00:00Z","market_id":"P1"}]`,
	})
	c := NewClient("k", WithBaseURL(srv.URL), WithRateLimit(1000, 1000))
	ob, err := c.Polymarket.GetOrderbook(context.Background(), "P1", nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(ob) != 1 || len(ob[0].BidSide) != 2 {
		t.Fatalf("got %+v", ob)
	}
}

func TestPoly_GetTradeHistory(t *testing.T) {
	srv := testutil.NewServer(t, testutil.Route{
		Method: "GET", Path: "/api/v1/poly/P1/tradehistory",
		Body: `[]`,
	})
	c := NewClient("k", WithBaseURL(srv.URL), WithRateLimit(1000, 1000))
	if _, err := c.Polymarket.GetTradeHistory(context.Background(), "P1", nil); err != nil {
		t.Fatal(err)
	}
}

func TestPoly_GetPrices(t *testing.T) {
	srv := testutil.NewServer(t, testutil.Route{
		Method: "GET", Path: "/api/v1/poly/P1/prices",
		Body: `[]`,
	})
	c := NewClient("k", WithBaseURL(srv.URL), WithRateLimit(1000, 1000))
	if _, err := c.Polymarket.GetPrices(context.Background(), "P1", nil); err != nil {
		t.Fatal(err)
	}
}

func TestPoly_GetTopOfBook(t *testing.T) {
	srv := testutil.NewServer(t, testutil.Route{
		Method: "GET", Path: "/api/v1/poly/P1/top_of_book",
		Body: `[]`,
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
		Body: `{"markets":[],"count":0,"limit":100,"offset":0}`,
	})
	c := NewClient("k", WithBaseURL(srv.URL), WithRateLimit(1000, 1000))
	if _, err := c.Polymarket.ListMarkets(context.Background(), nil); err != nil {
		t.Fatal(err)
	}
}

func TestPoly_ListMarketsByCategory(t *testing.T) {
	srv := testutil.NewServer(t, testutil.Route{
		Method: "GET", Path: "/api/v1/poly/markets/category/sports",
		Body: `{"markets":[],"count":0,"limit":100,"offset":0}`,
	})
	c := NewClient("k", WithBaseURL(srv.URL), WithRateLimit(1000, 1000))
	if _, err := c.Polymarket.ListMarketsByCategory(context.Background(), "sports", nil); err != nil {
		t.Fatal(err)
	}
}
