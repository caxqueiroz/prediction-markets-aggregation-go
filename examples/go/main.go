// Package main demonstrates usage of the Delphi Terminal prediction-markets
// aggregation client. Run with:
//
//	DELPHI_API_KEY=<your-key> go run ./examples/go
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	delphi "github.com/caxqueiroz/pre-markets-agg"
)

func main() {
	key := os.Getenv("DELPHI_API_KEY")
	if key == "" {
		log.Fatal("set DELPHI_API_KEY")
	}

	client := delphi.NewClient(key,
		delphi.WithRateLimit(5, 10),
		delphi.WithRetry(3, 500*time.Millisecond),
	)
	ctx := context.Background()

	searchExample(ctx, client)
	kalshiAllOpenMarkets(ctx, client)
	kalshiExample(ctx, client)
	polymarketExample(ctx, client)
	limitlessExample(ctx, client)
}

// searchExample shows how to search events and get autocomplete suggestions.
func searchExample(ctx context.Context, c *delphi.Client) {
	fmt.Println("=== Search ===")

	// Search events across all exchanges.
	events, err := c.Search.Events(ctx, "bitcoin", &delphi.SearchOptions{Limit: 5})
	if err != nil {
		log.Fatalf("search events: %v", err)
	}
	for _, e := range events {
		fmt.Printf("  [%s] %s (%s)\n", e.Type, e.Title, e.MarketID)
	}

	// Autocomplete suggestions.
	suggestions, err := c.Search.Suggest(ctx, "btc")
	if err != nil {
		log.Fatalf("suggest: %v", err)
	}
	fmt.Printf("  suggestions: %v\n\n", suggestions.Suggestions)
}

// kalshiAllOpenMarkets paginates through all open Kalshi markets.
func kalshiAllOpenMarkets(ctx context.Context, c *delphi.Client) {
	fmt.Println("=== Kalshi: All Open Markets ===")

	var all []delphi.KLSIMarket
	offset := 0
	pageSize := 1000

	for {
		page, err := c.Kalshi.ListMarkets(ctx, &delphi.ListMarketsOptions{
			PageOptions: delphi.PageOptions{Limit: pageSize, Offset: offset},
			Status:      "open",
		})
		if err != nil {
			log.Fatalf("kalshi list markets: %v", err)
		}

		all = append(all, page.Markets...)
		fmt.Printf("  fetched %d markets (total so far: %d / %d)\n", len(page.Markets), len(all), page.Count)

		if len(all) >= page.Count || len(page.Markets) < pageSize {
			break
		}
		offset += pageSize
	}

	for i, m := range all {
		closed := ""
		if m.Closed {
			closed = " [CLOSED]"
		}
		fmt.Printf("  %4d. %s — %s%s\n", i+1, m.KlsiID, m.Title, closed)
	}
	fmt.Printf("\n  Total open Kalshi markets: %d\n\n", len(all))
}

// kalshiExample fetches markets, orderbooks, and trade history from Kalshi.
func kalshiExample(ctx context.Context, c *delphi.Client) {
	fmt.Println("=== Kalshi ===")

	// List markets.
	markets, err := c.Kalshi.ListMarkets(ctx, &delphi.ListMarketsOptions{
		PageOptions: delphi.PageOptions{Limit: 3},
	})
	if err != nil {
		log.Fatalf("kalshi list markets: %v", err)
	}
	for _, m := range markets.Markets {
		fmt.Printf("  %s — %s\n", m.KlsiID, m.Title)
	}

	if len(markets.Markets) == 0 {
		fmt.Println("  no markets found")
		return
	}

	id := markets.Markets[0].KlsiID

	// Get orderbook snapshots.
	book, err := c.Kalshi.GetOrderbook(ctx, id, nil)
	if err != nil {
		log.Fatalf("kalshi orderbook: %v", err)
	}
	fmt.Printf("  orderbook snapshots: %d\n", len(book))

	// Get recent trade history.
	trades, err := c.Kalshi.GetTradeHistory(ctx, id, &delphi.TradeHistoryOptions{Limit: 10})
	if err != nil {
		log.Fatalf("kalshi trades: %v", err)
	}
	fmt.Printf("  recent trades: %d\n\n", len(trades))
}

// polymarketExample fetches markets and prices from Polymarket.
func polymarketExample(ctx context.Context, c *delphi.Client) {
	fmt.Println("=== Polymarket ===")

	markets, err := c.Polymarket.ListMarkets(ctx, &delphi.ListMarketsOptions{
		PageOptions: delphi.PageOptions{Limit: 3},
	})
	if err != nil {
		log.Fatalf("polymarket list: %v", err)
	}
	for _, m := range markets.Markets {
		fmt.Printf("  poly_id=%q condition_id=%q — %s\n", m.PolyID, m.ConditionID, m.Title)
	}

	if len(markets.Markets) == 0 {
		fmt.Println("  no markets found")
		return
	}

	m0 := markets.Markets[0]
	id := m0.PolyID
	if id == "" {
		id = m0.ConditionID
	}

	// Get price series.
	prices, err := c.Polymarket.GetPrices(ctx, id, nil)
	if err != nil {
		log.Fatalf("polymarket prices: %v", err)
	}
	fmt.Printf("  price points: %d\n\n", len(prices))
}

// limitlessExample fetches markets, orderbook, and top-of-book from Limitless.
func limitlessExample(ctx context.Context, c *delphi.Client) {
	fmt.Println("=== Limitless ===")

	// List markets.
	markets, err := c.Limitless.ListMarkets(ctx, &delphi.ListMarketsOptions{
		PageOptions: delphi.PageOptions{Limit: 3},
	})
	if err != nil {
		log.Fatalf("limitless list: %v", err)
	}
	for _, m := range markets.Markets {
		fmt.Printf("  %s — %s\n", m.LimitlessID, m.Title)
	}

	if len(markets.Markets) == 0 {
		fmt.Println("  no markets found")
		return
	}

	id := markets.Markets[0].LimitlessID

	// Get single market detail.
	mkt, err := c.Limitless.GetMarket(ctx, id)
	if err != nil {
		log.Fatalf("limitless market: %v", err)
	}
	fmt.Printf("  market: %s\n", mkt.Title)

	// Get orderbook snapshots.
	book, err := c.Limitless.GetOrderbook(ctx, id, nil)
	if err != nil {
		log.Fatalf("limitless orderbook: %v", err)
	}
	fmt.Printf("  orderbook snapshots: %d\n", len(book))

	// Get top of book.
	top, err := c.Limitless.GetTopOfBook(ctx, id)
	if err != nil {
		log.Fatalf("limitless top of book: %v", err)
	}
	fmt.Printf("  top of book snapshots: %d\n", len(top))

	// Get exchange prices.
	prices, err := c.Limitless.GetExchangePrices(ctx, id, nil)
	if err != nil {
		log.Fatalf("limitless prices: %v", err)
	}
	fmt.Printf("  price points: %d\n", len(prices))

	// Get trade history.
	trades, err := c.Limitless.GetTradeHistory(ctx, id, &delphi.TradeHistoryOptions{Limit: 10})
	if err != nil {
		log.Fatalf("limitless trades: %v", err)
	}
	fmt.Printf("  recent trades: %d\n", len(trades))
}
