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
func (s *WorkoutsService) List(ctx context.Context, athleteID int, startDate, endDate string, opts *ListWorkoutsOptions) ([]WorkoutSummary, error) {
	var workouts []WorkoutSummary
	endpoint := fmt.Sprintf("/fitness/v6/athletes/%d/workouts/%s/%s", athleteID, startDate, endDate)
	if err := s.client.do(ctx, "GET", endpoint, nil, &workouts); err != nil {
		return nil, err
	}

	if opts != nil && opts.IncludeDeleted {
		return workouts, nil
	}

	return excludeDeletedWorkouts(workouts), nil
}

// Get retrieves a single workout.
// GET /fitness/v6/athletes/{athleteId}/workouts/{workoutId}
func (s *WorkoutsService) Get(ctx context.Context, athleteID, workoutID int) (*WorkoutSummary, error) {
	var workout WorkoutSummary
	endpoint := fmt.Sprintf("/fitness/v6/athletes/%d/workouts/%d", athleteID, workoutID)
	if err := s.client.do(ctx, "GET", endpoint, nil, &workout); err != nil {
		return nil, err
	}

	return &workout, nil
}

// GetDetails retrieves detailed workout information.
// GET /fitness/v6/athletes/{athleteId}/workouts/{workoutId}/details
func (s *WorkoutsService) GetDetails(ctx context.Context, athleteID, workoutID int) (*WorkoutDetails, error) {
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
	var data WorkoutDetailData
	endpoint := fmt.Sprintf("/fitness/v6/athletes/%d/workouts/%d/detaildata", athleteID, workoutID)
	if err := s.client.do(ctx, "GET", endpoint, nil, &data); err != nil {
		return nil, err
	}

	return &data, nil
}

func excludeDeletedWorkouts(workouts []WorkoutSummary) []WorkoutSummary {
	active := workouts[:0]
	for _, workout := range workouts {
		if workout.IsDeleted != nil && *workout.IsDeleted {
			continue
		}
		active = append(active, workout)
	}

	return active
}
