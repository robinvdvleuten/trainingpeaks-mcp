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
	resp, err := client.Peaks.Get(ctx, 456, PeakSportBike, PeakTypePower5Min, nil)
	if err != nil {
		t.Fatalf("Peaks.Get returned error: %v", err)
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
	_, err := client.Peaks.Get(ctx, 456, PeakSportBike, PeakTypePower5Min, &ListPeaksOptions{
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
	resp, err := client.Peaks.GetAll(ctx, 456, PeakSportBike, nil)
	if err != nil {
		t.Fatalf("Peaks.GetAll returned error: %v", err)
	}

	if len(resp.Peaks) != 3 {
		t.Errorf("Peaks count = %d, want 3", len(resp.Peaks))
	}
}

func TestPeaksService_GetPersonalRecordWorkout(t *testing.T) {
	t.Parallel()
	client, mux, teardown := setup(t)
	defer teardown()

	mux.HandleFunc("/personalrecord/v2/athletes/456/workouts/1001", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		if got := r.URL.Query().Get("displayPeaksForBasic"); got != "true" {
			t.Errorf("displayPeaksForBasic = %s, want true", got)
		}
		fmt.Fprint(w, `{
			"calcsPending": false,
			"workoutId": 1001,
			"personalRecordCount": 1,
			"personalRecords": [
				{
					"id": 99,
					"athleteId": 456,
					"workoutId": 1001,
					"workoutDate": "2026-05-20T00:00:00",
					"workoutTypeId": 3,
					"workoutTitle": "Running",
					"class": "Speed",
					"type": "Pr5Kilometer",
					"timeFrame": {
						"id": -90,
						"athleteId": 0,
						"name": "Last 90 Days",
						"startDate": "2026-02-20T00:00:00",
						"endDate": "2026-05-21T00:00:00",
						"isSystem": true
					},
					"value": 3.95,
					"invalid": false,
					"rank": 1,
					"eventName": null
				}
			]
		}`)
	})

	ctx := context.Background()
	resp, err := client.Peaks.GetPersonalRecordWorkout(ctx, 456, 1001)
	if err != nil {
		t.Fatalf("Peaks.GetPersonalRecordWorkout returned error: %v", err)
	}

	if resp.WorkoutID != 1001 {
		t.Errorf("WorkoutID = %d, want 1001", resp.WorkoutID)
	}
	if resp.PersonalRecordCount != 1 {
		t.Errorf("PersonalRecordCount = %d, want 1", resp.PersonalRecordCount)
	}
	if len(resp.PersonalRecords) != 1 {
		t.Fatalf("PersonalRecords count = %d, want 1", len(resp.PersonalRecords))
	}
	if resp.PersonalRecords[0].Type != "Pr5Kilometer" {
		t.Errorf("PersonalRecord type = %s, want Pr5Kilometer", resp.PersonalRecords[0].Type)
	}
	if resp.PersonalRecords[0].TimeFrame.Name != "Last 90 Days" {
		t.Errorf("TimeFrame name = %s, want Last 90 Days", resp.PersonalRecords[0].TimeFrame.Name)
	}
}
