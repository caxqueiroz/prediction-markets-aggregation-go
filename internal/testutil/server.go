// Package testutil provides test helpers for the delphi client.
package testutil

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// Route registers a single (method, path) -> JSON response.
type Route struct {
	Method string
	Path   string
	Status int    // 0 == 200
	Body   string // JSON
	Assert func(*testing.T, *http.Request)
}

// NewServer returns an httptest.Server matching incoming requests against routes.
// Unmatched requests fail the test.
func NewServer(t *testing.T, routes ...Route) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		for _, rt := range routes {
			if rt.Method == r.Method && rt.Path == r.URL.Path {
				if rt.Assert != nil {
					rt.Assert(t, r)
				}
				w.Header().Set("Content-Type", "application/json")
				if rt.Status != 0 {
					w.WriteHeader(rt.Status)
				}
				_, _ = w.Write([]byte(rt.Body))
				return
			}
		}
		t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		w.WriteHeader(http.StatusNotFound)
	}))
	t.Cleanup(srv.Close)
	return srv
}
