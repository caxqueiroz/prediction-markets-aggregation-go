package delphi

import "context"

// TestKey is the response from CreateTestKey.
type TestKey struct {
	APIKey    string `json:"api_key"`
	ExpiresAt string `json:"expires_at"`
	RateLimit int    `json:"rate_limit"`
}

// CreateTestKey requests a temporary test API key (valid 10 minutes, 60 rpm).
func (s *AuthService) CreateTestKey(ctx context.Context) (*TestKey, error) {
	var out TestKey
	req := &request{
		method: "POST",
		path:   "/api/v1/test-key",
		body:   struct{}{},
	}
	if err := s.c.do(ctx, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
