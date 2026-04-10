package delphi

type LimitlessMarket struct {
	MarketID  string  `json:"market_id"`
	Title     string  `json:"title"`
	Status    string  `json:"status,omitempty"`
	YesPrice  float64 `json:"yes_price,omitempty"`
	NoPrice   float64 `json:"no_price,omitempty"`
	Volume    float64 `json:"volume,omitempty"`
	Liquidity float64 `json:"liquidity,omitempty"`
}

type LimitlessOrderbook struct {
	MarketID  string           `json:"market_id"`
	Timestamp string           `json:"timestamp"`
	Bids      []PolyPriceLevel `json:"bids"`
	Asks      []PolyPriceLevel `json:"asks"`
}

type LimitlessTrade struct {
	TradeID   string  `json:"trade_id"`
	Timestamp string  `json:"timestamp"`
	Price     float64 `json:"price"`
	Size      float64 `json:"size"`
}

type LimitlessTradeHistoryPage struct {
	Trades []LimitlessTrade `json:"trades"`
	PageInfo
}

type LimitlessPricePoint struct {
	Timestamp string  `json:"timestamp"`
	Price     float64 `json:"price"`
}

type LimitlessPriceSeries struct {
	MarketID string                `json:"market_id"`
	Points   []LimitlessPricePoint `json:"points"`
}

type LimitlessTopOfBook struct {
	MarketID  string           `json:"market_id"`
	Timestamp string           `json:"timestamp"`
	Bids      []PolyPriceLevel `json:"bids"`
	Asks      []PolyPriceLevel `json:"asks"`
}

type LimitlessMarketsPage struct {
	Markets []LimitlessMarket `json:"markets"`
	PageInfo
}
