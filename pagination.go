package delphi

import (
	"net/url"
	"strconv"
)

// PageOptions are common pagination parameters supported by list endpoints.
// Endpoints differ in which fields they honor; unset fields are not sent.
type PageOptions struct {
	Limit  int    // page size
	Cursor string // opaque cursor token
	Offset int    // alternative to cursor on some endpoints
}

func (p *PageOptions) apply(q url.Values) {
	if p == nil {
		return
	}
	if p.Limit > 0 {
		q.Set("limit", strconv.Itoa(p.Limit))
	}
	if p.Cursor != "" {
		q.Set("cursor", p.Cursor)
	}
	if p.Offset > 0 {
		q.Set("offset", strconv.Itoa(p.Offset))
	}
}

// PageInfo is embedded in *Page response types when the API returns a next cursor.
type PageInfo struct {
	NextCursor string `json:"next_cursor,omitempty"`
}
