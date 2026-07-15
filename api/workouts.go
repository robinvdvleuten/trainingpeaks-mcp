package api

import (
	"context"
	"fmt"
)

// WorkoutsService handles workout operations.
type WorkoutsService struct {
	client *httpClient
}

// List retrieves workouts within a date range.
// GET /fitness/v6/athletes/{athleteId}/workouts/{startDate}/{endDate}
func (s *WorkoutsService) List(ctx context.Context, athleteID int, startDate, endDate string) ([]WorkoutSummary, error) {
	if err := validateAthleteID(athleteID); err != nil {
		return nil, err
	}
	if err := validateDateRange(startDate, endDate); err != nil {
		return nil, err
	}
	var workouts []WorkoutSummary
	endpoint := fmt.Sprintf("/fitness/v6/athletes/%d/workouts/%s/%s", athleteID, startDate, endDate)
	if err := s.client.do(ctx, "GET", endpoint, nil, &workouts); err != nil {
		return nil, err
	}
	attachWorkoutTargets(workouts)
	attachSports(workouts)

	return workouts, nil
}

// Get retrieves a single workout.
// GET /fitness/v6/athletes/{athleteId}/workouts/{workoutId}
func (s *WorkoutsService) Get(ctx context.Context, athleteID, workoutID int) (*WorkoutSummary, error) {
	if err := validateAthleteID(athleteID); err != nil {
		return nil, err
	}
	var workout WorkoutSummary
	endpoint := fmt.Sprintf("/fitness/v6/athletes/%d/workouts/%d", athleteID, workoutID)
	if err := s.client.do(ctx, "GET", endpoint, nil, &workout); err != nil {
		return nil, err
	}
	attachWorkoutTarget(&workout)
	attachSport(&workout)

	return &workout, nil
}

// GetDetails retrieves detailed workout information.
// GET /fitness/v6/athletes/{athleteId}/workouts/{workoutId}/details
func (s *WorkoutsService) GetDetails(ctx context.Context, athleteID, workoutID int) (*WorkoutDetails, error) {
	if err := validateAthleteID(athleteID); err != nil {
		return nil, err
	}
	var details WorkoutDetails
	endpoint := fmt.Sprintf("/fitness/v6/athletes/%d/workouts/%d/details", athleteID, workoutID)
	if err := s.client.do(ctx, "GET", endpoint, nil, &details); err != nil {
		return nil, err
	}

	return &details, nil
}

// GetDetailData retrieves detailed workout data.
// GET /fitness/v6/athletes/{athleteId}/workouts/{workoutId}/detaildata
func (s *WorkoutsService) GetDetailData(ctx context.Context, athleteID, workoutID int) (*WorkoutDetailData, error) {
	if err := validateAthleteID(athleteID); err != nil {
		return nil, err
	}
	var data WorkoutDetailData
	endpoint := fmt.Sprintf("/fitness/v6/athletes/%d/workouts/%d/detaildata", athleteID, workoutID)
	if err := s.client.do(ctx, "GET", endpoint, nil, &data); err != nil {
		return nil, err
	}

	return &data, nil
}

// GetPrivateWorkoutNote retrieves a workout's private note.
// GET /fitness/v6/workouts/{workoutId}/privateWorkoutNote
func (s *WorkoutsService) GetPrivateWorkoutNote(ctx context.Context, workoutID int) (map[string]any, error) {
	var note map[string]any
	endpoint := fmt.Sprintf("/fitness/v6/workouts/%d/privateWorkoutNote", workoutID)
	if err := s.client.do(ctx, "GET", endpoint, nil, &note); err != nil {
		return nil, err
	}

	return note, nil
}
