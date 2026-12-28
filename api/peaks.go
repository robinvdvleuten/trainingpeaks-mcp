package api

import (
	"context"
	"fmt"
	"net/url"
	"strings"
	"time"

	"golang.org/x/sync/errgroup"
)

// PeaksService handles peaks/personal records.
type PeaksService struct {
	client *httpClient
}

// prTypesBySport lists the PR types of each sport, keyed by lowercase sport
// name. GetAll enumerates them because the TrainingPeaks endpoint returns one
// prType at a time. These mirror the values accepted by
// GET /personalrecord/v2/athletes/{id}/{sport}?prType=.
var prTypesBySport = map[string][]string{
	"bike": {
		"power5sec", "power1min", "power5min", "power10min", "power20min",
		"power60min", "power90min",
		"hR5sec", "hR1min", "hR5min", "hR10min", "hR20min", "hR60min", "hR90min",
	},
	"run": {
		"hR5sec", "hR1min", "hR5min", "hR10min", "hR20min", "hR60min", "hR90min",
		"speed400Meter", "speed800Meter", "speed1K", "speed1Mi", "speed5K",
		"speed5Mi", "speed10K", "speed10Mi", "speedHalfMarathon",
		"speedMarathon", "speed50K",
	},
}

// Get retrieves peaks (personal records) for a sport and PR type.
// GET /personalrecord/v2/athletes/{athleteId}/{sport}?prType={prType}&startDate=&endDate=
//
// The records are returned as raw maps: TrainingPeaks returns a bare list whose
// exact field set (rank, value, workoutId, workoutTitle, workoutDate, …) is
// passed through unchanged so nothing is dropped.
func (s *PeaksService) Get(ctx context.Context, athleteID int, sport, prType string, opts *ListPeaksOptions) ([]map[string]any, error) {
	if err := validateAthleteID(athleteID); err != nil {
		return nil, err
	}
	if sport == "" {
		return nil, fmt.Errorf("api: sport is required")
	}
	if prType == "" {
		return nil, fmt.Errorf("api: prType is required")
	}

	start, end := peaksDateRange(opts)
	params := url.Values{}
	params.Set("prType", prType)
	params.Set("startDate", start)
	params.Set("endDate", end)

	var records []map[string]any
	endpoint := fmt.Sprintf("/personalrecord/v2/athletes/%d/%s?%s", athleteID, sport, params.Encode())
	if err := s.client.do(ctx, "GET", endpoint, nil, &records); err != nil {
		return nil, err
	}

	if opts != nil && opts.Limit > 0 && len(records) > opts.Limit {
		records = records[:opts.Limit]
	}
	return records, nil
}

// GetAll retrieves peaks for every known PR type of a sport, tagging each record
// with its prType. TrainingPeaks has no single "all peaks" endpoint, so this
// queries the PR types in parallel and aggregates the results in
// prTypesBySport order.
func (s *PeaksService) GetAll(ctx context.Context, athleteID int, sport string, opts *ListPeaksOptions) ([]map[string]any, error) {
	if err := validateAthleteID(athleteID); err != nil {
		return nil, err
	}
	prTypes, ok := prTypesBySport[strings.ToLower(sport)]
	if !ok {
		return nil, fmt.Errorf("api: unsupported sport %q (expected Bike or Run)", sport)
	}

	// Log in before fanning out: a failed login is not cached, so each request
	// would start its own.
	if _, err := s.client.tokenSource.Token(); err != nil {
		return nil, fmt.Errorf("get token: %w", err)
	}

	found := make([][]map[string]any, len(prTypes))
	g, ctx := errgroup.WithContext(ctx)
	g.SetLimit(8)
	for i, prType := range prTypes {
		g.Go(func() error {
			var err error
			found[i], err = s.Get(ctx, athleteID, sport, prType, opts)
			return err
		})
	}
	if err := g.Wait(); err != nil {
		return nil, err
	}

	all := []map[string]any{}
	for i, prType := range prTypes {
		for _, r := range found[i] {
			if _, exists := r["prType"]; !exists {
				r["prType"] = prType
			}
			all = append(all, r)
		}
	}
	return all, nil
}

// peaksDateRange resolves the start/end query dates, defaulting to a ~10-year
// window ending today when the caller does not supply them (the endpoint
// expects a bounded range). Dates are formatted as the API expects:
// YYYY-MM-DDT00:00:00.
func peaksDateRange(opts *ListPeaksOptions) (start, end string) {
	const layout = "2006-01-02T00:00:00"
	now := time.Now()
	start = now.AddDate(-10, 0, 0).Format(layout)
	end = now.Format(layout)
	if opts != nil {
		if opts.StartDate != "" {
			start = normalizePeaksDate(opts.StartDate)
		}
		if opts.EndDate != "" {
			end = normalizePeaksDate(opts.EndDate)
		}
	}
	return start, end
}

// normalizePeaksDate appends the T00:00:00 time component the endpoint expects
// when the caller passes a bare YYYY-MM-DD date.
func normalizePeaksDate(date string) string {
	if len(date) == len(time.DateOnly) {
		return date + "T00:00:00"
	}
	return date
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

// ListPeaksOptions configures peaks listing.
type ListPeaksOptions struct {
	StartDate string
	EndDate   string
	Limit     int
}

// PersonalRecordWorkout contains personal records for a workout.
type PersonalRecordWorkout struct {
	CalcsPending        bool             `json:"calcsPending"`
	WorkoutID           int              `json:"workoutId"`
	PersonalRecordCount int              `json:"personalRecordCount"`
	PersonalRecords     []PersonalRecord `json:"personalRecords"`
}

// PersonalRecord represents one personal record from TrainingPeaks.
type PersonalRecord struct {
	ID            int                     `json:"id"`
	AthleteID     int                     `json:"athleteId"`
	WorkoutID     int                     `json:"workoutId"`
	WorkoutDate   string                  `json:"workoutDate"`
	WorkoutTypeID int                     `json:"workoutTypeId"`
	WorkoutTitle  string                  `json:"workoutTitle"`
	Class         string                  `json:"class"`
	Type          string                  `json:"type"`
	TimeFrame     PersonalRecordTimeFrame `json:"timeFrame"`
	Value         float64                 `json:"value"`
	Invalid       bool                    `json:"invalid"`
	Rank          int                     `json:"rank"`
	EventName     *string                 `json:"eventName,omitempty"`
}

// PersonalRecordTimeFrame describes the ranking window for a record.
type PersonalRecordTimeFrame struct {
	ID        int    `json:"id"`
	AthleteID int    `json:"athleteId"`
	Name      string `json:"name"`
	StartDate string `json:"startDate"`
	EndDate   string `json:"endDate"`
	IsSystem  bool   `json:"isSystem"`
}
