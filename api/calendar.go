package api

import (
	"context"
	"fmt"
)

// CalendarService handles calendar operations.
type CalendarService struct {
	client *httpClient
}

// GetAvailability retrieves availability periods.
// GET /fitness/v1/athletes/{athleteId}/availability/{startDate}/{endDate}
func (s *CalendarService) GetAvailability(ctx context.Context, athleteID int, startDate, endDate string) ([]Availability, error) {
	var availability []Availability
	endpoint := fmt.Sprintf("/fitness/v1/athletes/%d/availability/%s/%s", athleteID, startDate, endDate)
	if err := s.client.do(ctx, "GET", endpoint, nil, &availability); err != nil {
		return nil, err
	}

	return availability, nil
}

// GetNotes retrieves calendar notes.
// GET /fitness/v1/athletes/{athleteId}/calendarNote/{startDate}/{endDate}
func (s *CalendarService) GetNotes(ctx context.Context, athleteID int, startDate, endDate string) ([]CalendarNote, error) {
	var notes []CalendarNote
	endpoint := fmt.Sprintf("/fitness/v1/athletes/%d/calendarNote/%s/%s", athleteID, startDate, endDate)
	if err := s.client.do(ctx, "GET", endpoint, nil, &notes); err != nil {
		return nil, err
	}

	return notes, nil
}

// GetWorkoutTypes retrieves workout types.
// GET /fitness/v6/workouttypes
func (s *CalendarService) GetWorkoutTypes(ctx context.Context) ([]WorkoutType, error) {
	var types []WorkoutType
	if err := s.client.do(ctx, "GET", "/fitness/v6/workouttypes", nil, &types); err != nil {
		return nil, err
	}

	return types, nil
}
