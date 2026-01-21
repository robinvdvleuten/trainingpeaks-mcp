package api

import (
	"context"
	"fmt"
	"net/http"
	"testing"
)

func TestPeaksService_Get(t *testing.T) {
	t.Parallel()
	client, mux, teardown := setup(t)
	defer teardown()

	mux.HandleFunc("/users/v3/user", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"user": {"userId": 123}, "athletes": [{"athleteId": 456}]}`)
	})

	mux.HandleFunc("/fitness/v1/athletes/456/peaks", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")

		sport := r.URL.Query().Get("sport")
		peakType := r.URL.Query().Get("type")

		if sport != "Bike" {
			t.Errorf("sport = %s, want Bike", sport)
		}
		if peakType != "power5min" {
			t.Errorf("type = %s, want power5min", peakType)
		}

		fmt.Fprint(w, `{
			"peaks": [
				{"type": "power5min", "value": 350, "unit": "watts", "workoutId": 1001, "workoutDate": "2025-01-15"}
			]
		}`)
	})

	ctx := context.Background()
	resp, err := client.Peaks.Get(ctx, PeakSportBike, PeakTypePower5Min, nil)
	if err != nil {
		t.Fatalf("Peaks.Get returned error: %v", err)
	}

	if resp.Sport != PeakSportBike {
		t.Errorf("Sport = %s, want Bike", resp.Sport)
	}
	if len(resp.Peaks) != 1 {
		t.Fatalf("Peaks count = %d, want 1", len(resp.Peaks))
	}
	if resp.Peaks[0].Value != 350 {
		t.Errorf("Peak value = %f, want 350", resp.Peaks[0].Value)
	}
}

func TestPeaksService_Get_WithOptions(t *testing.T) {
	t.Parallel()
	client, mux, teardown := setup(t)
	defer teardown()

	mux.HandleFunc("/users/v3/user", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"user": {"userId": 123}, "athletes": [{"athleteId": 456}]}`)
	})

	mux.HandleFunc("/fitness/v1/athletes/456/peaks", func(w http.ResponseWriter, r *http.Request) {
		startDate := r.URL.Query().Get("startDate")
		endDate := r.URL.Query().Get("endDate")
		limit := r.URL.Query().Get("limit")

		if startDate != "2025-01-01" {
			t.Errorf("startDate = %s, want 2025-01-01", startDate)
		}
		if endDate != "2025-01-31" {
			t.Errorf("endDate = %s, want 2025-01-31", endDate)
		}
		if limit != "10" {
			t.Errorf("limit = %s, want 10", limit)
		}

		fmt.Fprint(w, `{"peaks": []}`)
	})

	ctx := context.Background()
	_, err := client.Peaks.Get(ctx, PeakSportBike, PeakTypePower5Min, &GetPeaksOptions{
		StartDate: "2025-01-01",
		EndDate:   "2025-01-31",
		Limit:     10,
	})
	if err != nil {
		t.Fatalf("Peaks.Get returned error: %v", err)
	}
}

func TestPeaksService_GetAll(t *testing.T) {
	t.Parallel()
	client, mux, teardown := setup(t)
	defer teardown()

	mux.HandleFunc("/users/v3/user", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"user": {"userId": 123}, "athletes": [{"athleteId": 456}]}`)
	})

	mux.HandleFunc("/fitness/v1/athletes/456/peaks/all", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		fmt.Fprint(w, `{
			"peaks": [
				{"type": "power5sec", "value": 1200, "unit": "watts"},
				{"type": "power1min", "value": 500, "unit": "watts"},
				{"type": "power5min", "value": 350, "unit": "watts"}
			]
		}`)
	})

	ctx := context.Background()
	resp, err := client.Peaks.GetAll(ctx, PeakSportBike, nil)
	if err != nil {
		t.Fatalf("Peaks.GetAll returned error: %v", err)
	}

	if len(resp.Peaks) != 3 {
		t.Errorf("Peaks count = %d, want 3", len(resp.Peaks))
	}
}

func TestPeaksService_GetForWorkout(t *testing.T) {
	t.Parallel()
	client, mux, teardown := setup(t)
	defer teardown()

	mux.HandleFunc("/users/v3/user", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"user": {"userId": 123}, "athletes": [{"athleteId": 456}]}`)
	})

	mux.HandleFunc("/fitness/v1/athletes/456/workouts/1001/peaks", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		fmt.Fprint(w, `{
			"peaks": [
				{"type": "power5min", "value": 320, "unit": "watts"}
			]
		}`)
	})

	ctx := context.Background()
	resp, err := client.Peaks.GetForWorkout(ctx, 1001)
	if err != nil {
		t.Fatalf("Peaks.GetForWorkout returned error: %v", err)
	}

	if resp.WorkoutID != 1001 {
		t.Errorf("WorkoutID = %d, want 1001", resp.WorkoutID)
	}
	if len(resp.Peaks) != 1 {
		t.Errorf("Peaks count = %d, want 1", len(resp.Peaks))
	}
}

func TestPeaksService_GetPower(t *testing.T) {
	t.Parallel()
	client, mux, teardown := setup(t)
	defer teardown()

	mux.HandleFunc("/users/v3/user", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"user": {"userId": 123}, "athletes": [{"athleteId": 456}]}`)
	})

	mux.HandleFunc("/fitness/v1/athletes/456/peaks/all", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{
			"peaks": [
				{"type": "power5sec", "value": 1200, "unit": "watts"},
				{"type": "power5min", "value": 350, "unit": "watts"},
				{"type": "speed5K", "value": 300, "unit": "seconds"}
			]
		}`)
	})

	ctx := context.Background()
	peaks, err := client.Peaks.GetPower(ctx, nil)
	if err != nil {
		t.Fatalf("Peaks.GetPower returned error: %v", err)
	}

	// Should only return power peaks, not speed
	if len(peaks) != 2 {
		t.Errorf("Power peaks count = %d, want 2", len(peaks))
	}
}

func TestPeaksService_GetRunning(t *testing.T) {
	t.Parallel()
	client, mux, teardown := setup(t)
	defer teardown()

	mux.HandleFunc("/users/v3/user", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"user": {"userId": 123}, "athletes": [{"athleteId": 456}]}`)
	})

	mux.HandleFunc("/fitness/v1/athletes/456/peaks/all", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{
			"peaks": [
				{"type": "speed5K", "value": 1200, "unit": "seconds"},
				{"type": "speed10K", "value": 2600, "unit": "seconds"},
				{"type": "power5min", "value": 350, "unit": "watts"}
			]
		}`)
	})

	ctx := context.Background()
	peaks, err := client.Peaks.GetRunning(ctx, nil)
	if err != nil {
		t.Fatalf("Peaks.GetRunning returned error: %v", err)
	}

	// Should only return speed peaks, not power
	if len(peaks) != 2 {
		t.Errorf("Running peaks count = %d, want 2", len(peaks))
	}
}
