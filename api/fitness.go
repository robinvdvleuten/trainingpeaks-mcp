package api

import (
	"context"
	"fmt"
	"math"
	"strings"
	"time"
)

// fitnessDataItem represents a single fitness data point from the API.
type fitnessDataItem struct {
	WorkoutDay string      `json:"workoutDay"`
	CTL        interface{} `json:"ctl,omitempty"`
	ATL        interface{} `json:"atl,omitempty"`
	TSB        interface{} `json:"tsb,omitempty"`
	TSSActual  *float64    `json:"tssActual,omitempty"`
}

// FitnessService handles fitness metrics (CTL/ATL/TSB) API operations.
type FitnessService struct {
	client *httpClient
	user   *UserService
}

// newFitnessService creates a new FitnessService.
func newFitnessService(client *httpClient, user *UserService) *FitnessService {
	return &FitnessService{client: client, user: user}
}

// GetData retrieves fitness metrics for a date range.
func (s *FitnessService) GetData(ctx context.Context, startDate, endDate string) ([]FitnessMetrics, error) {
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

	var items []fitnessDataItem
	switch v := rawResp.(type) {
	case []interface{}:
		items = parsefitnessDataItems(v)
	case map[string]interface{}:
		if data, ok := v["data"].([]interface{}); ok {
			items = parsefitnessDataItems(data)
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

// GetCurrent retrieves the current day's fitness metrics.
func (s *FitnessService) GetCurrent(ctx context.Context) (*FitnessMetrics, error) {
	today := time.Now().Format("2006-01-02")
	data, err := s.GetData(ctx, today, today)
	if err != nil {
		return nil, err
	}

	if len(data) == 0 {
		return &FitnessMetrics{
			Date: today,
			CTL:  0,
			ATL:  0,
			TSB:  0,
		}, nil
	}

	return &data[0], nil
}

func parsefitnessDataItems(data []interface{}) []fitnessDataItem {
	var items []fitnessDataItem
	for _, d := range data {
		if m, ok := d.(map[string]interface{}); ok {
			item := fitnessDataItem{}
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
