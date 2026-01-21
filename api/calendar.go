package api

import (
	"context"
	"fmt"
)

// CalendarService handles calendar-related API operations (availability, notes, workout types).
type CalendarService struct {
	client *httpClient
	user   *UserService
}

// newCalendarService creates a new CalendarService.
func newCalendarService(client *httpClient, user *UserService) *CalendarService {
	return &CalendarService{client: client, user: user}
}

// GetAvailability retrieves availability periods within a date range.
func (s *CalendarService) GetAvailability(ctx context.Context, startDate, endDate string) ([]Availability, error) {
	athleteID, err := s.user.GetAthleteID(ctx)
	if err != nil {
		return nil, err
	}

	endpoint := fmt.Sprintf("/fitness/v1/athletes/%d/availability/%s/%s", athleteID, startDate, endDate)
	var availability []Availability
	if err := s.client.do(ctx, "GET", endpoint, nil, &availability); err != nil {
		return nil, err
	}

	return availability, nil
}

// GetNotes retrieves calendar notes within a date range.
func (s *CalendarService) GetNotes(ctx context.Context, startDate, endDate string) ([]CalendarNote, error) {
	athleteID, err := s.user.GetAthleteID(ctx)
	if err != nil {
		return nil, err
	}

	endpoint := fmt.Sprintf("/fitness/v1/athletes/%d/calendarNote/%s/%s", athleteID, startDate, endDate)
	var notes []CalendarNote
	if err := s.client.do(ctx, "GET", endpoint, nil, &notes); err != nil {
		return nil, err
	}

	return notes, nil
}

// GetWorkoutTypes retrieves the master list of workout types and subtypes.
func (s *CalendarService) GetWorkoutTypes(ctx context.Context) ([]WorkoutType, error) {
	endpoint := "/fitness/v6/workouttypes"
	var types []WorkoutType
	if err := s.client.do(ctx, "GET", endpoint, nil, &types); err != nil {
		return nil, err
	}

	return types, nil
}
