package api

import (
	"context"
	"fmt"
)

// MetricsService handles health metrics and nutrition endpoints.
type MetricsService struct {
	client *httpClient
}

// GetConsolidatedTimedMetrics retrieves health metrics for a date range.
// GET /metrics/v3/athletes/{athleteId}/consolidatedtimedmetrics/{startDate}/{endDate}
func (s *MetricsService) GetConsolidatedTimedMetrics(ctx context.Context, athleteID int, startDate, endDate string) ([]map[string]any, error) {
	if err := validateAthleteID(athleteID); err != nil {
		return nil, err
	}
	if err := validateDateRange(startDate, endDate); err != nil {
		return nil, err
	}
	var metrics []map[string]any
	endpoint := fmt.Sprintf("/metrics/v3/athletes/%d/consolidatedtimedmetrics/%s/%s", athleteID, startDate, endDate)
	if err := s.client.do(ctx, "GET", endpoint, nil, &metrics); err != nil {
		return nil, err
	}

	return metrics, nil
}

// GetNutrition retrieves nutrition data for a date range.
// GET /fitness/v1/athletes/{athleteId}/nutrition/{startDate}/{endDate}
func (s *MetricsService) GetNutrition(ctx context.Context, athleteID int, startDate, endDate string) ([]map[string]any, error) {
	if err := validateAthleteID(athleteID); err != nil {
		return nil, err
	}
	if err := validateDateRange(startDate, endDate); err != nil {
		return nil, err
	}
	var nutrition []map[string]any
	endpoint := fmt.Sprintf("/fitness/v1/athletes/%d/nutrition/%s/%s", athleteID, startDate, endDate)
	if err := s.client.do(ctx, "GET", endpoint, nil, &nutrition); err != nil {
		return nil, err
	}

	return nutrition, nil
}
