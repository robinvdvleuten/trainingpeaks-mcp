package api

import (
	"context"
	"fmt"
	"math"
	"strings"
)

// performanceDataItem represents a single performance data point from the API.
type performanceDataItem struct {
	WorkoutDay string      `json:"workoutDay"`
	CTL        interface{} `json:"ctl,omitempty"`
	ATL        interface{} `json:"atl,omitempty"`
	TSB        interface{} `json:"tsb,omitempty"`
	TSSActual  *float64    `json:"tssActual,omitempty"`
}

// PerformanceService handles performance metrics (CTL/ATL/TSB) API operations.
type PerformanceService struct {
	client *httpClient
	user   *UserService
}

// newPerformanceService creates a new PerformanceService.
func newPerformanceService(client *httpClient, user *UserService) *PerformanceService {
	return &PerformanceService{client: client, user: user}
}

// GetData retrieves performance metrics for a date range.
// POST /fitness/v1/athletes/{athleteId}/reporting/performancedata/{startDate}/{endDate}
func (s *PerformanceService) GetData(ctx context.Context, startDate, endDate string) ([]FitnessMetrics, error) {
	athleteID, err := s.user.GetAthleteID(ctx)
	if err != nil {
		return nil, err
	}

	endpoint := fmt.Sprintf("/fitness/v1/athletes/%d/reporting/performancedata/%s/%s", athleteID, startDate, endDate)
	body := map[string]interface{}{
		"types": []string{"ctl", "atl", "tsb", "tss"},
	}

	// The API may return array directly or wrapped in { data: [] }
	var rawResp interface{}
	if err := s.client.do(ctx, "POST", endpoint, body, &rawResp); err != nil {
		return nil, err
	}

	var items []performanceDataItem
	switch v := rawResp.(type) {
	case []interface{}:
		items = parsePerformanceDataItems(v)
	case map[string]interface{}:
		if data, ok := v["data"].([]interface{}); ok {
			items = parsePerformanceDataItems(data)
		}
	}

	var metrics []FitnessMetrics
	for _, item := range items {
		date := item.WorkoutDay
		if idx := strings.Index(date, "T"); idx > 0 {
			date = date[:idx]
		}

		metrics = append(metrics, FitnessMetrics{
			Date:     date,
			CTL:      parseMetricValue(item.CTL),
			ATL:      parseMetricValue(item.ATL),
			TSB:      parseMetricValue(item.TSB),
			DailyTSS: item.TSSActual,
		})
	}

	return metrics, nil
}

func parsePerformanceDataItems(data []interface{}) []performanceDataItem {
	var items []performanceDataItem
	for _, d := range data {
		if m, ok := d.(map[string]interface{}); ok {
			item := performanceDataItem{}
			if v, ok := m["workoutDay"].(string); ok {
				item.WorkoutDay = v
			}
			item.CTL = m["ctl"]
			item.ATL = m["atl"]
			item.TSB = m["tsb"]
			if v, ok := m["tssActual"].(float64); ok {
				item.TSSActual = &v
			}
			items = append(items, item)
		}
	}
	return items
}

func parseMetricValue(val interface{}) float64 {
	if val == nil {
		return 0
	}
	var f float64
	switch v := val.(type) {
	case float64:
		f = v
	case int:
		f = float64(v)
	case string:
		if v == "NaN" || v == "" {
			return 0
		}
		fmt.Sscanf(v, "%f", &f)
	default:
		return 0
	}
	// Handle NaN values
	if math.IsNaN(f) {
		return 0
	}
	return f
}
