package api

import "context"

// AnalysisService handles workout analysis operations.
type AnalysisService struct {
	client *httpClient
}

// GetWorkoutAnalysis retrieves summarized workout analysis data.
// POST /workout-analysis/v1/analyze
func (s *AnalysisService) GetWorkoutAnalysis(ctx context.Context, athleteID, workoutID int) (*WorkoutAnalysis, error) {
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
		return nil, err
	}

	return &WorkoutAnalysis{
		WorkoutID:        raw.WorkoutID,
		StartTimestamp:   raw.StartTimestamp,
		StopTimestamp:    raw.StopTimestamp,
		Totals:           raw.Totals,
		DataChannels:     raw.DataElements,
		LapData:          raw.LapData,
		LapColumns:       raw.LapColumns,
		TimeSeriesPoints: len(raw.Data),
	}, nil
}
