package delphi

import (
	"context"
	"net/url"
	"strconv"
)

// SearchOptions configures search queries.
type SearchOptions struct {
	Limit int
}

func (o *SearchOptions) apply(q url.Values) {
	if o == nil {
		return
	}
	if o.Limit > 0 {
		q.Set("limit", strconv.Itoa(o.Limit))
	}
}

// EventSearchResult is a single hit from Events.
type EventSearchResult struct {
	Type     string `json:"type"`
	MarketID string `json:"market_id"`
	Title    string `json:"title"`
	Category string `json:"category,omitempty"`
}

// Events searches for events matching q across all exchanges.
// The API returns a JSON array of results.
func (s *SearchService) Events(ctx context.Context, q string, opts *SearchOptions) ([]EventSearchResult, error) {
	qv := url.Values{}
	qv.Set("q", q)
	opts.apply(qv)
	var out []EventSearchResult
	if err := s.c.do(ctx, &request{method: "GET", path: "/api/v1/events/search", query: qv}, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// SuggestResponse is the response from Suggest.
type SuggestResponse struct {
	Suggestions []string `json:"suggestions"`
}

// Suggest returns autocomplete suggestions for q.
func (s *SearchService) Suggest(ctx context.Context, q string) (*SuggestResponse, error) {
	qv := url.Values{}
	qv.Set("q", q)
	var out SuggestResponse
	if err := s.c.do(ctx, &request{method: "GET", path: "/api/v1/search/suggest", query: qv}, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// MarketSearchResult is a single hit from Markets.
type MarketSearchResult struct {
	DelphiID    string          `json:"delphi_id"`
	Title       string          `json:"title,omitempty"`
	ClusterSize int             `json:"cluster_size,omitempty"`
	LastUpdate  string          `json:"last_update,omitempty"`
	Markets     []ClusterMarket `json:"markets,omitempty"`
}

// Markets searches Delphi market clusters matching q.
// The API returns a JSON array of results.
func (s *SearchService) Markets(ctx context.Context, q string, opts *SearchOptions) ([]MarketSearchResult, error) {
	qv := url.Values{}
	qv.Set("q", q)
	opts.apply(qv)
	var out []MarketSearchResult
	if err := s.c.do(ctx, &request{method: "GET", path: "/api/v1/search/markets", query: qv}, &out); err != nil {
		return nil, err
	}
	return out, nil
}
