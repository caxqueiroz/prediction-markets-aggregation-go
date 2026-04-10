package delphi

// PolyMarket is a Polymarket market from the list endpoint.
type PolyMarket struct {
	PolyID      string `json:"poly_id"`
	Title       string `json:"title"`
	Description string `json:"description,omitempty"`
	ConditionID string `json:"condition_id,omitempty"`
	Rules       any    `json:"rules,omitempty"`
	EndDate     string `json:"end_date,omitempty"`
	Closed      bool   `json:"closed,omitempty"`
	Category    string `json:"category,omitempty"`
}

// PolyOrderbookSnapshot is a single Polymarket orderbook snapshot.
// BidSide and AskSide are arrays of 1001 values ($0.000-$1.000 in $0.001 increments).
type PolyOrderbookSnapshot struct {
	TokenID      string    `json:"token_id"`
	Outcome      string    `json:"outcome"`
	BidSide      []float64 `json:"bid_side"`
	AskSide      []float64 `json:"ask_side"`
	SnapshotTime string    `json:"snapshot_time"`
	MarketID     string    `json:"market_id"`
}

// PolyTrade is a Polymarket trade record.
type PolyTrade struct {
	Price     float64 `json:"price"`
	Size      float64 `json:"size"`
	TokenID   string  `json:"token_id"`
	Outcome   string  `json:"outcome"`
	Side      string  `json:"side"`
	Timestamp string  `json:"timestamp"`
}

// PolyPricePoint is a single Polymarket price sample.
type PolyPricePoint struct {
	Exchange    string  `json:"exchange"`
	ConditionID string  `json:"condition_id"`
	TokenID     string  `json:"token_id"`
	Outcome     string  `json:"outcome"`
	Price       float64 `json:"price"`
	Timestamp   string  `json:"timestamp"`
}

// PolyMarketsPage is the paginated list of Polymarket markets.
type PolyMarketsPage struct {
	Markets []PolyMarket `json:"markets"`
	Count   int          `json:"count"`
	Limit   int          `json:"limit"`
	Offset  int          `json:"offset"`
}
