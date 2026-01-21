package api

import (
	"context"
	"fmt"
	"net/http"
	"testing"
)

func TestPerformanceService_GetData(t *testing.T) {
	t.Parallel()
	client, mux, teardown := setup(t)
	defer teardown()

	mux.HandleFunc("/users/v3/user", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"user": {"userId": 123}, "athletes": [{"athleteId": 456}]}`)
	})

	mux.HandleFunc("/fitness/v1/athletes/456/reporting/performancedata/2025-01-01/2025-01-07", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "POST")
		fmt.Fprint(w, `[
			{"workoutDay": "2025-01-01T00:00:00", "ctl": 50.5, "atl": 45.2, "tsb": 5.3, "tssActual": 75},
			{"workoutDay": "2025-01-02T00:00:00", "ctl": 51.0, "atl": 48.0, "tsb": 3.0, "tssActual": 100}
		]`)
	})

	ctx := context.Background()
	metrics, err := client.Performance.GetData(ctx, "2025-01-01", "2025-01-07")
	if err != nil {
		t.Fatalf("Performance.GetData returned error: %v", err)
	}

	if len(metrics) != 2 {
		t.Fatalf("Performance.GetData returned %d items, want 2", len(metrics))
	}

	if metrics[0].Date != "2025-01-01" {
		t.Errorf("First metric date = %s, want 2025-01-01", metrics[0].Date)
	}
	if metrics[0].CTL != 50.5 {
		t.Errorf("First metric CTL = %f, want 50.5", metrics[0].CTL)
	}
	if metrics[0].ATL != 45.2 {
		t.Errorf("First metric ATL = %f, want 45.2", metrics[0].ATL)
	}
	if metrics[0].TSB != 5.3 {
		t.Errorf("First metric TSB = %f, want 5.3", metrics[0].TSB)
	}
}

func TestPerformanceService_GetData_WrappedResponse(t *testing.T) {
	t.Parallel()
	client, mux, teardown := setup(t)
	defer teardown()

	mux.HandleFunc("/users/v3/user", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"user": {"userId": 123}, "athletes": [{"athleteId": 456}]}`)
	})

	mux.HandleFunc("/fitness/v1/athletes/456/reporting/performancedata/2025-01-01/2025-01-07", func(w http.ResponseWriter, r *http.Request) {
		// API sometimes returns wrapped response
		fmt.Fprint(w, `{
			"data": [
				{"workoutDay": "2025-01-01", "ctl": 50, "atl": 45, "tsb": 5}
			]
		}`)
	})

	ctx := context.Background()
	metrics, err := client.Performance.GetData(ctx, "2025-01-01", "2025-01-07")
	if err != nil {
		t.Fatalf("Performance.GetData returned error: %v", err)
	}

	if len(metrics) != 1 {
		t.Fatalf("Performance.GetData returned %d items, want 1", len(metrics))
	}
}

func TestPerformanceService_GetData_StringValues(t *testing.T) {
	t.Parallel()
	client, mux, teardown := setup(t)
	defer teardown()

	mux.HandleFunc("/users/v3/user", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"user": {"userId": 123}, "athletes": [{"athleteId": 456}]}`)
	})

	mux.HandleFunc("/fitness/v1/athletes/456/reporting/performancedata/2025-01-01/2025-01-07", func(w http.ResponseWriter, r *http.Request) {
		// API sometimes returns string values
		fmt.Fprint(w, `[
			{"workoutDay": "2025-01-01", "ctl": "50.5", "atl": "45.2", "tsb": "5.3"}
		]`)
	})

	ctx := context.Background()
	metrics, err := client.Performance.GetData(ctx, "2025-01-01", "2025-01-07")
	if err != nil {
		t.Fatalf("Performance.GetData returned error: %v", err)
	}

	if metrics[0].CTL != 50.5 {
		t.Errorf("CTL = %f, want 50.5 (parsed from string)", metrics[0].CTL)
	}
}

func TestPerformanceService_GetData_NaNValues(t *testing.T) {
	t.Parallel()
	client, mux, teardown := setup(t)
	defer teardown()

	mux.HandleFunc("/users/v3/user", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"user": {"userId": 123}, "athletes": [{"athleteId": 456}]}`)
	})

	mux.HandleFunc("/fitness/v1/athletes/456/reporting/performancedata/2025-01-01/2025-01-07", func(w http.ResponseWriter, r *http.Request) {
		// API returns NaN for metrics without enough history
		fmt.Fprint(w, `[
			{"workoutDay": "2025-01-01", "ctl": "NaN", "atl": "NaN", "tsb": "NaN", "tssActual": 50}
		]`)
	})

	ctx := context.Background()
	metrics, err := client.Performance.GetData(ctx, "2025-01-01", "2025-01-07")
	if err != nil {
		t.Fatalf("Performance.GetData returned error: %v", err)
	}

	// NaN values should be converted to 0
	if metrics[0].CTL != 0 {
		t.Errorf("CTL = %f, want 0 (NaN converted)", metrics[0].CTL)
	}
	if metrics[0].ATL != 0 {
		t.Errorf("ATL = %f, want 0 (NaN converted)", metrics[0].ATL)
	}
	if metrics[0].TSB != 0 {
		t.Errorf("TSB = %f, want 0 (NaN converted)", metrics[0].TSB)
	}
}
