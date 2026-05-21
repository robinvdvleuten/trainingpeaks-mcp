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
				data.Data = append(data.Data, performanceDataPoint(m))
			}
		}
	case map[string]any:
		if items, ok := v["data"].([]any); ok {
			for _, item := range items {
				if m, ok := item.(map[string]any); ok {
					data.Data = append(data.Data, performanceDataPoint(m))
				}
			}
		}
	}

	return &data, nil
}

func performanceDataPoint(fields map[string]any) PerformanceDataPoint {
	point := PerformanceDataPoint{Fields: map[string]any{}}
	if workoutDay, ok := fields["workoutDay"].(string); ok {
		point.WorkoutDay = workoutDay
	}
	point.CTL = fields["ctl"]
	point.ATL = fields["atl"]
	point.TSB = fields["tsb"]
	point.TSSActual = fields["tssActual"]

	for key, value := range fields {
		switch key {
		case "workoutDay", "ctl", "atl", "tsb", "tssActual":
			continue
		default:
			point.Fields[key] = value
		}
	}
	if len(point.Fields) == 0 {
		point.Fields = nil
	}

	return point
}
