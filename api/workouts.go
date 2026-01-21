package api

import (
	"context"
	"fmt"
	"strings"
	"time"
)

const maxDateRangeDays = 90

// WorkoutsService handles workout operations.
type WorkoutsService struct {
	client *httpClient
}

// List retrieves workouts within a date range.
// GET /fitness/v6/athletes/{athleteId}/workouts/{startDate}/{endDate}
func (s *WorkoutsService) List(ctx context.Context, athleteID int, startDate, endDate string, opts *ListWorkoutsOptions) ([]WorkoutSummary, error) {
	// Chunk large date ranges (API limit is 90 days)
	var all []WorkoutSummary
	for _, r := range chunkDateRange(startDate, endDate, maxDateRangeDays) {
		workouts, err := s.listRange(ctx, athleteID, r.start, r.end, opts)
		if err != nil {
			return nil, err
		}
		all = append(all, workouts...)
	}

	return all, nil
}

// Get retrieves a single workout.
// GET /fitness/v6/athletes/{athleteId}/workouts/{workoutId}
func (s *WorkoutsService) Get(ctx context.Context, athleteID, workoutID int) (*WorkoutSummary, error) {
	var resp workoutResponse
	endpoint := fmt.Sprintf("/fitness/v6/athletes/%d/workouts/%d", athleteID, workoutID)
	if err := s.client.do(ctx, "GET", endpoint, nil, &resp); err != nil {
		return nil, err
	}

	w := resp.toSummary()
	return &w, nil
}

// GetDetails retrieves detailed workout information.
// GET /fitness/v6/athletes/{athleteId}/workouts/{workoutId}
func (s *WorkoutsService) GetDetails(ctx context.Context, athleteID, workoutID int) (*WorkoutDetail, error) {
	var resp workoutResponse
	endpoint := fmt.Sprintf("/fitness/v6/athletes/%d/workouts/%d", athleteID, workoutID)
	if err := s.client.do(ctx, "GET", endpoint, nil, &resp); err != nil {
		return nil, err
	}

	return resp.toDetail(), nil
}

func (s *WorkoutsService) listRange(ctx context.Context, athleteID int, start, end string, opts *ListWorkoutsOptions) ([]WorkoutSummary, error) {
	var resp []workoutResponse
	endpoint := fmt.Sprintf("/fitness/v6/athletes/%d/workouts/%s/%s", athleteID, start, end)
	if err := s.client.do(ctx, "GET", endpoint, nil, &resp); err != nil {
		return nil, err
	}

	includeDeleted := opts != nil && opts.IncludeDeleted

	var workouts []WorkoutSummary
	for _, w := range resp {
		if !includeDeleted && w.IsDeleted != nil && *w.IsDeleted {
			continue
		}
		workouts = append(workouts, w.toSummary())
	}

	return workouts, nil
}

// workoutResponse is the API response structure.
type workoutResponse struct {
	WorkoutID             int      `json:"workoutId"`
	AthleteID             int      `json:"athleteId"`
	Title                 *string  `json:"title,omitempty"`
	WorkoutDay            string   `json:"workoutDay"`
	StartTime             *string  `json:"startTime,omitempty"`
	WorkoutType           *string  `json:"workoutType,omitempty"`
	WorkoutTypeValueID    *int     `json:"workoutTypeValueId,omitempty"`
	UserTags              *string  `json:"userTags,omitempty"`
	Description           *string  `json:"description,omitempty"`
	TotalTimePlanned      *float64 `json:"totalTimePlanned,omitempty"`
	TotalTime             *float64 `json:"totalTime,omitempty"`
	TotalDistancePlanned  *float64 `json:"totalDistancePlanned,omitempty"`
	Distance              *float64 `json:"distance,omitempty"`
	TSSPlanned            *float64 `json:"tssPlanned,omitempty"`
	TSSActual             *float64 `json:"tssActual,omitempty"`
	IFPlanned             *float64 `json:"ifPlanned,omitempty"`
	IF                    *float64 `json:"if,omitempty"`
	EnergyPlanned         *float64 `json:"energyPlanned,omitempty"`
	Energy                *float64 `json:"energy,omitempty"`
	ElevationGain         *float64 `json:"elevationGain,omitempty"`
	ElevationLoss         *float64 `json:"elevationLoss,omitempty"`
	HeartRateAverage      *float64 `json:"heartRateAverage,omitempty"`
	HeartRateMaximum      *float64 `json:"heartRateMaximum,omitempty"`
	PowerAverage          *float64 `json:"powerAverage,omitempty"`
	PowerMaximum          *float64 `json:"powerMaximum,omitempty"`
	NormalizedPowerActual *float64 `json:"normalizedPowerActual,omitempty"`
	CadenceAverage        *float64 `json:"cadenceAverage,omitempty"`
	CadenceMaximum        *float64 `json:"cadenceMaximum,omitempty"`
	VelocityAverage       *float64 `json:"velocityAverage,omitempty"`
	VelocityMaximum       *float64 `json:"velocityMaximum,omitempty"`
	IsDeleted             *bool    `json:"isDeleted,omitempty"`
}

func (w *workoutResponse) toSummary() WorkoutSummary {
	workoutType := "Unknown"
	if w.UserTags != nil && *w.UserTags != "" {
		if parts := strings.Split(*w.UserTags, ","); len(parts) > 0 {
			workoutType = parts[0]
		}
	} else if w.WorkoutTypeValueID != nil {
		workoutType = fmt.Sprintf("%d", *w.WorkoutTypeValueID)
	} else if w.WorkoutType != nil {
		workoutType = *w.WorkoutType
	}

	return WorkoutSummary{
		WorkoutID:            w.WorkoutID,
		AthleteID:            w.AthleteID,
		Title:                w.Title,
		WorkoutDay:           w.WorkoutDay,
		WorkoutType:          workoutType,
		CompletedDate:        w.StartTime,
		Description:          w.Description,
		TotalTimePlanned:     w.TotalTimePlanned,
		TotalTime:            w.TotalTime,
		TotalDistancePlanned: w.TotalDistancePlanned,
		TotalDistance:        w.Distance,
		TSSPlanned:           w.TSSPlanned,
		TSSActual:            w.TSSActual,
		IFPlanned:            w.IFPlanned,
		IFActual:             w.IF,
		EnergyPlanned:        w.EnergyPlanned,
		Energy:               w.Energy,
		ElevationGain:        w.ElevationGain,
		ElevationLoss:        w.ElevationLoss,
		HasFile:              w.HeartRateAverage != nil || w.PowerAverage != nil || w.StartTime != nil,
	}
}

func (w *workoutResponse) toDetail() *WorkoutDetail {
	d := &WorkoutDetail{WorkoutSummary: w.toSummary()}

	if w.HeartRateAverage != nil || w.PowerAverage != nil || w.CadenceAverage != nil || w.VelocityAverage != nil {
		d.Metrics = &WorkoutMetrics{
			AverageHeartRate: w.HeartRateAverage,
			MaxHeartRate:     w.HeartRateMaximum,
			AveragePower:     w.PowerAverage,
			MaxPower:         w.PowerMaximum,
			NormalizedPower:  w.NormalizedPowerActual,
			AverageCadence:   w.CadenceAverage,
			MaxCadence:       w.CadenceMaximum,
			AverageSpeed:     w.VelocityAverage,
			MaxSpeed:         w.VelocityMaximum,
		}
	}

	return d
}

type dateRange struct{ start, end string }

func chunkDateRange(startDate, endDate string, maxDays int) []dateRange {
	start, err := time.Parse("2006-01-02", startDate)
	if err != nil {
		return []dateRange{{startDate, endDate}}
	}
	end, err := time.Parse("2006-01-02", endDate)
	if err != nil {
		return []dateRange{{startDate, endDate}}
	}

	var ranges []dateRange
	for cur := start; !cur.After(end); {
		chunkEnd := cur.AddDate(0, 0, maxDays-1)
		if chunkEnd.After(end) {
			chunkEnd = end
		}
		ranges = append(ranges, dateRange{cur.Format("2006-01-02"), chunkEnd.Format("2006-01-02")})
		cur = chunkEnd.AddDate(0, 0, 1)
	}

	return ranges
}
