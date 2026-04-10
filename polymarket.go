package delphi

import (
	"context"
	"net/url"
)

func (s *PolymarketService) GetMarket(ctx context.Context, polyID string) (*PolyMarket, error) {
	var out PolyMarket
	req := &request{method: "GET", path: "/api/v1/poly/{poly_id}/market", pathP: map[string]string{"poly_id": polyID}}
	if err := s.c.do(ctx, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *PolymarketService) GetOrderbook(ctx context.Context, polyID string, opts *OrderbookOptions) ([]PolyOrderbookSnapshot, error) {
	q := url.Values{}
	opts.apply(q)
	var out []PolyOrderbookSnapshot
	req := &request{method: "GET", path: "/api/v1/poly/{poly_id}/orderbook", pathP: map[string]string{"poly_id": polyID}, query: q}
	if err := s.c.do(ctx, req, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *PolymarketService) GetTradeHistory(ctx context.Context, polyID string, opts *TradeHistoryOptions) ([]PolyTrade, error) {
	q := url.Values{}
	opts.apply(q)
	var out []PolyTrade
	req := &request{method: "GET", path: "/api/v1/poly/{poly_id}/tradehistory", pathP: map[string]string{"poly_id": polyID}, query: q}
	if err := s.c.do(ctx, req, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *PolymarketService) GetPrices(ctx context.Context, polyID string, opts *PriceOptions) ([]PolyPricePoint, error) {
	q := url.Values{}
	opts.apply(q)
	var out []PolyPricePoint
	req := &request{method: "GET", path: "/api/v1/poly/{poly_id}/prices", pathP: map[string]string{"poly_id": polyID}, query: q}
	if err := s.c.do(ctx, req, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *PolymarketService) GetTopOfBook(ctx context.Context, polyID string) ([]PolyOrderbookSnapshot, error) {
	var out []PolyOrderbookSnapshot
	req := &request{method: "GET", path: "/api/v1/poly/{poly_id}/top_of_book", pathP: map[string]string{"poly_id": polyID}}
	if err := s.c.do(ctx, req, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *PolymarketService) GetRawDeltas(ctx context.Context, polyID string, opts *DeltaOptions) ([]PolyTrade, error) {
	q := url.Values{}
	opts.apply(q)
	var out []PolyTrade
	req := &request{method: "GET", path: "/api/v1/poly/{poly_id}/raw_deltas", pathP: map[string]string{"poly_id": polyID}, query: q}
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
