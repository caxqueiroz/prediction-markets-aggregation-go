package delphi

import "context"

// ClusterMarket is a single market within a cross-exchange cluster.
type ClusterMarket struct {
	Exchange string `json:"exchange"`
	MarketID string `json:"market_id"`
	Title    string `json:"title,omitempty"`
}

// ClusterResponse is the standard cross-exchange cluster payload.
type ClusterResponse struct {
	ClusterID string          `json:"cluster_id"`
	Title     string          `json:"title,omitempty"`
	Members   []ClusterMarket `json:"members,omitempty"`
	Siamese   []ClusterMarket `json:"siamese,omitempty"`
}

// DelphiMarketsResponse lists matched markets across exchanges for a delphi id.
type DelphiMarketsResponse struct {
	Markets []ClusterMarket `json:"markets"`
}

// GetCluster returns cluster metadata for the given delphi id.
func (s *DelphiService) GetCluster(ctx context.Context, delphiID string) (*ClusterResponse, error) {
	var out ClusterResponse
	req := &request{
		method: "GET",
		path:   "/api/v1/delphi/{delphi_id}/cluster",
		pathP:  map[string]string{"delphi_id": delphiID},
	}
	if err := s.c.do(ctx, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetMarkets returns matched markets across exchanges for the given delphi id.
func (s *DelphiService) GetMarkets(ctx context.Context, delphiID string) (*DelphiMarketsResponse, error) {
	var out DelphiMarketsResponse
	req := &request{
		method: "GET",
		path:   "/api/v1/delphi/{delphi_id}/markets",
		pathP:  map[string]string{"delphi_id": delphiID},
	}
	if err := s.c.do(ctx, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
