# Go Examples

Demonstrates how to use the Delphi Terminal prediction-markets aggregation client.

## Prerequisites

- Go 1.22+
- A Delphi Terminal API key

## Run

```bash
export DELPHI_API_KEY=<your-key>
go run ./examples/go
```

## What it covers

| Section | Endpoints |
|---------|-----------|
| Search | `Events`, `Suggest` |
| Kalshi | `ListMarkets`, `GetOrderbook`, `GetTradeHistory` |
| Polymarket | `ListMarkets`, `GetPrices` |
| Limitless | `ListMarkets`, `GetMarket`, `GetOrderbook`, `GetTopOfBook`, `GetExchangePrices`, `GetTradeHistory` |
