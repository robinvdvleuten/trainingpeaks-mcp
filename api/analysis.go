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
//
// Raw time-series points are returned only when includeTimeSeries is set or
// timeSeriesFields is non-empty; fields limit each point to time plus the
// named fields.
func (s *AnalysisService) GetWorkoutAnalysis(ctx context.Context, athleteID, workoutID int, includeTimeSeries bool, timeSeriesFields []string) (*WorkoutAnalysis, error) {
	if err := validateAthleteID(athleteID); err != nil {
		return nil, err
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
	if err := s.client.doPeaksware(ctx, "POST", "/workout-analysis/v1/analyze", body, &raw); err != nil {
		if IsNotFound(err) {
			// TrainingPeaks returns 404 when a workout has no analysis (e.g. no
			// recorded file / detailed data), not because the tool is broken.
			return nil, fmt.Errorf("no analysis available for workout %d", workoutID)
		}
		return nil, err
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
	if includeTimeSeries || len(timeSeriesFields) > 0 {
		analysis.Data = filterTimeSeries(raw.Data, timeSeriesFields)
	}

	return analysis, nil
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

// WorkoutAnalysis contains summarized workout analysis data from Peaksware.
type WorkoutAnalysis struct {
	WorkoutID        int               `json:"workoutId"`
	StartTimestamp   *string           `json:"startTimestamp,omitempty"`
	StopTimestamp    *string           `json:"stopTimestamp,omitempty"`
	Totals           []AnalysisTotal   `json:"totals,omitempty"`
	DataChannels     []AnalysisChannel `json:"dataChannels,omitempty"`
	Data             []map[string]any  `json:"data,omitempty"`
	LapData          []map[string]any  `json:"lapData,omitempty"`
	LapColumns       []map[string]any  `json:"lapColumns,omitempty"`
	TimeSeriesPoints int               `json:"timeSeriesPoints"`
}

// AnalysisTotal is a single total metric from workout analysis.
type AnalysisTotal struct {
	Name  string `json:"name"`
	Value any    `json:"value,omitempty"`
	Unit  string `json:"unit,omitempty"`
}

// AnalysisChannel describes one analysis data channel and its optional zone data.
type AnalysisChannel struct {
	Identifier *string          `json:"identifier,omitempty"`
	Name       *string          `json:"name,omitempty"`
	Unit       *string          `json:"unit,omitempty"`
	Min        *float64         `json:"min,omitempty"`
	Max        *float64         `json:"max,omitempty"`
	Average    *float64         `json:"average,omitempty"`
	Zones      []map[string]any `json:"zones,omitempty"`
}
