package api

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
)

// peaksAPIResponse represents the raw API response for peaks.
type peaksAPIResponse struct {
	Peaks []PeakData `json:"peaks"`
}

// PeaksService handles peaks/personal records API operations.
type PeaksService struct {
	client *httpClient
	user   *UserService
}

// newPeaksService creates a new PeaksService.
func newPeaksService(client *httpClient, user *UserService) *PeaksService {
	return &PeaksService{client: client, user: user}
}

// Get retrieves peaks for a specific sport and type.
// GET /fitness/v1/athletes/{athleteId}/peaks?sport={sport}&type={type}
func (s *PeaksService) Get(ctx context.Context, sport PeakSport, peakType PeakType, opts *GetPeaksOptions) (*PeaksResponse, error) {
	athleteID, err := s.user.GetAthleteID(ctx)
	if err != nil {
		return nil, err
	}

	params := url.Values{}
	params.Set("sport", string(sport))
	params.Set("type", string(peakType))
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

	endpoint := fmt.Sprintf("/fitness/v1/athletes/%d/peaks?%s", athleteID, params.Encode())
	var resp peaksAPIResponse
	if err := s.client.do(ctx, "GET", endpoint, nil, &resp); err != nil {
		return nil, err
	}

	return &PeaksResponse{
		Sport: sport,
		Peaks: resp.Peaks,
	}, nil
}

// GetAll retrieves all peaks for a specific sport.
// GET /fitness/v1/athletes/{athleteId}/peaks/all?sport={sport}
func (s *PeaksService) GetAll(ctx context.Context, sport PeakSport, opts *GetPeaksOptions) (*PeaksResponse, error) {
	athleteID, err := s.user.GetAthleteID(ctx)
	if err != nil {
		return nil, err
	}

	params := url.Values{}
	params.Set("sport", string(sport))
	if opts != nil {
		if opts.StartDate != "" {
			params.Set("startDate", opts.StartDate)
		}
		if opts.EndDate != "" {
			params.Set("endDate", opts.EndDate)
		}
	}

	endpoint := fmt.Sprintf("/fitness/v1/athletes/%d/peaks/all?%s", athleteID, params.Encode())
	var resp peaksAPIResponse
	if err := s.client.do(ctx, "GET", endpoint, nil, &resp); err != nil {
		return nil, err
	}

	return &PeaksResponse{
		Sport: sport,
		Peaks: resp.Peaks,
	}, nil
}

// GetForWorkout retrieves peaks achieved in a specific workout.
// GET /fitness/v1/athletes/{athleteId}/workouts/{workoutId}/peaks
func (s *PeaksService) GetForWorkout(ctx context.Context, workoutID int) (*WorkoutPeaks, error) {
	athleteID, err := s.user.GetAthleteID(ctx)
	if err != nil {
		return nil, err
	}

	endpoint := fmt.Sprintf("/fitness/v1/athletes/%d/workouts/%d/peaks", athleteID, workoutID)
	var resp peaksAPIResponse
	if err := s.client.do(ctx, "GET", endpoint, nil, &resp); err != nil {
		return nil, err
	}

	return &WorkoutPeaks{
		WorkoutID: workoutID,
		Peaks:     resp.Peaks,
	}, nil
}
