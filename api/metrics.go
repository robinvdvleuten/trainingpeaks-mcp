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

// HealthMetrics holds the metrics to log for one day; nil fields are skipped.
type HealthMetrics struct {
	WeightKg   *float64
	Pulse      *float64 // bpm
	HRV        *float64
	SleepHours *float64
	SpO2       *float64 // %
	Steps      *float64
	RMR        *float64 // kcal
	Injury     *float64 // 1-10
}

// metricType is TrainingPeaks' metadata for one consolidated timed metric.
type metricType struct {
	typ      int
	label    string
	units    string
	min, max float64
}

// LogMetrics records health metrics for a date. Each call adds entries;
// repeating it logs duplicates.
// POST /metrics/v3/athletes/{athleteId}/consolidatedtimedmetric
func (s *MetricsService) LogMetrics(ctx context.Context, athleteID int, date string, m HealthMetrics) (map[string]any, error) {
	if err := validateAthleteID(athleteID); err != nil {
		return nil, err
	}
	if err := validateDateRange(date, date); err != nil {
		return nil, err
	}
	// Type IDs, labels, units and ranges as the TrainingPeaks web app sends them.
	metrics := []struct {
		value *float64
		meta  metricType
	}{
		{m.WeightKg, metricType{9, "Weight", "kg", 0, 1000}},
		{m.Pulse, metricType{5, "Pulse", "bpm", 10, 200}},
		{m.HRV, metricType{60, "HRV", "", 0, 200}},
		{m.SleepHours, metricType{6, "Sleep", "hours", 0, 72}},
		{m.SpO2, metricType{53, "SPO2", "%", 0, 100}},
		{m.Steps, metricType{58, "Steps", "steps", 0, 1000000000}},
		{m.RMR, metricType{15, "RMR", "kcal", 500, 5000}},
		{m.Injury, metricType{23, "Injury", "", 1, 10}},
	}
	var details []map[string]any
	for _, metric := range metrics {
		if metric.value == nil {
			continue
		}
		v, t := *metric.value, metric.meta
		if v < t.min || v > t.max {
			return nil, fmt.Errorf("api: %s %g out of range %g-%g", t.label, v, t.min, t.max)
		}
		details = append(details, map[string]any{
			"type":          t.typ,
			"label":         t.label,
			"value":         v,
			"time":          date + "T12:00:00",
			"temporaryId":   0,
			"units":         t.units,
			"formatedUnits": t.units,
			"min":           t.min,
			"max":           t.max,
		})
	}
	if len(details) == 0 {
		return nil, fmt.Errorf("api: give at least one metric")
	}
	body := map[string]any{
		"athleteId": athleteID,
		"timeStamp": date + "T00:00:00",
		"id":        nil,
		"details":   details,
	}
	var resp map[string]any
	endpoint := fmt.Sprintf("/metrics/v3/athletes/%d/consolidatedtimedmetric", athleteID)
	err := s.client.do(ctx, "POST", endpoint, body, &resp)
	return resp, err
}
