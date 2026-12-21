package mcp

import (
	"context"
	"fmt"
	"math"
	"time"

	"github.com/robinvdvleuten/trainingpeaks-mcp/api"
	"golang.org/x/sync/errgroup"
)

type WeeklySummaryInput struct {
	AthleteID int    `json:"athleteId"`
	WeekOf    string `json:"weekOf,omitempty"`
}

type WeekRange struct {
	StartDate string `json:"startDate"`
	EndDate   string `json:"endDate"`
}

// WeeklySummaryOutput totals only the values TrainingPeaks reported: a workout
// without an actual value adds nothing to the actual totals, and its planned
// value is never counted in their place.
type WeeklySummaryOutput struct {
	Week                      WeekRange                 `json:"week"`
	Workouts                  []api.WorkoutSummary      `json:"workouts"`
	WorkoutCount              int                       `json:"workoutCount"`
	TotalTSSActual            float64                   `json:"totalTssActual"`
	TotalTSSPlanned           float64                   `json:"totalTssPlanned"`
	TotalDurationHoursActual  float64                   `json:"totalDurationHoursActual"`
	TotalDurationHoursPlanned float64                   `json:"totalDurationHoursPlanned"`
	Fitness                   *api.PerformanceDataPoint `json:"fitness,omitempty"`
}

// weeklySummary combines the week's workouts with end-of-week fitness.
func weeklySummary(ctx context.Context, client *api.Client, input WeeklySummaryInput, now func() time.Time) (*WeeklySummaryOutput, error) {
	startDate, endDate, err := weeklySummaryDateRange(input.WeekOf, now)
	if err != nil {
		return nil, err
	}

	var workouts []api.WorkoutSummary
	var performance *api.PerformanceDataResponse
	g, gctx := errgroup.WithContext(ctx)
	g.Go(func() error {
		var err error
		workouts, err = client.Workouts.List(gctx, input.AthleteID, startDate, endDate)
		return err
	})
	g.Go(func() error {
		var err error
		performance, err = client.Performance.GetData(gctx, input.AthleteID, startDate, endDate, nil)
		return err
	})
	if err := g.Wait(); err != nil {
		return nil, err
	}
	return buildWeeklySummary(startDate, endDate, workouts, performance), nil
}

func weeklySummaryDateRange(weekOf string, now func() time.Time) (string, string, error) {
	var day time.Time
	if weekOf == "" {
		day = now()
	} else {
		parsed, err := time.Parse("2006-01-02", weekOf)
		if err != nil {
			return "", "", fmt.Errorf("weekOf must be YYYY-MM-DD: %w", err)
		}
		day = parsed
	}

	start, end := weekBounds(day)
	return start.Format("2006-01-02"), end.Format("2006-01-02"), nil
}

func weekBounds(d time.Time) (time.Time, time.Time) {
	day := time.Date(d.Year(), d.Month(), d.Day(), 0, 0, 0, 0, d.Location())
	offset := (int(day.Weekday()) + 6) % 7
	monday := day.AddDate(0, 0, -offset)
	sunday := monday.AddDate(0, 0, 6)
	return monday, sunday
}

func buildWeeklySummary(startDate, endDate string, workouts []api.WorkoutSummary, performance *api.PerformanceDataResponse) *WeeklySummaryOutput {
	var tssActual, tssPlanned, secondsActual, secondsPlanned float64
	for _, workout := range workouts {
		tssActual += valueOrZero(workout.TSSActual)
		tssPlanned += valueOrZero(workout.TSSPlanned)
		secondsActual += valueOrZero(workout.TotalTime)
		secondsPlanned += valueOrZero(workout.TotalTimePlanned)
	}

	var fitness *api.PerformanceDataPoint
	if performance != nil && len(performance.Data) > 0 {
		fitness = &performance.Data[len(performance.Data)-1]
	}

	return &WeeklySummaryOutput{
		Week: WeekRange{
			StartDate: startDate,
			EndDate:   endDate,
		},
		Workouts:                  workouts,
		WorkoutCount:              len(workouts),
		TotalTSSActual:            roundTo(tssActual, 1),
		TotalTSSPlanned:           roundTo(tssPlanned, 1),
		TotalDurationHoursActual:  roundTo(secondsActual/3600, 2),
		TotalDurationHoursPlanned: roundTo(secondsPlanned/3600, 2),
		Fitness:                   fitness,
	}
}

func valueOrZero(v *float64) float64 {
	if v == nil {
		return 0
	}
	return *v
}

func roundTo(value float64, places int) float64 {
	factor := math.Pow10(places)
	return math.Round(value*factor) / factor
}
