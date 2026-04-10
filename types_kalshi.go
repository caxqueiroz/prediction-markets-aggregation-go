package delphi

// KLSIMarket is a Kalshi market from the list endpoint.
type KLSIMarket struct {
	KlsiID    string `json:"klsi_id"`
	Title     string `json:"title"`
	CloseTime string `json:"close_time,omitempty"`
	Closed    bool   `json:"closed,omitempty"`
	Rules     any    `json:"rules,omitempty"`
	Category  string `json:"category,omitempty"`
	EventID   string `json:"event_id,omitempty"`
}

// KLSIMarketDetail is a single market detail response.
type KLSIMarketDetail struct {
	KlsiID      string `json:"klsi_id"`
	Title       string `json:"title"`
	Description string `json:"description,omitempty"`
	CloseTime   string `json:"close_time,omitempty"`
	Closed      bool   `json:"closed,omitempty"`
	Rules       any    `json:"rules,omitempty"`
	Category    string `json:"category,omitempty"`
	EventID     string `json:"event_id,omitempty"`
}

// KLSIEvent groups Kalshi markets under one event.
type KLSIEvent struct {
	EventID string       `json:"event_id"`
	Title   string       `json:"title"`
	Markets []KLSIMarket `json:"markets,omitempty"`
}

// KLSIOrderbookSnapshot is a single orderbook snapshot.
// BidSide and AskSide are arrays of 101 values (indices 0-100 for $0.00-$1.00).
type KLSIOrderbookSnapshot struct {
	BidSide      []float64 `json:"bid_side"`
	AskSide      []float64 `json:"ask_side"`
	SnapshotTime string    `json:"snapshot_time"`
}

// KLSITrade is a single Kalshi trade record.
type KLSITrade struct {
	TradeID   string  `json:"trade_id"`
	Timestamp string  `json:"timestamp"`
	YesPrice  float64 `json:"yes_price"`
	NoPrice   float64 `json:"no_price"`
	Count     int     `json:"count"`
	TakerSide string  `json:"taker_side"`
}

// KLSIPricePoint is a single price-history sample.
type KLSIPricePoint struct {
	Timestamp    string  `json:"timestamp"`
	YesBid       float64 `json:"yes_bid"`
	YesAsk       float64 `json:"yes_ask"`
	NoBid        float64 `json:"no_bid"`
	NoAsk        float64 `json:"no_ask"`
	Volume       float64 `json:"volume"`
	OpenInterest float64 `json:"open_interest"`
}

// KLSITopOfBook is the top of book for a Kalshi market.
type KLSITopOfBook struct {
	BestBid       float64      `json:"best_bid"`
	BestAsk       float64      `json:"best_ask"`
	BidLevels     []PriceLevel `json:"bid_levels"`
	AskLevels     []PriceLevel `json:"ask_levels"`
	VenueMarketID string       `json:"venue_market_id,omitempty"`
	Timestamp     string       `json:"timestamp"`
}

// KLSIRawDelta is a tick-by-tick orderbook change.
type KLSIRawDelta struct {
	PriceLevel      float64 `json:"price_level"`
	SizeDelta       float64 `json:"size_delta"`
	Side            string  `json:"side"`
	ServerTimestamp string  `json:"server_timestamp"`
	IngestTimestamp string  `json:"ingest_timestamp"`
	Venue           string  `json:"venue,omitempty"`
	Exchange        string  `json:"exchange,omitempty"`
}

// KLSIMarketsPage is the paginated list of Kalshi markets.
type KLSIMarketsPage struct {
	Markets []KLSIMarket `json:"markets"`
	Count   int          `json:"count"`
	Limit   int          `json:"limit"`
	Offset  int          `json:"offset"`
}

// OrderbookAnalytics is the pre-computed metrics payload.
type OrderbookAnalytics struct {
	MarketID         string  `json:"market_id"`
	Timestamp        string  `json:"timestamp"`
	BidAskSpread     float64 `json:"bid_ask_spread"`
	MidPrice         float64 `json:"mid_price"`
	WeightedMidPrice float64 `json:"weighted_mid_price,omitempty"`
}

// BestQuotePoint is a single point in a best-quote time series.
type BestQuotePoint struct {
	Timestamp string  `json:"timestamp"`
	BestBid   float64 `json:"best_bid"`
	BestAsk   float64 `json:"best_ask"`
}

// BestQuotesSeries is a time series of best bid/ask quotes.
type BestQuotesSeries struct {
	MarketID string           `json:"market_id"`
	Points   []BestQuotePoint `json:"points"`
}

