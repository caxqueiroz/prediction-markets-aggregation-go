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
		Body: `{"market_id":"KX-1","title":"Test","status":"open"}`,
	})
	c := NewClient("k", WithBaseURL(srv.URL), WithRateLimit(1000, 1000))
	m, err := c.Kalshi.GetMarket(context.Background(), "KX-1")
	if err != nil {
		t.Fatal(err)
	}
	if m.MarketID != "KX-1" {
		t.Fatalf("got %+v", m)
	}
}

func TestKalshi_GetOrderbook(t *testing.T) {
	srv := testutil.NewServer(t, testutil.Route{
		Method: "GET", Path: "/api/v1/klsi/KX-1/orderbook",
		Body: `{"market_id":"KX-1","timestamp":"2026-01-01T00:00:00Z","bids":[{"price":50,"size":100}],"asks":[{"price":51,"size":80}]}`,
	})
	c := NewClient("k", WithBaseURL(srv.URL), WithRateLimit(1000, 1000))
	ob, err := c.Kalshi.GetOrderbook(context.Background(), "KX-1", nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(ob.Bids) != 1 || ob.Bids[0].Price != 50 {
		t.Fatalf("got %+v", ob)
	}
}

func TestKalshi_GetTradeHistory(t *testing.T) {
	srv := testutil.NewServer(t, testutil.Route{
		Method: "GET", Path: "/api/v1/klsi/KX-1/tradehistory",
		Body: `{"trades":[{"trade_id":"t1","timestamp":"2026-01-01T00:00:00Z","price":50,"size":10}]}`,
		Assert: func(t *testing.T, r *http.Request) {
			if r.URL.Query().Get("limit") != "100" {
				t.Errorf("limit=%q", r.URL.Query().Get("limit"))
			}
		},
	})
	c := NewClient("k", WithBaseURL(srv.URL), WithRateLimit(1000, 1000))
	th, err := c.Kalshi.GetTradeHistory(context.Background(), "KX-1", &TradeHistoryOptions{Limit: 100})
	if err != nil {
		t.Fatal(err)
	}
	if len(th.Trades) != 1 {
		t.Fatalf("got %+v", th)
	}
}

func TestKalshi_GetPrices(t *testing.T) {
	srv := testutil.NewServer(t, testutil.Route{
		Method: "GET", Path: "/api/v1/klsi/KX-1/prices",
		Body: `{"market_id":"KX-1","points":[{"timestamp":"2026-01-01T00:00:00Z","price":50}]}`,
	})
	c := NewClient("k", WithBaseURL(srv.URL), WithRateLimit(1000, 1000))
	out, err := c.Kalshi.GetPrices(context.Background(), "KX-1", nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(out.Points) != 1 {
		t.Fatalf("got %+v", out)
	}
}

func TestKalshi_GetTopOfBook(t *testing.T) {
	srv := testutil.NewServer(t, testutil.Route{
		Method: "GET", Path: "/api/v1/klsi/KX-1/top_of_book",
		Body: `{"market_id":"KX-1","timestamp":"2026-01-01T00:00:00Z","bids":[],"asks":[]}`,
	})
	c := NewClient("k", WithBaseURL(srv.URL), WithRateLimit(1000, 1000))
	if _, err := c.Kalshi.GetTopOfBook(context.Background(), "KX-1"); err != nil {
		t.Fatal(err)
	}
}

func TestKalshi_GetRawDeltas(t *testing.T) {
	srv := testutil.NewServer(t, testutil.Route{
		Method: "GET", Path: "/api/v1/klsi/KX-1/raw_deltas",
		Body: `[{"timestamp":"2026-01-01T00:00:00Z","side":"YES","price":50,"size_delta":10}]`,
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
		Body: `{"markets":[{"market_id":"KX-1","title":"a"}]}`,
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
		Body: `{"markets":[]}`,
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
