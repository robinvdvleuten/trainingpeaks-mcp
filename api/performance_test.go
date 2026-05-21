package api

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"testing"
)

func TestPerformanceService_GetData(t *testing.T) {
	t.Parallel()
	client, mux, teardown := setup(t)
	defer teardown()

	mux.HandleFunc("/fitness/v1/athletes/456/reporting/performancedata/2025-01-01/2025-01-07", func(w http.ResponseWriter, r *http.Request) {
		testPerformanceDataRequest(t, r)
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

	if resp.Data[0].WorkoutDay != "2025-01-01T00:00:00" {
		t.Errorf("First workoutDay = %s, want 2025-01-01T00:00:00", resp.Data[0].WorkoutDay)
	}
	if resp.Data[0].CTL == nil || *resp.Data[0].CTL != 50.5 {
		t.Errorf("First metric CTL = %v, want 50.5", resp.Data[0].CTL)
	}
	if resp.Data[0].ATL == nil || *resp.Data[0].ATL != 45.2 {
		t.Errorf("First metric ATL = %v, want 45.2", resp.Data[0].ATL)
	}
	if resp.Data[0].TSB == nil || *resp.Data[0].TSB != 5.3 {
		t.Errorf("First metric TSB = %v, want 5.3", resp.Data[0].TSB)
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

	if resp.Data[0].CTL == nil || *resp.Data[0].CTL != 50.5 {
		t.Errorf("CTL = %v, want 50.5", resp.Data[0].CTL)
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

	if resp.Data[0].CTL != nil {
		t.Errorf("CTL = %v, want nil for NaN", resp.Data[0].CTL)
	}
	if resp.Data[0].ATL != nil {
		t.Errorf("ATL = %v, want nil for NaN", resp.Data[0].ATL)
	}
	if resp.Data[0].TSB != nil {
		t.Errorf("TSB = %v, want nil for NaN", resp.Data[0].TSB)
	}
	if resp.Data[0].Raw["ctl"] != "NaN" {
		t.Errorf("raw CTL = %v, want NaN", resp.Data[0].Raw["ctl"])
	}
}

func TestPerformanceService_GetData_CapturedFiniteValues(t *testing.T) {
	t.Parallel()
	client, mux, teardown := setup(t)
	defer teardown()

	mux.HandleFunc("/fitness/v1/athletes/456/reporting/performancedata/2026-04-06/2026-08-30", func(w http.ResponseWriter, r *http.Request) {
		testPerformanceDataRequest(t, r)
		fmt.Fprint(w, `[
			{"workoutDay":"2026-05-20T00:00:00","tssActual":48.17,"tssPlanned":0.0,"ctl":47.07111002032152,"atl":30.511518629221946,"tsb":19.475869424936278,"ifActual":0.87075796106624026,"ifPlanned":0.0}
		]`)
	})

	ctx := context.Background()
	resp, err := client.Performance.GetData(ctx, 456, "2026-04-06", "2026-08-30")
	if err != nil {
		t.Fatalf("Performance.GetData returned error: %v", err)
	}

	if len(resp.Data) != 1 {
		t.Fatalf("Performance.GetData returned %d items, want 1", len(resp.Data))
	}
	point := resp.Data[0]
	if point.CTL == nil || *point.CTL != 47.07111002032152 {
		t.Errorf("CTL = %v, want captured finite value", point.CTL)
	}
	if point.ATL == nil || *point.ATL != 30.511518629221946 {
		t.Errorf("ATL = %v, want captured finite value", point.ATL)
	}
	if point.TSB == nil || *point.TSB != 19.475869424936278 {
		t.Errorf("TSB = %v, want captured finite value", point.TSB)
	}
}

func TestPerformanceService_GetData_CustomConstants(t *testing.T) {
	t.Parallel()
	client, mux, teardown := setup(t)
	defer teardown()

	mux.HandleFunc("/fitness/v1/athletes/456/reporting/performancedata/2025-01-01/2025-01-07", func(w http.ResponseWriter, r *http.Request) {
		testPerformanceDataRequestWithConstants(t, r, 10, 50)
		fmt.Fprint(w, `[]`)
	})

	ctx := context.Background()
	_, err := client.Performance.GetData(ctx, 456, "2025-01-01", "2025-01-07", &PerformanceDataOptions{
		ATLConstant: 10,
		CTLConstant: 50,
	})
	if err != nil {
		t.Fatalf("Performance.GetData returned error: %v", err)
	}
}

func testPerformanceDataRequest(t *testing.T, r *http.Request) {
	t.Helper()
	testPerformanceDataRequestWithConstants(t, r, 7, 42)
}

func testPerformanceDataRequestWithConstants(t *testing.T, r *http.Request, atlConstant, ctlConstant int) {
	t.Helper()
	testMethod(t, r, "POST")
	body, err := io.ReadAll(r.Body)
	if err != nil {
		t.Fatalf("read request body: %v", err)
	}

	var got performanceDataRequest
	if err := json.Unmarshal(body, &got); err != nil {
		t.Fatalf("decode request body %s: %v", body, err)
	}

	want := performanceDataRequest{
		ATLConstant:  atlConstant,
		ATLStart:     0,
		CTLConstant:  ctlConstant,
		CTLStart:     0,
		WorkoutTypes: []int{},
	}
	if got.ATLConstant != want.ATLConstant ||
		got.ATLStart != want.ATLStart ||
		got.CTLConstant != want.CTLConstant ||
		got.CTLStart != want.CTLStart ||
		len(got.WorkoutTypes) != 0 {
		t.Fatalf("request body = %+v, want %+v", got, want)
	}
}
