package api

import (
	"context"
	"fmt"
	"math"
	"strings"
)

// PerformanceService handles performance metrics (CTL/ATL/TSB).
type PerformanceService struct {
	client *httpClient
}

// GetData retrieves performance metrics for a date range.
// POST /fitness/v1/athletes/{athleteId}/reporting/performancedata/{startDate}/{endDate}
func (s *PerformanceService) GetData(ctx context.Context, athleteID int, startDate, endDate string) ([]FitnessMetrics, error) {
	endpoint := fmt.Sprintf("/fitness/v1/athletes/%d/reporting/performancedata/%s/%s", athleteID, startDate, endDate)
	body := map[string][]string{"types": {"ctl", "atl", "tsb", "tss"}}

	var raw any
	if err := s.client.do(ctx, "POST", endpoint, body, &raw); err != nil {
		return nil, err
	}

	// API may return array or {data: []}
	var items []map[string]any
	switch v := raw.(type) {
	case []any:
		for _, item := range v {
			if m, ok := item.(map[string]any); ok {
				items = append(items, m)
			}
		}
	case map[string]any:
		if data, ok := v["data"].([]any); ok {
			for _, item := range data {
				if m, ok := item.(map[string]any); ok {
					items = append(items, m)
				}
			}
		}
	}

	metrics := make([]FitnessMetrics, 0, len(items))
	for _, item := range items {
		date, _ := item["workoutDay"].(string)
		if idx := strings.Index(date, "T"); idx > 0 {
			date = date[:idx]
		}

		var dailyTSS *float64
		if v, ok := item["tssActual"].(float64); ok {
			dailyTSS = &v
		}

		metrics = append(metrics, FitnessMetrics{
			Date:     date,
			CTL:      parseFloat(item["ctl"]),
			ATL:      parseFloat(item["atl"]),
			TSB:      parseFloat(item["tsb"]),
			DailyTSS: dailyTSS,
		})
	}

	return metrics, nil
}

func parseFloat(v any) float64 {
	switch val := v.(type) {
	case float64:
		if math.IsNaN(val) {
			return 0
		}
		return val
	case int:
		return float64(val)
	case string:
		if val == "" || val == "NaN" {
			return 0
		}
		var f float64
		fmt.Sscanf(val, "%f", &f)
		return f
	default:
		return 0
	}
}
