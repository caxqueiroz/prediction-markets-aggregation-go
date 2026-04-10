package delphi

import "context"

// Get returns cluster members and siamese-twin links for cluster id.
func (s *ClustersService) Get(ctx context.Context, clusterID string) (*ClusterResponse, error) {
	var out ClusterResponse
	req := &request{
		method: "GET",
		path:   "/api/v1/clusters/{cluster_id}",
		pathP:  map[string]string{"cluster_id": clusterID},
	}
	if err := s.c.do(ctx, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
