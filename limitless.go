package delphi

import (
	"context"
	"net/url"
)

func (s *LimitlessService) GetMarket(ctx context.Context, id string) (*LimitlessMarket, error) {
	var out LimitlessMarket
	req := &request{method: "GET", path: "/api/v1/limitless/{id}/market", pathP: map[string]string{"id": id}}
	if err := s.c.do(ctx, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *LimitlessService) GetOrderbook(ctx context.Context, id string, opts *OrderbookOptions) (*LimitlessOrderbook, error) {
	q := url.Values{}
	opts.apply(q)
	var out LimitlessOrderbook
	req := &request{method: "GET", path: "/api/v1/limitless/{id}/orderbook", pathP: map[string]string{"id": id}, query: q}
	if err := s.c.do(ctx, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *LimitlessService) GetExchangePrices(ctx context.Context, id string, opts *PriceOptions) (*LimitlessPriceSeries, error) {
	q := url.Values{}
	opts.apply(q)
	var out LimitlessPriceSeries
	req := &request{method: "GET", path: "/api/v1/limitless/{id}/exchange_prices", pathP: map[string]string{"id": id}, query: q}
	if err := s.c.do(ctx, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *LimitlessService) GetTradeHistory(ctx context.Context, id string, opts *TradeHistoryOptions) (*LimitlessTradeHistoryPage, error) {
	q := url.Values{}
	opts.apply(q)
	var out LimitlessTradeHistoryPage
	req := &request{method: "GET", path: "/api/v1/limitless/{id}/tradehistory", pathP: map[string]string{"id": id}, query: q}
	if err := s.c.do(ctx, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *LimitlessService) GetTopOfBook(ctx context.Context, id string) (*LimitlessTopOfBook, error) {
	var out LimitlessTopOfBook
	req := &request{method: "GET", path: "/api/v1/limitless/{id}/top_of_book", pathP: map[string]string{"id": id}}
	if err := s.c.do(ctx, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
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
