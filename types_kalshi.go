package delphi

// KLSIMarket is a Kalshi market summary.
type KLSIMarket struct {
	MarketID     string `json:"market_id"`
	Ticker       string `json:"ticker,omitempty"`
	Title        string `json:"title"`
	Status       string `json:"status,omitempty"`
	Category     string `json:"category,omitempty"`
	OpenTime     string `json:"open_time,omitempty"`
	CloseTime    string `json:"close_time,omitempty"`
	YesBid       int64  `json:"yes_bid,omitempty"`
	YesAsk       int64  `json:"yes_ask,omitempty"`
	LastPrice    int64  `json:"last_price,omitempty"`
	Volume       int64  `json:"volume,omitempty"`
	OpenInterest int64  `json:"open_interest,omitempty"`
}

// KLSIEvent groups Kalshi markets under one event.
type KLSIEvent struct {
	EventID string       `json:"event_id"`
	Title   string       `json:"title"`
	Markets []KLSIMarket `json:"markets,omitempty"`
}

// OrderbookSnapshot is a full-depth orderbook at a point in time.
type OrderbookSnapshot struct {
	MarketID  string       `json:"market_id"`
	Timestamp string       `json:"timestamp"`
	Bids      []PriceLevel `json:"bids"`
	Asks      []PriceLevel `json:"asks"`
}

// TopOfBookKLSI is the top 5 bid/ask levels.
type TopOfBookKLSI struct {
	MarketID  string       `json:"market_id"`
	Timestamp string       `json:"timestamp"`
	Bids      []PriceLevel `json:"bids"`
	Asks      []PriceLevel `json:"asks"`
}

// TradeKLSI is a single trade record.
type TradeKLSI struct {
	TradeID   string `json:"trade_id"`
	Timestamp string `json:"timestamp"`
	Price     int64  `json:"price"`
	Size      int64  `json:"size"`
	Side      Side   `json:"side,omitempty"`
}

// TradeHistoryPage is a page of trades.
type TradeHistoryPage struct {
	Trades []TradeKLSI `json:"trades"`
	PageInfo
}

// PricePoint is a single price-history sample.
type PricePoint struct {
	Timestamp string `json:"timestamp"`
	Price     int64  `json:"price"`
}

// PriceSeries is a price-history series.
type PriceSeries struct {
	MarketID string       `json:"market_id"`
	Points   []PricePoint `json:"points"`
}

// RawDeltaKLSI is a tick-by-tick orderbook change.
type RawDeltaKLSI struct {
	Timestamp string `json:"timestamp"`
	Side      Side   `json:"side"`
	Price     int64  `json:"price"`
	SizeDelta int64  `json:"size_delta"`
}

// KLSIMarketsPage is a paginated list of Kalshi markets.
type KLSIMarketsPage struct {
	Markets []KLSIMarket `json:"markets"`
	PageInfo
}

// OrderbookAnalytics is the pre-computed metrics payload.
type OrderbookAnalytics struct {
	MarketID         string  `json:"market_id"`
	Timestamp        string  `json:"timestamp"`
	BidAskSpread     int64   `json:"bid_ask_spread"`
	MidPrice         float64 `json:"mid_price"`
	WeightedMidPrice float64 `json:"weighted_mid_price,omitempty"`
}

// BestQuotePoint is a single point in a best-quote time series.
type BestQuotePoint struct {
	Timestamp string `json:"timestamp"`
	BestBid   int64  `json:"best_bid"`
	BestAsk   int64  `json:"best_ask"`
}

// BestQuotesSeries is a time series of best bid/ask quotes.
type BestQuotesSeries struct {
	MarketID string           `json:"market_id"`
	Points   []BestQuotePoint `json:"points"`
}
