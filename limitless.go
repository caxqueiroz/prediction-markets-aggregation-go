package delphi

import (
	"context"
	"net/url"
)

func (s *LimitlessService) GetMarket(ctx context.Context, id string) (*LimitlessMarket, error) {
	var out LimitlessMarket
	req := &request{method: "GET", path: "/api/v1/limitless/{market_id}/market", pathP: map[string]string{"market_id": id}}
	if err := s.c.do(ctx, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *LimitlessService) GetOrderbook(ctx context.Context, id string, opts *OrderbookOptions) ([]LimitlessOrderbookSnapshot, error) {
	q := url.Values{}
	opts.apply(q)
	var out []LimitlessOrderbookSnapshot
	req := &request{method: "GET", path: "/api/v1/limitless/{market_id}/orderbook", pathP: map[string]string{"market_id": id}, query: q}
	if err := s.c.do(ctx, req, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *LimitlessService) GetExchangePrices(ctx context.Context, id string, opts *PriceOptions) ([]LimitlessPricePoint, error) {
	q := url.Values{}
	opts.apply(q)
	var out []LimitlessPricePoint
	req := &request{method: "GET", path: "/api/v1/limitless/{market_id}/exchange_prices", pathP: map[string]string{"market_id": id}, query: q}
	if err := s.c.do(ctx, req, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *LimitlessService) GetTradeHistory(ctx context.Context, id string, opts *TradeHistoryOptions) ([]LimitlessTrade, error) {
	q := url.Values{}
	opts.apply(q)
	var out []LimitlessTrade
	req := &request{method: "GET", path: "/api/v1/limitless/{market_id}/tradehistory", pathP: map[string]string{"market_id": id}, query: q}
	if err := s.c.do(ctx, req, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *LimitlessService) GetTopOfBook(ctx context.Context, id string) ([]LimitlessOrderbookSnapshot, error) {
	var out []LimitlessOrderbookSnapshot
	req := &request{method: "GET", path: "/api/v1/limitless/{market_id}/top_of_book", pathP: map[string]string{"market_id": id}}
	if err := s.c.do(ctx, req, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *LimitlessService) ListMarkets(ctx context.Context, opts *ListMarketsOptions) (*LimitlessMarketsPage, error) {
	q := url.Values{}
	opts.apply(q)
	var out LimitlessMarketsPage
	req := &request{method: "GET", path: "/api/v1/limitless/markets", query: q}
	if err := s.c.do(ctx, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
