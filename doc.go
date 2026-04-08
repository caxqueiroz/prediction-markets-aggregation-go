// Package delphi is a Go client for the Delphi Terminal API
// (https://api.delphiterminal.co), an aggregator of prediction-market
// data across Kalshi, Polymarket, Limitless, Predict.fun, Opinion Labs,
// Gemini, Manifold, ForecastEx, and PredictIt.
//
// Quickstart:
//
//	c := delphi.NewClient(os.Getenv("DELPHI_API_KEY"))
//	mkt, err := c.Kalshi.GetMarket(ctx, "KXPRES-24-DJT")
package delphi
