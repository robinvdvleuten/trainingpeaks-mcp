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

	mux.HandleFunc("/fitness/v1/athletes/456/reporting/performancedata/2025-01-01/2025-01-07", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "POST")
		fmt.Fprint(w, `[
			{"workoutDay": "2025-01-01T00:00:00", "ctl": 50.5, "atl": 45.2, "tsb": 5.3, "tssActual": 75},
			{"workoutDay": "2025-01-02T00:00:00", "ctl": 51.0, "atl": 48.0, "tsb": 3.0, "tssActual": 100}
		]`)
	})

	ctx := context.Background()
	resp, err := client.Performance.GetData(ctx, 456, "2025-01-01", "2025-01-07")
	if err != nil {
		t.Fatalf("Performance.GetData returned error: %v", err)
	}

	if len(resp.Data) != 2 {
		t.Fatalf("Performance.GetData returned %d items, want 2", len(resp.Data))
	}

	if resp.Data[0]["workoutDay"] != "2025-01-01T00:00:00" {
		t.Errorf("First workoutDay = %s, want 2025-01-01T00:00:00", resp.Data[0]["workoutDay"])
	}
	if resp.Data[0]["ctl"] != 50.5 {
		t.Errorf("First metric CTL = %v, want 50.5", resp.Data[0]["ctl"])
	}
	if resp.Data[0]["atl"] != 45.2 {
		t.Errorf("First metric ATL = %v, want 45.2", resp.Data[0]["atl"])
	}
	if resp.Data[0]["tsb"] != 5.3 {
		t.Errorf("First metric TSB = %v, want 5.3", resp.Data[0]["tsb"])
	}
}

func TestPerformanceService_GetData_WrappedResponse(t *testing.T) {
	t.Parallel()
	client, mux, teardown := setup(t)
	defer teardown()

	mux.HandleFunc("/fitness/v1/athletes/456/reporting/performancedata/2025-01-01/2025-01-07", func(w http.ResponseWriter, r *http.Request) {
		// API sometimes returns wrapped response
		fmt.Fprint(w, `{
			"data": [
				{"workoutDay": "2025-01-01", "ctl": 50, "atl": 45, "tsb": 5}
			]
		}`)
	})

	ctx := context.Background()
	resp, err := client.Performance.GetData(ctx, 456, "2025-01-01", "2025-01-07")
	if err != nil {
		t.Fatalf("Performance.GetData returned error: %v", err)
	}

	if len(resp.Data) != 1 {
		t.Fatalf("Performance.GetData returned %d items, want 1", len(resp.Data))
	}
}

func TestPerformanceService_GetData_StringValues(t *testing.T) {
	t.Parallel()
	client, mux, teardown := setup(t)
	defer teardown()

	mux.HandleFunc("/fitness/v1/athletes/456/reporting/performancedata/2025-01-01/2025-01-07", func(w http.ResponseWriter, r *http.Request) {
		// API sometimes returns string values
		fmt.Fprint(w, `[
			{"workoutDay": "2025-01-01", "ctl": "50.5", "atl": "45.2", "tsb": "5.3"}
		]`)
	})

	ctx := context.Background()
	resp, err := client.Performance.GetData(ctx, 456, "2025-01-01", "2025-01-07")
	if err != nil {
		t.Fatalf("Performance.GetData returned error: %v", err)
	}

	if resp.Data[0]["ctl"] != "50.5" {
		t.Errorf("CTL = %v, want 50.5 string", resp.Data[0]["ctl"])
	}
}

func TestPerformanceService_GetData_NaNValues(t *testing.T) {
	t.Parallel()
	client, mux, teardown := setup(t)
	defer teardown()

	mux.HandleFunc("/fitness/v1/athletes/456/reporting/performancedata/2025-01-01/2025-01-07", func(w http.ResponseWriter, r *http.Request) {
		// API returns NaN for metrics without enough history
		fmt.Fprint(w, `[
			{"workoutDay": "2025-01-01", "ctl": "NaN", "atl": "NaN", "tsb": "NaN", "tssActual": 50}
		]`)
	})

	ctx := context.Background()
	resp, err := client.Performance.GetData(ctx, 456, "2025-01-01", "2025-01-07")
	if err != nil {
		t.Fatalf("Performance.GetData returned error: %v", err)
	}

	if resp.Data[0]["ctl"] != "NaN" {
		t.Errorf("CTL = %v, want NaN string", resp.Data[0]["ctl"])
	}
	if resp.Data[0]["atl"] != "NaN" {
		t.Errorf("ATL = %v, want NaN string", resp.Data[0]["atl"])
	}
	if resp.Data[0]["tsb"] != "NaN" {
		t.Errorf("TSB = %v, want NaN string", resp.Data[0]["tsb"])
	}
}
