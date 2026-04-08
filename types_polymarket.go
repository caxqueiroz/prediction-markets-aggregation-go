package delphi

// PolyMarket is a Polymarket market summary.
type PolyMarket struct {
	MarketID    string  `json:"market_id"`
	ConditionID string  `json:"condition_id,omitempty"`
	Title       string  `json:"title"`
	Status      string  `json:"status,omitempty"`
	Category    string  `json:"category,omitempty"`
	YesBid      float64 `json:"yes_bid,omitempty"`
	YesAsk      float64 `json:"yes_ask,omitempty"`
	LastPrice   float64 `json:"last_price,omitempty"`
	Volume      float64 `json:"volume,omitempty"`
	Liquidity   float64 `json:"liquidity,omitempty"`
}

// PolyPriceLevel uses sub-cent precision.
type PolyPriceLevel struct {
	Price float64 `json:"price"`
	Size  float64 `json:"size"`
}

// PolyOrderbook is a Polymarket orderbook snapshot.
type PolyOrderbook struct {
	MarketID  string           `json:"market_id"`
	Timestamp string           `json:"timestamp"`
	Bids      []PolyPriceLevel `json:"bids"`
	Asks      []PolyPriceLevel `json:"asks"`
}

// TopOfBookPoly is the top 5 bid/ask levels for a Polymarket market.
type TopOfBookPoly struct {
	MarketID  string           `json:"market_id"`
	Timestamp string           `json:"timestamp"`
	Bids      []PolyPriceLevel `json:"bids"`
	Asks      []PolyPriceLevel `json:"asks"`
}

// PolyTrade is a Polymarket trade record.
type PolyTrade struct {
	TradeID   string  `json:"trade_id"`
	Timestamp string  `json:"timestamp"`
	Price     float64 `json:"price"`
	Size      float64 `json:"size"`
	Side      Side    `json:"side,omitempty"`
}

// PolyTradeHistoryPage is a page of Polymarket trades.
type PolyTradeHistoryPage struct {
	Trades []PolyTrade `json:"trades"`
	PageInfo
}

// PolyPricePoint is a single price-history sample.
type PolyPricePoint struct {
	Timestamp string  `json:"timestamp"`
	Price     float64 `json:"price"`
}

// PolyPriceSeries is a Polymarket price-history series.
type PolyPriceSeries struct {
	MarketID string           `json:"market_id"`
	Points   []PolyPricePoint `json:"points"`
}

// RawDeltaPoly is a raw orderbook delta.
type RawDeltaPoly struct {
	Timestamp string  `json:"timestamp"`
	Side      Side    `json:"side"`
	Price     float64 `json:"price"`
	SizeDelta float64 `json:"size_delta"`
}

// PolyMarketsPage is a paginated list of Polymarket markets.
type PolyMarketsPage struct {
	Markets []PolyMarket `json:"markets"`
	PageInfo
}
