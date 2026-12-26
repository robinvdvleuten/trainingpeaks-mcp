package api

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"testing"
	"time"

	"golang.org/x/oauth2"
)

func TestPeaksService_Get(t *testing.T) {
	t.Parallel()
	client, mux, teardown := setup(t)
	defer teardown()

	mux.HandleFunc("/personalrecord/v2/athletes/456/Bike", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")

		if got := r.URL.Query().Get("prType"); got != "power5min" {
			t.Errorf("prType = %s, want power5min", got)
		}
		// startDate/endDate are always sent (defaulted when not supplied).
		if r.URL.Query().Get("startDate") == "" || r.URL.Query().Get("endDate") == "" {
			t.Errorf("startDate/endDate should be defaulted, got start=%q end=%q",
				r.URL.Query().Get("startDate"), r.URL.Query().Get("endDate"))
		}

		fmt.Fprint(w, `[
			{"rank": 1, "value": 350, "workoutId": 1001, "workoutTitle": "FTP Test", "workoutDate": "2025-01-15T00:00:00"}
		]`)
	})

	ctx := context.Background()
	peaks, err := client.Peaks.Get(ctx, 456, "Bike", "power5min", nil)
	if err != nil {
		t.Fatalf("Peaks.Get returned error: %v", err)
	}

	if len(peaks) != 1 {
		t.Fatalf("Peaks count = %d, want 1", len(peaks))
	}
	if peaks[0]["value"] != float64(350) {
		t.Errorf("Peak value = %v, want 350", peaks[0]["value"])
	}
}

func TestPeaksService_Get_WithOptions(t *testing.T) {
	t.Parallel()
	client, mux, teardown := setup(t)
	defer teardown()

	mux.HandleFunc("/personalrecord/v2/athletes/456/Bike", func(w http.ResponseWriter, r *http.Request) {
		// Bare dates are normalized with the T00:00:00 suffix the API expects.
		if got := r.URL.Query().Get("startDate"); got != "2025-01-01T00:00:00" {
			t.Errorf("startDate = %s, want 2025-01-01T00:00:00", got)
		}
		if got := r.URL.Query().Get("endDate"); got != "2025-01-31T00:00:00" {
			t.Errorf("endDate = %s, want 2025-01-31T00:00:00", got)
		}

		fmt.Fprint(w, `[
			{"rank": 1, "value": 350},
			{"rank": 2, "value": 340}
		]`)
	})

	ctx := context.Background()
	peaks, err := client.Peaks.Get(ctx, 456, "Bike", "power5min", &ListPeaksOptions{
		StartDate: "2025-01-01",
		EndDate:   "2025-01-31",
		Limit:     1,
	})
	if err != nil {
		t.Fatalf("Peaks.Get returned error: %v", err)
	}
	if len(peaks) != 1 {
		t.Errorf("limit not applied: got %d records, want 1", len(peaks))
	}
}

func TestPeaksService_GetAll(t *testing.T) {
	t.Parallel()
	client, mux, teardown := setup(t)
	defer teardown()

	// GetAll issues one request per bike PR type; return one record per call,
	// echoing the prType so we can assert the tagging and aggregation. The first
	// type answers after the second, so the order cannot come from the replies.
	secondDone := make(chan struct{})
	mux.HandleFunc("/personalrecord/v2/athletes/456/Bike", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		prType := r.URL.Query().Get("prType")
		switch prType {
		case prTypesBySport["bike"][0]:
			select {
			case <-secondDone:
			case <-r.Context().Done():
			}
		case prTypesBySport["bike"][1]:
			defer close(secondDone)
		}
		fmt.Fprintf(w, `[{"rank": 1, "value": 100, "sourcePrType": %q}]`, prType)
	})

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	peaks, err := client.Peaks.GetAll(ctx, 456, "Bike", nil)
	if err != nil {
		t.Fatalf("Peaks.GetAll returned error: %v", err)
	}

	if len(peaks) != len(prTypesBySport["bike"]) {
		t.Fatalf("Peaks count = %d, want %d (one per bike PR type)", len(peaks), len(prTypesBySport["bike"]))
	}
	for i, want := range prTypesBySport["bike"] {
		if peaks[i]["prType"] != want || peaks[i]["sourcePrType"] != want {
			t.Errorf("record %d = %v, want prType %s", i, peaks[i], want)
		}
	}
}

func TestPeaksService_GetAll_ErrorCancelsRest(t *testing.T) {
	t.Parallel()
	client, mux, teardown := setup(t)
	defer teardown()

	mux.HandleFunc("/personalrecord/v2/athletes/456/Bike", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("prType") == "power5min" {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		<-r.Context().Done() // answers only once the client gives up
	})

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_, err := client.Peaks.GetAll(ctx, 456, "Bike", nil)
	var apiErr *Error
	if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusInternalServerError {
		t.Errorf("GetAll error = %v, want the 500", err)
	}
}

func TestPeaksService_GetAll_UnsupportedSport(t *testing.T) {
	t.Parallel()
	client, _, teardown := setup(t)
	defer teardown()

	if _, err := client.Peaks.GetAll(context.Background(), 456, "Swim", nil); err == nil {
		t.Error("GetAll with unsupported sport should error")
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

type tokenSourceFunc func() (*oauth2.Token, error)

func (f tokenSourceFunc) Token() (*oauth2.Token, error) { return f() }

func TestPeaksService_GetAll_FailedLoginIsNotRepeated(t *testing.T) {
	t.Parallel()
	logins := 0
	client := NewClient(oauth2.ReuseTokenSource(nil, tokenSourceFunc(func() (*oauth2.Token, error) {
		logins++
		return nil, errors.New("login failed")
	})))

	if _, err := client.Peaks.GetAll(context.Background(), 456, "Run", nil); err == nil {
		t.Error("GetAll succeeded without a login")
	}
	if logins != 1 {
		t.Errorf("logins = %d, want 1", logins)
	}
}
