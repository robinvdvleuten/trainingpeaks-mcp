package api

import (
	"context"
	"fmt"
)

// PerformanceService handles performance metrics (CTL/ATL/TSB).
type PerformanceService struct {
	client *httpClient
}

// GetData retrieves performance metrics for a date range.
// POST /fitness/v1/athletes/{athleteId}/reporting/performancedata/{startDate}/{endDate}
func (s *PerformanceService) GetData(ctx context.Context, athleteID int, startDate, endDate string) (*PerformanceDataResponse, error) {
	endpoint := fmt.Sprintf("/fitness/v1/athletes/%d/reporting/performancedata/%s/%s", athleteID, startDate, endDate)
	body := map[string][]string{"types": {"ctl", "atl", "tsb", "tss"}}

	var raw any
	if err := s.client.do(ctx, "POST", endpoint, body, &raw); err != nil {
		return nil, err
	}

	data := PerformanceDataResponse{}
	switch v := raw.(type) {
	case []any:
		for _, item := range v {
			if m, ok := item.(map[string]any); ok {
				data.Data = append(data.Data, m)
			}
		}
	case map[string]any:
		if items, ok := v["data"].([]any); ok {
			for _, item := range items {
				if m, ok := item.(map[string]any); ok {
					data.Data = append(data.Data, m)
				}
			}
		}
	}

	return &data, nil
}
