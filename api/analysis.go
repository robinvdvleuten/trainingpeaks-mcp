package api

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"strings"

	"golang.org/x/sync/errgroup"
)

// AnalysisService handles workout analysis operations.
type AnalysisService struct {
	client *httpClient
}

// GetWorkoutAnalysis retrieves workout analysis data. TrainingPeaks retired
// POST /workout-analysis/v1/analyze (404 for every workout); the web app now
// calls three narrower endpoints, each with body {"workoutId": id}:
//
//	POST /workout-analysis/v2/analyze/summary (totals)
//	POST /workout-analysis/v2/analyze/charts  (time series + per-channel zones)
//	POST /workout-analysis/v2/analyze/laps    (laps)
//
// A 404 on summary means the workout has no analysis. Charts and laps may be
// missing for workouts without a device file, so a 404 there leaves them empty.
//
// Raw time-series points are returned only when includeTimeSeries is set or
// timeSeriesFields is non-empty; fields limit each point to time plus the
// named fields.
func (s *AnalysisService) GetWorkoutAnalysis(ctx context.Context, athleteID, workoutID int, includeTimeSeries bool, timeSeriesFields []string) (*WorkoutAnalysis, error) {
	if err := validateAthleteID(athleteID); err != nil {
		return nil, err
	}
	body := map[string]int{"workoutId": workoutID}

	var summary struct {
		StartTimestamp *string                 `json:"startTimestamp"`
		Data           map[string]analysisMeta `json:"data"`
	}
	if err := s.client.doPeaksware(ctx, "POST", "/workout-analysis/v2/analyze/summary", body, &summary); err != nil {
		if IsNotFound(err) {
			// TrainingPeaks returns 404 when a workout has no analysis (e.g. no
			// recorded file / detailed data), not because the tool is broken.
			return nil, fmt.Errorf("no analysis available for workout %d", workoutID)
		}
		return nil, err
	}

	// Only after summary: TrainingPeaks seems to calculate the analysis on the
	// first request for a workout, and one without analysis stops at the 404.
	var charts struct {
		Metadata map[string]analysisMeta `json:"metadata"`
		Data     []map[string]any        `json:"data"`
	}
	var laps struct {
		ColumnMetadata map[string]map[string]any `json:"columnMetadata"`
		Data           []map[string]any          `json:"data"`
	}
	g, gctx := errgroup.WithContext(ctx)
	g.Go(func() error {
		err := s.client.doPeaksware(gctx, "POST", "/workout-analysis/v2/analyze/charts", body, &charts)
		if IsNotFound(err) {
			return nil
		}
		return err
	})
	g.Go(func() error {
		err := s.client.doPeaksware(gctx, "POST", "/workout-analysis/v2/analyze/laps", body, &laps)
		if IsNotFound(err) {
			return nil
		}
		return err
	})
	if err := g.Wait(); err != nil {
		return nil, err
	}

	analysis := &WorkoutAnalysis{
		WorkoutID:        workoutID,
		StartTimestamp:   summary.StartTimestamp,
		LapData:          laps.Data,
		TimeSeriesPoints: len(charts.Data),
	}
	// The v2 payloads key metrics by identifier in JSON objects; sort so the
	// output order is stable.
	for _, id := range slices.Sorted(maps.Keys(summary.Data)) {
		m := summary.Data[id]
		analysis.Totals = append(analysis.Totals, AnalysisTotal{
			Identifier: id,
			Name:       m.FriendlyName,
			Value:      m.Value,
			Unit:       m.Unit,
			Type:       m.Type,
		})
	}
	for _, id := range slices.Sorted(maps.Keys(charts.Metadata)) {
		m := charts.Metadata[id]
		analysis.DataChannels = append(analysis.DataChannels, AnalysisChannel{
			Identifier: id,
			Name:       m.FriendlyName,
			Unit:       m.Unit,
			Min:        m.Minimum,
			Max:        m.Maximum,
			Average:    m.Average,
			Zones:      m.Zones,
		})
	}
	for _, id := range slices.Sorted(maps.Keys(laps.ColumnMetadata)) {
		column := map[string]any{"identifier": id}
		maps.Copy(column, laps.ColumnMetadata[id])
		analysis.LapColumns = append(analysis.LapColumns, column)
	}
	if includeTimeSeries || len(timeSeriesFields) > 0 {
		analysis.Data = filterTimeSeries(charts.Data, timeSeriesFields)
	}

	return analysis, nil
}

// analysisMeta is the per-metric metadata shared by the v2 summary and charts
// payloads; summary entries carry value/type, chart entries min/max/average/zones.
type analysisMeta struct {
	FriendlyName string           `json:"friendlyName"`
	Value        any              `json:"value"`
	Unit         string           `json:"unit"`
	Type         string           `json:"type"`
	Minimum      *float64         `json:"minimum"`
	Maximum      *float64         `json:"maximum"`
	Average      *float64         `json:"average"`
	Zones        []map[string]any `json:"zones"`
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
	Totals           []AnalysisTotal   `json:"totals,omitempty"`
	DataChannels     []AnalysisChannel `json:"dataChannels,omitempty"`
	Data             []map[string]any  `json:"data,omitempty"`
	LapData          []map[string]any  `json:"lapData,omitempty"`
	LapColumns       []map[string]any  `json:"lapColumns,omitempty"`
	TimeSeriesPoints int               `json:"timeSeriesPoints"`
}

// AnalysisTotal is a single total metric from workout analysis.
// Identifier is the key lap columns use (e.g. NormalizedPower); Name is the
// display name (e.g. NP). Type is TrainingPeaks' value kind, e.g. "time" for seconds.
type AnalysisTotal struct {
	Identifier string `json:"identifier"`
	Name       string `json:"name,omitempty"`
	Value      any    `json:"value,omitempty"`
	Unit       string `json:"unit,omitempty"`
	Type       string `json:"type,omitempty"`
}

// AnalysisChannel describes one analysis data channel and its optional zone data.
type AnalysisChannel struct {
	Identifier string           `json:"identifier"`
	Name       string           `json:"name,omitempty"`
	Unit       string           `json:"unit,omitempty"`
	Min        *float64         `json:"min,omitempty"`
	Max        *float64         `json:"max,omitempty"`
	Average    *float64         `json:"average,omitempty"`
	Zones      []map[string]any `json:"zones,omitempty"`
}
