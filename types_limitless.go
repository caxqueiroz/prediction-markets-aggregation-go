package delphi

// LimitlessMarket is a Limitless market from the list endpoint.
type LimitlessMarket struct {
	LimitlessID string `json:"limitless_id"`
	Title       string `json:"title"`
	Rules       any    `json:"rules,omitempty"`
	Closed      bool   `json:"closed,omitempty"`
	Category    string `json:"category,omitempty"`
}

// LimitlessOrderbookSnapshot is a single Limitless orderbook snapshot.
type LimitlessOrderbookSnapshot struct {
	TokenID    string    `json:"token_id,omitempty"`
	BidSide    []float64 `json:"bid_side"`
	AskSide    []float64 `json:"ask_side"`
	MarketID   string    `json:"market_id,omitempty"`
	LastUpdate string    `json:"last_update,omitempty"`
}

// LimitlessTrade is a single Limitless trade record.
type LimitlessTrade struct {
	YesPrice  float64 `json:"yes_price"`
	NoPrice   float64 `json:"no_price"`
	Count     int     `json:"count"`
	TakerSide string  `json:"taker_side"`
	Timestamp string  `json:"timestamp"`
}

// LimitlessPricePoint is a single Limitless price sample.
type LimitlessPricePoint struct {
	Price        float64 `json:"price"`
	YesBid       float64 `json:"yes_bid"`
	YesAsk       float64 `json:"yes_ask"`
	Volume       float64 `json:"volume"`
	OpenInterest float64 `json:"open_interest"`
	Timestamp    string  `json:"timestamp"`
}

// LimitlessMarketsPage is the paginated list of Limitless markets.
type LimitlessMarketsPage struct {
	Markets []LimitlessMarket `json:"markets"`
	Count   int               `json:"count"`
	Limit   int               `json:"limit"`
	Offset  int               `json:"offset"`
}
