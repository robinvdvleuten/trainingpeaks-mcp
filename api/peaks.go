package api

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
	"strings"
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

// GetPower retrieves power peaks for cycling.
func (s *PeaksService) GetPower(ctx context.Context, opts *GetPeaksOptions) ([]PeakData, error) {
	resp, err := s.GetAll(ctx, PeakSportBike, opts)
	if err != nil {
		return nil, err
	}

	var powerPeaks []PeakData
	for _, p := range resp.Peaks {
		if strings.HasPrefix(string(p.Type), "power") {
			powerPeaks = append(powerPeaks, p)
		}
	}

	return powerPeaks, nil
}

// GetRunning retrieves running pace peaks.
func (s *PeaksService) GetRunning(ctx context.Context, opts *GetPeaksOptions) ([]PeakData, error) {
	resp, err := s.GetAll(ctx, PeakSportRun, opts)
	if err != nil {
		return nil, err
	}

	var runningPeaks []PeakData
	for _, p := range resp.Peaks {
		if strings.HasPrefix(string(p.Type), "speed") {
			runningPeaks = append(runningPeaks, p)
		}
	}

	return runningPeaks, nil
}
