package api

import (
	"context"
	"fmt"
	"strings"
)

// AnalysisService handles workout analysis operations.
type AnalysisService struct {
	client *httpClient
}

// GetWorkoutAnalysis retrieves summarized workout analysis data.
// POST /workout-analysis/v1/analyze
func (s *AnalysisService) GetWorkoutAnalysis(ctx context.Context, athleteID, workoutID int, opts ...WorkoutAnalysisOption) (*WorkoutAnalysis, error) {
	if err := validateAthleteID(athleteID); err != nil {
		return nil, err
	}
	options := workoutAnalysisOptions{}
	for _, opt := range opts {
		opt(&options)
	}

	var raw struct {
		WorkoutID      int               `json:"workoutId"`
		StartTimestamp *string           `json:"startTimestamp,omitempty"`
		StopTimestamp  *string           `json:"stopTimestamp,omitempty"`
		Totals         []AnalysisTotal   `json:"totals,omitempty"`
		DataElements   []AnalysisChannel `json:"dataElements,omitempty"`
		Data           []map[string]any  `json:"data,omitempty"`
		LapData        []map[string]any  `json:"lapData,omitempty"`
		LapColumns     []map[string]any  `json:"lapColumns,omitempty"`
	}
	body := map[string]int{
		"workoutId":       workoutID,
		"viewingPersonId": athleteID,
	}
	if err := s.client.doAnalysis(ctx, "POST", "/workout-analysis/v1/analyze", body, &raw); err != nil {
		switch {
		case IsNotFound(err):
			// TrainingPeaks returns 404 when a workout has no analysis (e.g. no
			// recorded file / detailed data), not because the tool is broken.
			return nil, fmt.Errorf("no analysis available for workout %d", workoutID)
		case IsUnauthorized(err):
			return nil, fmt.Errorf("unauthorized fetching analysis for workout %d", workoutID)
		default:
			return nil, err
		}
	}

	analysis := &WorkoutAnalysis{
		WorkoutID:        raw.WorkoutID,
		StartTimestamp:   raw.StartTimestamp,
		StopTimestamp:    raw.StopTimestamp,
		Totals:           raw.Totals,
		DataChannels:     raw.DataElements,
		LapData:          raw.LapData,
		LapColumns:       raw.LapColumns,
		TimeSeriesPoints: len(raw.Data),
	}
	if options.includeTimeSeries || len(options.timeSeriesFields) > 0 {
		analysis.Data = filterTimeSeries(raw.Data, options.timeSeriesFields)
	}

	return analysis, nil
}

type workoutAnalysisOptions struct {
	includeTimeSeries bool
	timeSeriesFields  []string
}

// WorkoutAnalysisOption configures workout analysis responses.
type WorkoutAnalysisOption func(*workoutAnalysisOptions)

// WithWorkoutAnalysisTimeSeries includes raw time-series points in the response.
// When fields are provided, each point includes time plus only matching fields.
func WithWorkoutAnalysisTimeSeries(fields ...string) WorkoutAnalysisOption {
	return func(opts *workoutAnalysisOptions) {
		opts.includeTimeSeries = true
		opts.timeSeriesFields = fields
	}
}

func filterTimeSeries(data []map[string]any, fields []string) []map[string]any {
	if len(fields) == 0 {
		return data
	}

	wanted := make(map[string]bool, len(fields))
	for _, field := range fields {
		if field == "" {
			continue
		}
		wanted[strings.ToLower(field)] = true
	}

	filtered := make([]map[string]any, 0, len(data))
	for _, point := range data {
		next := make(map[string]any)
		for key, value := range point {
			lowerKey := strings.ToLower(key)
			if lowerKey == "time" || wanted[lowerKey] {
				next[key] = value
			}
		}
		filtered = append(filtered, next)
	}

	return filtered
}
