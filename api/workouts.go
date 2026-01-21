package api

import (
	"context"
	"fmt"
	"strings"
	"time"
)

const maxDateRangeDays = 90

// workoutAPIResponse represents the raw API response for a workout.
type workoutAPIResponse struct {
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

// WorkoutsService handles workout-related API operations.
type WorkoutsService struct {
	client *httpClient
	user   *UserService
}

// newWorkoutsService creates a new WorkoutsService.
func newWorkoutsService(client *httpClient, user *UserService) *WorkoutsService {
	return &WorkoutsService{client: client, user: user}
}

// List retrieves workouts within a date range.
func (s *WorkoutsService) List(ctx context.Context, startDate, endDate string, opts *GetWorkoutsOptions) ([]WorkoutSummary, error) {
	athleteID, err := s.user.GetAthleteID(ctx)
	if err != nil {
		return nil, err
	}

	dateRanges := chunkDateRange(startDate, endDate, maxDateRangeDays)
	var allWorkouts []WorkoutSummary

	for _, r := range dateRanges {
		workouts, err := s.fetchWorkoutsForRange(ctx, athleteID, r.start, r.end, opts)
		if err != nil {
			return nil, err
		}
		allWorkouts = append(allWorkouts, workouts...)
	}

	return allWorkouts, nil
}

// Get retrieves a single workout by ID.
func (s *WorkoutsService) Get(ctx context.Context, workoutID int) (*WorkoutSummary, error) {
	athleteID, err := s.user.GetAthleteID(ctx)
	if err != nil {
		return nil, err
	}

	endpoint := fmt.Sprintf("/fitness/v6/athletes/%d/workouts/%d", athleteID, workoutID)
	var resp workoutAPIResponse
	if err := s.client.do(ctx, "GET", endpoint, nil, &resp); err != nil {
		return nil, err
	}

	workout := mapWorkoutResponse(&resp)
	return &workout, nil
}

// GetDetails retrieves detailed workout information including metrics.
func (s *WorkoutsService) GetDetails(ctx context.Context, workoutID int) (*WorkoutDetail, error) {
	athleteID, err := s.user.GetAthleteID(ctx)
	if err != nil {
		return nil, err
	}

	endpoint := fmt.Sprintf("/fitness/v6/athletes/%d/workouts/%d", athleteID, workoutID)
	var resp workoutAPIResponse
	if err := s.client.do(ctx, "GET", endpoint, nil, &resp); err != nil {
		return nil, err
	}

	return mapWorkoutDetailResponse(&resp), nil
}

// GetCurrentWeek retrieves workouts for the current week (Monday to Sunday).
func (s *WorkoutsService) GetCurrentWeek(ctx context.Context, opts *GetWorkoutsOptions) ([]WorkoutSummary, error) {
	start, end := getCurrentWeekRange()
	return s.List(ctx, start, end, opts)
}

func (s *WorkoutsService) fetchWorkoutsForRange(ctx context.Context, athleteID int, startDate, endDate string, opts *GetWorkoutsOptions) ([]WorkoutSummary, error) {
	endpoint := fmt.Sprintf("/fitness/v6/athletes/%d/workouts/%s/%s", athleteID, startDate, endDate)
	var resp []workoutAPIResponse
	if err := s.client.do(ctx, "GET", endpoint, nil, &resp); err != nil {
		return nil, err
	}

	includeDeleted := opts != nil && opts.IncludeDeleted

	var workouts []WorkoutSummary
	for _, w := range resp {
		if !includeDeleted && w.IsDeleted != nil && *w.IsDeleted {
			continue
		}
		workouts = append(workouts, mapWorkoutResponse(&w))
	}

	return workouts, nil
}

func mapWorkoutResponse(w *workoutAPIResponse) WorkoutSummary {
	hasDeviceData := w.HeartRateAverage != nil || w.PowerAverage != nil || w.StartTime != nil

	workoutType := "Unknown"
	if w.UserTags != nil && *w.UserTags != "" {
		parts := strings.Split(*w.UserTags, ",")
		if len(parts) > 0 {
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
		HasFile:              hasDeviceData,
	}
}

func mapWorkoutDetailResponse(w *workoutAPIResponse) *WorkoutDetail {
	summary := mapWorkoutResponse(w)
	hasMetrics := w.HeartRateAverage != nil || w.PowerAverage != nil || w.CadenceAverage != nil || w.VelocityAverage != nil

	detail := &WorkoutDetail{
		WorkoutSummary: summary,
	}

	if hasMetrics {
		detail.Metrics = &WorkoutMetrics{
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

	return detail
}

type dateRange struct {
	start string
	end   string
}

func chunkDateRange(startDate, endDate string, maxDays int) []dateRange {
	start, err := time.Parse("2006-01-02", startDate)
	if err != nil {
		return []dateRange{{start: startDate, end: endDate}}
	}
	end, err := time.Parse("2006-01-02", endDate)
	if err != nil {
		return []dateRange{{start: startDate, end: endDate}}
	}

	var ranges []dateRange
	currentStart := start

	for currentStart.Before(end) || currentStart.Equal(end) {
		currentEnd := currentStart.AddDate(0, 0, maxDays-1)
		if currentEnd.After(end) {
			currentEnd = end
		}

		ranges = append(ranges, dateRange{
			start: currentStart.Format("2006-01-02"),
			end:   currentEnd.Format("2006-01-02"),
		})

		currentStart = currentEnd.AddDate(0, 0, 1)
	}

	return ranges
}

func getCurrentWeekRange() (string, string) {
	now := time.Now()
	dayOfWeek := int(now.Weekday())

	// Calculate days to Monday (Monday = 1, Sunday = 0)
	daysToMonday := dayOfWeek - 1
	if dayOfWeek == 0 {
		daysToMonday = 6 // Sunday
	}

	start := now.AddDate(0, 0, -daysToMonday)
	end := start.AddDate(0, 0, 6)

	return start.Format("2006-01-02"), end.Format("2006-01-02")
}
