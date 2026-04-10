package delphi

import "time"

// Timestamp wraps time.Time for JSON fields that may be RFC3339 or unix seconds.
// All Delphi API timestamps observed are RFC3339 strings; we keep this type for clarity.
type Timestamp struct {
	time.Time
}

// Side is the side of an order or quote.
type Side string

const (
	SideYes Side = "YES"
	SideNo  Side = "NO"
)

// PriceLevel represents a single bid or ask level (price in cents, size in shares).
type PriceLevel struct {
	Price float64 `json:"price"`
	Size  float64 `json:"size"`
}
