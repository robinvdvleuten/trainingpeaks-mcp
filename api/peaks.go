package api

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
)

// PeaksService handles peaks/personal records.
type PeaksService struct {
	client *httpClient
}

// Get retrieves peaks for a sport and type.
// GET /fitness/v1/athletes/{athleteId}/peaks
func (s *PeaksService) Get(ctx context.Context, athleteID int, sport, peakType string, opts *ListPeaksOptions) (*PeaksResponse, error) {
	if err := validateAthleteID(athleteID); err != nil {
		return nil, err
	}
	params := url.Values{}
	params.Set("sport", sport)
	params.Set("type", peakType)
	if opts != nil {
		if opts.StartDate != "" {
			params.Set("startDate", opts.StartDate)
		}
		if opts.EndDate != "" {
			params.Set("endDate", opts.EndDate)
		}
		if opts.Limit > 0 {
			params.Set("limit", strconv.Itoa(opts.Limit))
		}
	}

	var resp PeaksResponse
	endpoint := fmt.Sprintf("/fitness/v1/athletes/%d/peaks?%s", athleteID, params.Encode())
	if err := s.client.do(ctx, "GET", endpoint, nil, &resp); err != nil {
		return nil, err
	}

	return &resp, nil
}

// GetAll retrieves all peaks for a sport.
// GET /fitness/v1/athletes/{athleteId}/peaks/all
func (s *PeaksService) GetAll(ctx context.Context, athleteID int, sport string, opts *ListPeaksOptions) (*PeaksResponse, error) {
	if err := validateAthleteID(athleteID); err != nil {
		return nil, err
	}
	params := url.Values{}
	params.Set("sport", sport)
	if opts != nil {
		if opts.StartDate != "" {
			params.Set("startDate", opts.StartDate)
		}
		if opts.EndDate != "" {
			params.Set("endDate", opts.EndDate)
		}
	}

	var resp PeaksResponse
	endpoint := fmt.Sprintf("/fitness/v1/athletes/%d/peaks/all?%s", athleteID, params.Encode())
	if err := s.client.do(ctx, "GET", endpoint, nil, &resp); err != nil {
		return nil, err
	}

	return &resp, nil
}

// GetPersonalRecordWorkout retrieves personal records from a workout.
// GET /personalrecord/v2/athletes/{athleteId}/workouts/{workoutId}?displayPeaksForBasic=true
func (s *PeaksService) GetPersonalRecordWorkout(ctx context.Context, athleteID, workoutID int) (*PersonalRecordWorkout, error) {
	if err := validateAthleteID(athleteID); err != nil {
		return nil, err
	}
	var resp PersonalRecordWorkout
	endpoint := fmt.Sprintf("/personalrecord/v2/athletes/%d/workouts/%d?displayPeaksForBasic=true", athleteID, workoutID)
	if err := s.client.do(ctx, "GET", endpoint, nil, &resp); err != nil {
		return nil, err
	}

	return &resp, nil
}
