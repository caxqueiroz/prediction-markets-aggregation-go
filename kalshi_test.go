package delphi

import (
	"context"
	"net/http"
	"testing"

	"github.com/caxqueiroz/pre-markets-agg/internal/testutil"
)

func TestKalshi_GetMarket(t *testing.T) {
	srv := testutil.NewServer(t, testutil.Route{
		Method: "GET", Path: "/api/v1/klsi/KX-1/market",
		Body: `{"klsi_id":"KX-1","title":"Test","closed":false}`,
	})
	c := NewClient("k", WithBaseURL(srv.URL), WithRateLimit(1000, 1000))
	m, err := c.Kalshi.GetMarket(context.Background(), "KX-1")
	if err != nil {
		t.Fatal(err)
	}
	if m.KlsiID != "KX-1" {
		t.Fatalf("got %+v", m)
	}
}

func TestKalshi_GetOrderbook(t *testing.T) {
	srv := testutil.NewServer(t, testutil.Route{
		Method: "GET", Path: "/api/v1/klsi/KX-1/orderbook",
		Body: `[{"bid_side":[0,0,10],"ask_side":[0,0,5],"snapshot_time":"2026-01-01T00:00:00Z"}]`,
	})
	c := NewClient("k", WithBaseURL(srv.URL), WithRateLimit(1000, 1000))
	ob, err := c.Kalshi.GetOrderbook(context.Background(), "KX-1", nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(ob) != 1 || len(ob[0].BidSide) != 3 {
		t.Fatalf("got %+v", ob)
	}
}

func TestKalshi_GetTradeHistory(t *testing.T) {
	srv := testutil.NewServer(t, testutil.Route{
		Method: "GET", Path: "/api/v1/klsi/KX-1/tradehistory",
		Body: `[{"trade_id":"t1","timestamp":"2026-01-01T00:00:00Z","yes_price":0.5,"no_price":0.5,"count":1,"taker_side":"buy"}]`,
		Assert: func(t *testing.T, r *http.Request) {
			if r.URL.Query().Get("limit") != "100" {
				t.Errorf("limit=%q", r.URL.Query().Get("limit"))
			}
		},
	})
	c := NewClient("k", WithBaseURL(srv.URL), WithRateLimit(1000, 1000))
	trades, err := c.Kalshi.GetTradeHistory(context.Background(), "KX-1", &TradeHistoryOptions{Limit: 100})
	if err != nil {
		t.Fatal(err)
	}
	if len(trades) != 1 {
		t.Fatalf("got %+v", trades)
	}
}

func TestKalshi_GetPrices(t *testing.T) {
	srv := testutil.NewServer(t, testutil.Route{
		Method: "GET", Path: "/api/v1/klsi/KX-1/prices",
		Body: `[{"timestamp":"2026-01-01T00:00:00Z","yes_bid":0.5,"yes_ask":0.55,"no_bid":0.45,"no_ask":0.5,"volume":100,"open_interest":50}]`,
	})
	c := NewClient("k", WithBaseURL(srv.URL), WithRateLimit(1000, 1000))
	out, err := c.Kalshi.GetPrices(context.Background(), "KX-1", nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(out) != 1 {
		t.Fatalf("got %+v", out)
	}
}

func TestKalshi_GetTopOfBook(t *testing.T) {
	srv := testutil.NewServer(t, testutil.Route{
		Method: "GET", Path: "/api/v1/klsi/KX-1/top_of_book",
		Body: `[{"best_bid":0.5,"best_ask":0.55,"bid_levels":[],"ask_levels":[],"timestamp":"2026-01-01T00:00:00Z"}]`,
	})
	c := NewClient("k", WithBaseURL(srv.URL), WithRateLimit(1000, 1000))
	out, err := c.Kalshi.GetTopOfBook(context.Background(), "KX-1")
	if err != nil {
		t.Fatal(err)
	}
	if len(out) != 1 {
		t.Fatalf("got %+v", out)
	}
}

func TestKalshi_GetRawDeltas(t *testing.T) {
	srv := testutil.NewServer(t, testutil.Route{
		Method: "GET", Path: "/api/v1/klsi/KX-1/raw_deltas",
		Body: `[{"price_level":50,"size_delta":10,"side":"bid","server_timestamp":"2026-01-01T00:00:00Z","ingest_timestamp":"2026-01-01T00:00:00Z"}]`,
	})
	c := NewClient("k", WithBaseURL(srv.URL), WithRateLimit(1000, 1000))
	d, err := c.Kalshi.GetRawDeltas(context.Background(), "KX-1", nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(d) != 1 {
		t.Fatalf("got %+v", d)
	}
}

func TestKalshi_ListMarkets(t *testing.T) {
	srv := testutil.NewServer(t, testutil.Route{
		Method: "GET", Path: "/api/v1/klsi/markets",
		Body: `{"markets":[{"klsi_id":"KX-1","title":"a"}],"count":1,"limit":100,"offset":0}`,
	})
	c := NewClient("k", WithBaseURL(srv.URL), WithRateLimit(1000, 1000))
	p, err := c.Kalshi.ListMarkets(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Markets) != 1 {
		t.Fatalf("got %+v", p)
	}
}

func TestKalshi_ListMarketsByCategory(t *testing.T) {
	srv := testutil.NewServer(t, testutil.Route{
		Method: "GET", Path: "/api/v1/klsi/markets/category/politics",
		Body: `{"markets":[],"count":0,"limit":100,"offset":0}`,
	})
	c := NewClient("k", WithBaseURL(srv.URL), WithRateLimit(1000, 1000))
	if _, err := c.Kalshi.ListMarketsByCategory(context.Background(), "politics", nil); err != nil {
		t.Fatal(err)
	}
}

func TestKalshi_GetEvent(t *testing.T) {
	srv := testutil.NewServer(t, testutil.Route{
		Method: "GET", Path: "/api/v1/klsi/event/E1",
		Body: `{"event_id":"E1","title":"Election"}`,
	})
	c := NewClient("k", WithBaseURL(srv.URL), WithRateLimit(1000, 1000))
	e, err := c.Kalshi.GetEvent(context.Background(), "E1")
	if err != nil {
		t.Fatal(err)
	}
	if e.EventID != "E1" {
		t.Fatalf("got %+v", e)
	}
}

func TestKalshi_GetCluster(t *testing.T) {
	srv := testutil.NewServer(t, testutil.Route{
		Method: "GET", Path: "/api/v1/klsi/KX-1/cluster",
		Body: `{"cluster_id":"c1","members":[]}`,
	})
	c := NewClient("k", WithBaseURL(srv.URL), WithRateLimit(1000, 1000))
	if _, err := c.Kalshi.GetCluster(context.Background(), "KX-1"); err != nil {
		t.Fatal(err)
	}
}

func TestKalshi_GetOrderbookAnalytics(t *testing.T) {
	srv := testutil.NewServer(t, testutil.Route{
		Method: "GET", Path: "/api/v1/klsi/KX-1/orderbook_analytics",
		Body: `{"market_id":"KX-1","timestamp":"2026-01-01T00:00:00Z","bid_ask_spread":1,"mid_price":50.5}`,
	})
	c := NewClient("k", WithBaseURL(srv.URL), WithRateLimit(1000, 1000))
	if _, err := c.Kalshi.GetOrderbookAnalytics(context.Background(), "KX-1", nil); err != nil {
		t.Fatal(err)
	}
}

func TestKalshi_GetBestQuotes(t *testing.T) {
	srv := testutil.NewServer(t, testutil.Route{
		Method: "GET", Path: "/api/v1/klsi/KX-1/orderbook_analytics/best_quotes",
		Body: `{"market_id":"KX-1","points":[]}`,
	})
	c := NewClient("k", WithBaseURL(srv.URL), WithRateLimit(1000, 1000))
	if _, err := c.Kalshi.GetBestQuotes(context.Background(), "KX-1", nil); err != nil {
		t.Fatal(err)
	}
}
