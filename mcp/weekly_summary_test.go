package mcp

import (
	"testing"
	"time"

	"github.com/robinvdvleuten/trainingpeaks-mcp/api"
)

func testPtr[T any](v T) *T {
	return &v
}

func TestWeekBounds(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		date      string
		wantStart string
		wantEnd   string
	}{
		{
			name:      "monday",
			date:      "2026-05-25",
			wantStart: "2026-05-25",
			wantEnd:   "2026-05-31",
		},
		{
			name:      "wednesday",
			date:      "2026-05-27",
			wantStart: "2026-05-25",
			wantEnd:   "2026-05-31",
		},
		{
			name:      "sunday",
			date:      "2026-05-31",
			wantStart: "2026-05-25",
			wantEnd:   "2026-05-31",
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			date, err := time.Parse("2006-01-02", tt.date)
			if err != nil {
				t.Fatalf("parse date: %v", err)
			}

			start, end := weekBounds(date)
			if got := start.Format("2006-01-02"); got != tt.wantStart {
				t.Errorf("start = %s, want %s", got, tt.wantStart)
			}
			if got := end.Format("2006-01-02"); got != tt.wantEnd {
				t.Errorf("end = %s, want %s", got, tt.wantEnd)
			}
		})
	}
}

func TestWeeklySummaryDateRangeDefaultsToNow(t *testing.T) {
	t.Parallel()

	start, end, err := weeklySummaryDateRange("", func() time.Time {
		return time.Date(2026, 5, 27, 14, 30, 0, 0, time.Local)
	})
	if err != nil {
		t.Fatalf("weeklySummaryDateRange returned error: %v", err)
	}
	if start != "2026-05-25" {
		t.Errorf("start = %s, want 2026-05-25", start)
	}
	if end != "2026-05-31" {
		t.Errorf("end = %s, want 2026-05-31", end)
	}
}

func TestWeeklySummaryDateRangeRejectsInvalidWeekOf(t *testing.T) {
	t.Parallel()

	_, _, err := weeklySummaryDateRange("2026/05/27", time.Now)
	if err == nil {
		t.Fatal("weeklySummaryDateRange error = nil, want error")
	}
}

func TestBuildWeeklySummary(t *testing.T) {
	t.Parallel()

	workouts := []api.WorkoutSummary{
		{
			WorkoutID:        1001,
			TSSActual:        testPtr(50.04),
			TSSPlanned:       testPtr(99.0),
			TotalTime:        testPtr(3.045910596847534),
			TotalTimePlanned: testPtr(3.0),
		},
		{
			WorkoutID:        1002,
			TSSPlanned:       testPtr(25.04),
			TotalTimePlanned: testPtr(0.6666666666666666),
		},
		{
			WorkoutID: 1003,
		},
	}
	performance := &api.PerformanceDataResponse{
		Data: []api.PerformanceDataPoint{
			{WorkoutDay: "2026-05-25", CTL: testPtr(41.0)},
			{WorkoutDay: "2026-05-31", CTL: testPtr(42.0), ATL: testPtr(35.0), TSB: testPtr(7.0)},
		},
	}

	summary := buildWeeklySummary("2026-05-25", "2026-05-31", workouts, performance)

	if summary.Week.StartDate != "2026-05-25" || summary.Week.EndDate != "2026-05-31" {
		t.Fatalf("week = %+v, want 2026-05-25..2026-05-31", summary.Week)
	}
	if summary.WorkoutCount != 3 {
		t.Errorf("WorkoutCount = %d, want 3", summary.WorkoutCount)
	}
	if len(summary.Workouts) != 3 || summary.Workouts[0].WorkoutID != 1001 {
		t.Fatalf("Workouts = %+v, want full workout summaries", summary.Workouts)
	}
	// Workout 1002 has only planned values: they must not leak into the actual totals.
	if summary.TotalTSSActual != 50.0 {
		t.Errorf("TotalTSSActual = %v, want 50", summary.TotalTSSActual)
	}
	if summary.TotalTSSPlanned != 124.0 {
		t.Errorf("TotalTSSPlanned = %v, want 124", summary.TotalTSSPlanned)
	}
	if summary.TotalDurationHoursActual != 3.05 {
		t.Errorf("TotalDurationHoursActual = %v, want 3.05", summary.TotalDurationHoursActual)
	}
	if summary.TotalDurationHoursPlanned != 3.67 {
		t.Errorf("TotalDurationHoursPlanned = %v, want 3.67", summary.TotalDurationHoursPlanned)
	}
	if summary.Fitness == nil || summary.Fitness.WorkoutDay != "2026-05-31" {
		t.Fatalf("Fitness = %+v, want last performance point", summary.Fitness)
	}
	if summary.Fitness.CTL == nil || *summary.Fitness.CTL != 42.0 {
		t.Errorf("Fitness CTL = %v, want 42", summary.Fitness.CTL)
	}
}
