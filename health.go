package delphi

import "context"

// HealthService accesses the unauthenticated /health endpoint.
//
// Note: HealthService is declared in client.go.

// HealthResponse is returned by Check.
type HealthResponse struct {
	Status  string `json:"status"`
	Version string `json:"version,omitempty"`
}

// Check returns the API health status. Does not require authentication.
func (s *HealthService) Check(ctx context.Context) (*HealthResponse, error) {
	var out HealthResponse
	if err := s.c.do(ctx, &request{method: "GET", path: "/health"}, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
