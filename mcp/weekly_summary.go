package mcp

import (
	"fmt"
	"math"
	"time"

	"github.com/robinvdvleuten/trainingpeaks-mcp/api"
)

type WeeklySummaryInput struct {
	AthleteID int    `json:"athleteId"`
	WeekOf    string `json:"weekOf,omitempty"`
}

type WeekRange struct {
	StartDate string `json:"startDate"`
	EndDate   string `json:"endDate"`
}

type WeeklySummaryOutput struct {
	Week               WeekRange                 `json:"week"`
	Workouts           []api.WorkoutSummary      `json:"workouts"`
	WorkoutCount       int                       `json:"workoutCount"`
	TotalTSS           float64                   `json:"totalTss"`
	TotalDurationHours float64                   `json:"totalDurationHours"`
	Fitness            *api.PerformanceDataPoint `json:"fitness,omitempty"`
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
	var totalTSS float64
	var totalDurationSeconds float64

	for _, workout := range workouts {
		if workout.TSSActual != nil {
			totalTSS += *workout.TSSActual
		} else if workout.TSSPlanned != nil {
			totalTSS += *workout.TSSPlanned
		}

		if workout.TotalTime != nil {
			totalDurationSeconds += *workout.TotalTime
		} else if workout.TotalTimePlanned != nil {
			totalDurationSeconds += *workout.TotalTimePlanned
		}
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
		Workouts:           workouts,
		WorkoutCount:       len(workouts),
		TotalTSS:           roundTo(totalTSS, 1),
		TotalDurationHours: roundTo(totalDurationSeconds/3600, 2),
		Fitness:            fitness,
	}
}

func roundTo(value float64, places int) float64 {
	factor := math.Pow10(places)
	return math.Round(value*factor) / factor
}
