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

// GetDetailData retrieves detailed workout data: total and per-lap stats,
// mean-max peak curves, geo bounds, and the raw time-series sample list.
// GET /fitness/v6/athletes/{athleteId}/workouts/{workoutId}/detaildata
//
// The time series can be thousands of points, so its samples are dropped unless
// WithWorkoutSamples is passed; the sample list's channel set and event flag are
// always retained so callers know the series exists and how to read it.
func (s *WorkoutsService) GetDetailData(ctx context.Context, athleteID, workoutID int, opts ...WorkoutDetailDataOption) (*WorkoutDetailData, error) {
	if err := validateAthleteID(athleteID); err != nil {
		return nil, err
	}
	options := workoutDetailDataOptions{}
	for _, opt := range opts {
		opt(&options)
	}

	var data WorkoutDetailData
	endpoint := fmt.Sprintf("/fitness/v6/athletes/%d/workouts/%d/detaildata", athleteID, workoutID)
	if err := s.client.do(ctx, "GET", endpoint, nil, &data); err != nil {
		return nil, err
	}

	if !options.includeSamples && data.SampleList != nil {
		data.SampleList.Samples = nil
	}

	return &data, nil
}

type workoutDetailDataOptions struct {
	includeSamples bool
}

// WorkoutDetailDataOption configures GetDetailData.
type WorkoutDetailDataOption func(*workoutDetailDataOptions)

// WithWorkoutSamples includes the raw time-series samples in the response.
// Omit it (the default) to return only the sample list's channel set and event
// flag, keeping the payload small.
func WithWorkoutSamples() WorkoutDetailDataOption {
	return func(o *workoutDetailDataOptions) { o.includeSamples = true }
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
