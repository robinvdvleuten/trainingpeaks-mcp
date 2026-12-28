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
	AthleteID int    `json:"athleteId,omitempty" jsonschema:"Athlete ID. Optional — defaults to the signed-in athlete."`
	WeekOf    string `json:"weekOf,omitempty" jsonschema:"Any date (YYYY-MM-DD) within the target Monday-Sunday week. Defaults to today."`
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
func weeklySummary(ctx context.Context, client *api.Client, athleteID int, weekOf string, now func() time.Time) (*WeeklySummaryOutput, error) {
	startDate, endDate, err := weeklySummaryDateRange(weekOf, now)
	if err != nil {
		return nil, err
	}

	var workouts []api.WorkoutSummary
	var performance *api.PerformanceDataResponse
	g, gctx := errgroup.WithContext(ctx)
	g.Go(func() error {
		var err error
		workouts, err = client.Workouts.List(gctx, athleteID, startDate, endDate)
		return err
	})
	g.Go(func() error {
		var err error
		performance, err = client.Performance.GetData(gctx, athleteID, startDate, endDate, nil)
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
		parsed, err := time.Parse(time.DateOnly, weekOf)
		if err != nil {
			return "", "", fmt.Errorf("weekOf must be YYYY-MM-DD: %w", err)
		}
		day = parsed
	}

	start, end := weekBounds(day)
	return start.Format(time.DateOnly), end.Format(time.DateOnly), nil
}

func weekBounds(d time.Time) (time.Time, time.Time) {
	day := time.Date(d.Year(), d.Month(), d.Day(), 0, 0, 0, 0, d.Location())
	offset := (int(day.Weekday()) + 6) % 7
	monday := day.AddDate(0, 0, -offset)
	sunday := monday.AddDate(0, 0, 6)
	return monday, sunday
}

func buildWeeklySummary(startDate, endDate string, workouts []api.WorkoutSummary, performance *api.PerformanceDataResponse) *WeeklySummaryOutput {
	var tssActual, tssPlanned, hoursActual, hoursPlanned float64
	for _, workout := range workouts {
		tssActual += valueOrZero(workout.TSSActual)
		tssPlanned += valueOrZero(workout.TSSPlanned)
		hoursActual += valueOrZero(workout.TotalTime)
		hoursPlanned += valueOrZero(workout.TotalTimePlanned)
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
		TotalDurationHoursActual:  roundTo(hoursActual, 2),
		TotalDurationHoursPlanned: roundTo(hoursPlanned, 2),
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
