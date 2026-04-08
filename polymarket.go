package delphi

import (
	"context"
	"net/url"
)

func (s *PolymarketService) GetMarket(ctx context.Context, polyID string) (*PolyMarket, error) {
	var out PolyMarket
	req := &request{method: "GET", path: "/api/v1/poly/{id}/market", pathP: map[string]string{"id": polyID}}
	if err := s.c.do(ctx, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *PolymarketService) GetOrderbook(ctx context.Context, polyID string, opts *OrderbookOptions) (*PolyOrderbook, error) {
	q := url.Values{}
	opts.apply(q)
	var out PolyOrderbook
	req := &request{method: "GET", path: "/api/v1/poly/{id}/orderbook", pathP: map[string]string{"id": polyID}, query: q}
	if err := s.c.do(ctx, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *PolymarketService) GetTradeHistory(ctx context.Context, polyID string, opts *TradeHistoryOptions) (*PolyTradeHistoryPage, error) {
	q := url.Values{}
	opts.apply(q)
	var out PolyTradeHistoryPage
	req := &request{method: "GET", path: "/api/v1/poly/{id}/tradehistory", pathP: map[string]string{"id": polyID}, query: q}
	if err := s.c.do(ctx, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *PolymarketService) GetPrices(ctx context.Context, polyID string, opts *PriceOptions) (*PolyPriceSeries, error) {
	q := url.Values{}
	opts.apply(q)
	var out PolyPriceSeries
	req := &request{method: "GET", path: "/api/v1/poly/{id}/prices", pathP: map[string]string{"id": polyID}, query: q}
	if err := s.c.do(ctx, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *PolymarketService) GetTopOfBook(ctx context.Context, polyID string) (*TopOfBookPoly, error) {
	var out TopOfBookPoly
	req := &request{method: "GET", path: "/api/v1/poly/{id}/top_of_book", pathP: map[string]string{"id": polyID}}
	if err := s.c.do(ctx, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *PolymarketService) GetRawDeltas(ctx context.Context, polyID string, opts *DeltaOptions) ([]RawDeltaPoly, error) {
	q := url.Values{}
	opts.apply(q)
	var out []RawDeltaPoly
	req := &request{method: "GET", path: "/api/v1/poly/{id}/raw_deltas", pathP: map[string]string{"id": polyID}, query: q}
	if err := s.c.do(ctx, req, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *PolymarketService) ListMarkets(ctx context.Context, opts *ListMarketsOptions) (*PolyMarketsPage, error) {
	q := url.Values{}
	opts.apply(q)
	var out PolyMarketsPage
	req := &request{method: "GET", path: "/api/v1/poly/markets", query: q}
	if err := s.c.do(ctx, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *PolymarketService) ListMarketsByCategory(ctx context.Context, category string, opts *ListMarketsOptions) (*PolyMarketsPage, error) {
	q := url.Values{}
	opts.apply(q)
	var out PolyMarketsPage
	req := &request{
		method: "GET",
		path:   "/api/v1/poly/markets/category/{cat}",
		pathP:  map[string]string{"cat": category},
		query:  q,
	}
	if err := s.c.do(ctx, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
