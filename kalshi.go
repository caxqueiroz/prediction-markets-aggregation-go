package delphi

import (
	"context"
	"net/url"
	"strconv"
)

// OrderbookOptions configures orderbook queries.
type OrderbookOptions struct {
	Depth int // optional max levels per side
}

func (o *OrderbookOptions) apply(q url.Values) {
	if o == nil {
		return
	}
	if o.Depth > 0 {
		q.Set("depth", strconv.Itoa(o.Depth))
	}
}

// TradeHistoryOptions configures trade-history queries.
type TradeHistoryOptions struct {
	Limit  int
	Cursor string
	Since  string // RFC3339
	Until  string
}

func (o *TradeHistoryOptions) apply(q url.Values) {
	if o == nil {
		return
	}
	if o.Limit > 0 {
		q.Set("limit", strconv.Itoa(o.Limit))
	}
	if o.Cursor != "" {
		q.Set("cursor", o.Cursor)
	}
	if o.Since != "" {
		q.Set("since", o.Since)
	}
	if o.Until != "" {
		q.Set("until", o.Until)
	}
}

// PriceOptions configures price-history queries.
type PriceOptions struct {
	Since      string
	Until      string
	Resolution string // e.g., "1m", "5m", "1h"
}

func (o *PriceOptions) apply(q url.Values) {
	if o == nil {
		return
	}
	if o.Since != "" {
		q.Set("since", o.Since)
	}
	if o.Until != "" {
		q.Set("until", o.Until)
	}
	if o.Resolution != "" {
		q.Set("resolution", o.Resolution)
	}
}

// DeltaOptions configures raw-deltas queries.
type DeltaOptions struct {
	Limit int
	Since string
	Until string
}

func (o *DeltaOptions) apply(q url.Values) {
	if o == nil {
		return
	}
	if o.Limit > 0 {
		q.Set("limit", strconv.Itoa(o.Limit))
	}
	if o.Since != "" {
		q.Set("since", o.Since)
	}
	if o.Until != "" {
		q.Set("until", o.Until)
	}
}

// ListMarketsOptions configures the markets-list endpoints.
type ListMarketsOptions struct {
	PageOptions
	Status string
}

func (o *ListMarketsOptions) apply(q url.Values) {
	if o == nil {
		return
	}
	o.PageOptions.apply(q)
	if o.Status != "" {
		q.Set("status", o.Status)
	}
}

// AnalyticsOptions configures the analytics endpoints.
type AnalyticsOptions struct {
	Since string
	Until string
}

func (o *AnalyticsOptions) apply(q url.Values) {
	if o == nil {
		return
	}
	if o.Since != "" {
		q.Set("since", o.Since)
	}
	if o.Until != "" {
		q.Set("until", o.Until)
	}
}

// --- Service methods ---

func (s *KalshiService) GetMarket(ctx context.Context, klsiID string) (*KLSIMarket, error) {
	var out KLSIMarket
	req := &request{method: "GET", path: "/api/v1/klsi/{id}/market", pathP: map[string]string{"id": klsiID}}
	if err := s.c.do(ctx, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *KalshiService) GetOrderbook(ctx context.Context, klsiID string, opts *OrderbookOptions) (*OrderbookSnapshot, error) {
	q := url.Values{}
	opts.apply(q)
	var out OrderbookSnapshot
	req := &request{method: "GET", path: "/api/v1/klsi/{id}/orderbook", pathP: map[string]string{"id": klsiID}, query: q}
	if err := s.c.do(ctx, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *KalshiService) GetTradeHistory(ctx context.Context, klsiID string, opts *TradeHistoryOptions) (*TradeHistoryPage, error) {
	q := url.Values{}
	opts.apply(q)
	var out TradeHistoryPage
	req := &request{method: "GET", path: "/api/v1/klsi/{id}/tradehistory", pathP: map[string]string{"id": klsiID}, query: q}
	if err := s.c.do(ctx, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *KalshiService) GetPrices(ctx context.Context, klsiID string, opts *PriceOptions) (*PriceSeries, error) {
	q := url.Values{}
	opts.apply(q)
	var out PriceSeries
	req := &request{method: "GET", path: "/api/v1/klsi/{id}/prices", pathP: map[string]string{"id": klsiID}, query: q}
	if err := s.c.do(ctx, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *KalshiService) GetTopOfBook(ctx context.Context, klsiID string) (*TopOfBookKLSI, error) {
	var out TopOfBookKLSI
	req := &request{method: "GET", path: "/api/v1/klsi/{id}/top_of_book", pathP: map[string]string{"id": klsiID}}
	if err := s.c.do(ctx, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *KalshiService) GetRawDeltas(ctx context.Context, klsiID string, opts *DeltaOptions) ([]RawDeltaKLSI, error) {
	q := url.Values{}
	opts.apply(q)
	var out []RawDeltaKLSI
	req := &request{method: "GET", path: "/api/v1/klsi/{id}/raw_deltas", pathP: map[string]string{"id": klsiID}, query: q}
	if err := s.c.do(ctx, req, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *KalshiService) ListMarkets(ctx context.Context, opts *ListMarketsOptions) (*KLSIMarketsPage, error) {
	q := url.Values{}
	opts.apply(q)
	var out KLSIMarketsPage
	req := &request{method: "GET", path: "/api/v1/klsi/markets", query: q}
	if err := s.c.do(ctx, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *KalshiService) ListMarketsByCategory(ctx context.Context, category string, opts *ListMarketsOptions) (*KLSIMarketsPage, error) {
	q := url.Values{}
	opts.apply(q)
	var out KLSIMarketsPage
	req := &request{
		method: "GET",
		path:   "/api/v1/klsi/markets/category/{cat}",
		pathP:  map[string]string{"cat": category},
		query:  q,
	}
	if err := s.c.do(ctx, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *KalshiService) GetEvent(ctx context.Context, eventID string) (*KLSIEvent, error) {
	var out KLSIEvent
	req := &request{method: "GET", path: "/api/v1/klsi/event/{id}", pathP: map[string]string{"id": eventID}}
	if err := s.c.do(ctx, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *KalshiService) GetCluster(ctx context.Context, klsiID string) (*ClusterResponse, error) {
	var out ClusterResponse
	req := &request{method: "GET", path: "/api/v1/klsi/{id}/cluster", pathP: map[string]string{"id": klsiID}}
	if err := s.c.do(ctx, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *KalshiService) GetOrderbookAnalytics(ctx context.Context, klsiID string, opts *AnalyticsOptions) (*OrderbookAnalytics, error) {
	q := url.Values{}
	opts.apply(q)
	var out OrderbookAnalytics
	req := &request{method: "GET", path: "/api/v1/klsi/{id}/orderbook_analytics", pathP: map[string]string{"id": klsiID}, query: q}
	if err := s.c.do(ctx, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *KalshiService) GetBestQuotes(ctx context.Context, klsiID string, opts *AnalyticsOptions) (*BestQuotesSeries, error) {
	q := url.Values{}
	opts.apply(q)
	var out BestQuotesSeries
	req := &request{method: "GET", path: "/api/v1/klsi/{id}/orderbook_analytics/best_quotes", pathP: map[string]string{"id": klsiID}, query: q}
	if err := s.c.do(ctx, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
