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
	ID       string `json:"id"`
	Title    string `json:"title"`
	Exchange string `json:"exchange,omitempty"`
}

// EventsSearchResponse is the response from Events.
type EventsSearchResponse struct {
	Results []EventSearchResult `json:"results"`
}

// SuggestResponse is the response from Suggest.
type SuggestResponse struct {
	Suggestions []string `json:"suggestions"`
}

// MarketSearchResult is a single hit from Markets.
type MarketSearchResult struct {
	ClusterID string `json:"cluster_id"`
	Title     string `json:"title,omitempty"`
}

// MarketsSearchResponse is the response from Markets.
type MarketsSearchResponse struct {
	Results []MarketSearchResult `json:"results"`
}

// Events searches for events matching q across all exchanges.
func (s *SearchService) Events(ctx context.Context, q string, opts *SearchOptions) (*EventsSearchResponse, error) {
	qv := url.Values{}
	qv.Set("q", q)
	opts.apply(qv)
	var out EventsSearchResponse
	if err := s.c.do(ctx, &request{method: "GET", path: "/api/v1/events/search", query: qv}, &out); err != nil {
		return nil, err
	}
	return &out, nil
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

// Markets searches Delphi market clusters matching q.
func (s *SearchService) Markets(ctx context.Context, q string, opts *SearchOptions) (*MarketsSearchResponse, error) {
	qv := url.Values{}
	qv.Set("q", q)
	opts.apply(qv)
	var out MarketsSearchResponse
	if err := s.c.do(ctx, &request{method: "GET", path: "/api/v1/search/markets", query: qv}, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
