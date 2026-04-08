package delphi

import (
	"context"
	"testing"

	"github.com/caxqueiroz/pre-markets-agg/internal/testutil"
)

func TestPoly_GetMarket(t *testing.T) {
	srv := testutil.NewServer(t, testutil.Route{
		Method: "GET", Path: "/api/v1/poly/P1/market",
		Body: `{"market_id":"P1","title":"Test","yes_bid":0.55}`,
	})
	c := NewClient("k", WithBaseURL(srv.URL), WithRateLimit(1000, 1000))
	m, err := c.Polymarket.GetMarket(context.Background(), "P1")
	if err != nil {
		t.Fatal(err)
	}
	if m.MarketID != "P1" || m.YesBid != 0.55 {
		t.Fatalf("got %+v", m)
	}
}

func TestPoly_GetOrderbook(t *testing.T) {
	srv := testutil.NewServer(t, testutil.Route{
		Method: "GET", Path: "/api/v1/poly/P1/orderbook",
		Body: `{"market_id":"P1","timestamp":"2026-01-01T00:00:00Z","bids":[{"price":0.55,"size":100}],"asks":[]}`,
	})
	c := NewClient("k", WithBaseURL(srv.URL), WithRateLimit(1000, 1000))
	ob, err := c.Polymarket.GetOrderbook(context.Background(), "P1", nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(ob.Bids) != 1 || ob.Bids[0].Price != 0.55 {
		t.Fatalf("got %+v", ob)
	}
}

func TestPoly_GetTradeHistory(t *testing.T) {
	srv := testutil.NewServer(t, testutil.Route{
		Method: "GET", Path: "/api/v1/poly/P1/tradehistory",
		Body: `{"trades":[]}`,
	})
	c := NewClient("k", WithBaseURL(srv.URL), WithRateLimit(1000, 1000))
	if _, err := c.Polymarket.GetTradeHistory(context.Background(), "P1", nil); err != nil {
		t.Fatal(err)
	}
}

func TestPoly_GetPrices(t *testing.T) {
	srv := testutil.NewServer(t, testutil.Route{
		Method: "GET", Path: "/api/v1/poly/P1/prices",
		Body: `{"market_id":"P1","points":[]}`,
	})
	c := NewClient("k", WithBaseURL(srv.URL), WithRateLimit(1000, 1000))
	if _, err := c.Polymarket.GetPrices(context.Background(), "P1", nil); err != nil {
		t.Fatal(err)
	}
}

func TestPoly_GetTopOfBook(t *testing.T) {
	srv := testutil.NewServer(t, testutil.Route{
		Method: "GET", Path: "/api/v1/poly/P1/top_of_book",
		Body: `{"market_id":"P1","timestamp":"2026-01-01T00:00:00Z","bids":[],"asks":[]}`,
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
		Body: `{"markets":[]}`,
	})
	c := NewClient("k", WithBaseURL(srv.URL), WithRateLimit(1000, 1000))
	if _, err := c.Polymarket.ListMarkets(context.Background(), nil); err != nil {
		t.Fatal(err)
	}
}

func TestPoly_ListMarketsByCategory(t *testing.T) {
	srv := testutil.NewServer(t, testutil.Route{
		Method: "GET", Path: "/api/v1/poly/markets/category/sports",
		Body: `{"markets":[]}`,
	})
	c := NewClient("k", WithBaseURL(srv.URL), WithRateLimit(1000, 1000))
	if _, err := c.Polymarket.ListMarketsByCategory(context.Background(), "sports", nil); err != nil {
		t.Fatal(err)
	}
}
