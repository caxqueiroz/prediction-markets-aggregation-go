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
	for _, e := range events.Results {
		fmt.Printf("  [%s] %s (%s)\n", e.ID, e.Title, e.Exchange)
	}

	// Autocomplete suggestions.
	suggestions, err := c.Search.Suggest(ctx, "btc")
	if err != nil {
		log.Fatalf("suggest: %v", err)
	}
	fmt.Printf("  suggestions: %v\n\n", suggestions.Suggestions)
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
		fmt.Printf("  %s — %s (volume: %d)\n", m.Ticker, m.Title, m.Volume)
	}

	if len(markets.Markets) == 0 {
		fmt.Println("  no markets found")
		return
	}

	id := markets.Markets[0].Ticker

	// Get orderbook with depth limit.
	book, err := c.Kalshi.GetOrderbook(ctx, id, &delphi.OrderbookOptions{Depth: 5})
	if err != nil {
		log.Fatalf("kalshi orderbook: %v", err)
	}
	fmt.Printf("  orderbook: %d bids, %d asks\n", len(book.Bids), len(book.Asks))

	// Get recent trade history.
	trades, err := c.Kalshi.GetTradeHistory(ctx, id, &delphi.TradeHistoryOptions{Limit: 10})
	if err != nil {
		log.Fatalf("kalshi trades: %v", err)
	}
	fmt.Printf("  recent trades: %d\n\n", len(trades.Trades))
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
		fmt.Printf("  %s — bid: %.2f, ask: %.2f\n", m.Title, m.YesBid, m.YesAsk)
	}

	if len(markets.Markets) == 0 {
		fmt.Println("  no markets found")
		return
	}

	id := markets.Markets[0].MarketID

	// Get price series.
	prices, err := c.Polymarket.GetPrices(ctx, id, &delphi.PriceOptions{Resolution: "1h"})
	if err != nil {
		log.Fatalf("polymarket prices: %v", err)
	}
	fmt.Printf("  price points: %d\n\n", len(prices.Points))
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
		fmt.Printf("  %s — yes: %.2f, volume: %.0f\n", m.Title, m.YesPrice, m.Volume)
	}

	if len(markets.Markets) == 0 {
		fmt.Println("  no markets found")
		return
	}

	id := markets.Markets[0].MarketID

	// Get single market detail.
	mkt, err := c.Limitless.GetMarket(ctx, id)
	if err != nil {
		log.Fatalf("limitless market: %v", err)
	}
	fmt.Printf("  market: %s (status: %s, liquidity: %.0f)\n", mkt.Title, mkt.Status, mkt.Liquidity)

	// Get orderbook.
	book, err := c.Limitless.GetOrderbook(ctx, id, &delphi.OrderbookOptions{Depth: 5})
	if err != nil {
		log.Fatalf("limitless orderbook: %v", err)
	}
	fmt.Printf("  orderbook: %d bids, %d asks\n", len(book.Bids), len(book.Asks))

	// Get top of book.
	top, err := c.Limitless.GetTopOfBook(ctx, id)
	if err != nil {
		log.Fatalf("limitless top of book: %d bids, %d asks\n", len(top.Bids), len(top.Asks))
	}
	fmt.Printf("  top of book: %d bids, %d asks\n", len(top.Bids), len(top.Asks))

	// Get exchange prices.
	prices, err := c.Limitless.GetExchangePrices(ctx, id, &delphi.PriceOptions{Resolution: "1h"})
	if err != nil {
		log.Fatalf("limitless prices: %v", err)
	}
	fmt.Printf("  price points: %d\n", len(prices.Points))

	// Get trade history.
	trades, err := c.Limitless.GetTradeHistory(ctx, id, &delphi.TradeHistoryOptions{Limit: 10})
	if err != nil {
		log.Fatalf("limitless trades: %v", err)
	}
	fmt.Printf("  recent trades: %d\n", len(trades.Trades))
}
