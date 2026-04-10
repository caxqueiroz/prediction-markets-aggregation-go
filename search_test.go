package delphi

import (
	"context"
	"net/http"
	"testing"

	"github.com/caxqueiroz/pre-markets-agg/internal/testutil"
)

func TestSearch_Events(t *testing.T) {
	srv := testutil.NewServer(t, testutil.Route{
		Method: "GET", Path: "/api/v1/events/search",
		Body: `[{"type":"kalshi","market_id":"KX-1","title":"Election"}]`,
		Assert: func(t *testing.T, r *http.Request) {
			if r.URL.Query().Get("q") != "election" {
				t.Errorf("q=%q", r.URL.Query().Get("q"))
			}
			if r.URL.Query().Get("limit") != "20" {
				t.Errorf("limit=%q", r.URL.Query().Get("limit"))
			}
		},
	})
	c := NewClient("k", WithBaseURL(srv.URL), WithRateLimit(1000, 1000))
	res, err := c.Search.Events(context.Background(), "election", &SearchOptions{Limit: 20})
	if err != nil {
		t.Fatal(err)
	}
	if len(res) != 1 || res[0].MarketID != "KX-1" {
		t.Fatalf("got %+v", res)
	}
}

func TestSearch_Suggest(t *testing.T) {
	srv := testutil.NewServer(t, testutil.Route{
		Method: "GET", Path: "/api/v1/search/suggest",
		Body: `{"suggestions":["trump","trade"]}`,
	})
	c := NewClient("k", WithBaseURL(srv.URL), WithRateLimit(1000, 1000))
	out, err := c.Search.Suggest(context.Background(), "tr")
	if err != nil {
		t.Fatal(err)
	}
	if len(out.Suggestions) != 2 {
		t.Fatalf("got %+v", out)
	}
}

func TestSearch_Markets(t *testing.T) {
	srv := testutil.NewServer(t, testutil.Route{
		Method: "GET", Path: "/api/v1/search/markets",
		Body: `[{"delphi_id":"d1","title":"Election","cluster_size":3}]`,
	})
	c := NewClient("k", WithBaseURL(srv.URL), WithRateLimit(1000, 1000))
	out, err := c.Search.Markets(context.Background(), "election", nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(out) != 1 {
		t.Fatalf("got %+v", out)
	}
}
