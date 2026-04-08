package delphi

import (
	"context"
	"testing"

	"github.com/caxqueiroz/pre-markets-agg/internal/testutil"
)

func TestClusters_Get(t *testing.T) {
	srv := testutil.NewServer(t, testutil.Route{
		Method: "GET", Path: "/api/v1/clusters/c1",
		Body: `{"cluster_id":"c1","members":[{"exchange":"KLSI","market_id":"K1"}],"siamese":[]}`,
	})
	c := NewClient("k", WithBaseURL(srv.URL), WithRateLimit(1000, 1000))
	out, err := c.Clusters.Get(context.Background(), "c1")
	if err != nil {
		t.Fatal(err)
	}
	if out.ClusterID != "c1" || len(out.Members) != 1 {
		t.Fatalf("got %+v", out)
	}
}
