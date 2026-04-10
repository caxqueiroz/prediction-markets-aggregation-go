package delphi

import (
	"context"
	"testing"

	"github.com/caxqueiroz/pre-markets-agg/internal/testutil"
)

func TestLimitless_AllEndpoints(t *testing.T) {
	srv := testutil.NewServer(t,
		testutil.Route{Method: "GET", Path: "/api/v1/limitless/L1/market", Body: `{"market_id":"L1","title":"x"}`},
		testutil.Route{Method: "GET", Path: "/api/v1/limitless/L1/orderbook", Body: `{"market_id":"L1","timestamp":"t","bids":[],"asks":[]}`},
		testutil.Route{Method: "GET", Path: "/api/v1/limitless/L1/exchange_prices", Body: `{"market_id":"L1","points":[]}`},
		testutil.Route{Method: "GET", Path: "/api/v1/limitless/L1/tradehistory", Body: `{"trades":[]}`},
		testutil.Route{Method: "GET", Path: "/api/v1/limitless/L1/top_of_book", Body: `{"market_id":"L1","timestamp":"t","bids":[],"asks":[]}`},
		testutil.Route{Method: "GET", Path: "/api/v1/limitless/markets", Body: `{"markets":[]}`},
	)
	c := NewClient("k", WithBaseURL(srv.URL), WithRateLimit(1000, 1000))
	ctx := context.Background()
	if _, err := c.Limitless.GetMarket(ctx, "L1"); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Limitless.GetOrderbook(ctx, "L1", nil); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Limitless.GetExchangePrices(ctx, "L1", nil); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Limitless.GetTradeHistory(ctx, "L1", nil); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Limitless.GetTopOfBook(ctx, "L1"); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Limitless.ListMarkets(ctx, nil); err != nil {
		t.Fatal(err)
	}
}
