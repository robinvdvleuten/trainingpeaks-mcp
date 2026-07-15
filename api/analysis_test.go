package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"golang.org/x/oauth2"
)

func TestAnalysisService_GetWorkoutAnalysis(t *testing.T) {
	t.Parallel()
	client, mux, teardown := setupAnalysis(t)
	defer teardown()

	mux.HandleFunc("/workout-analysis/v1/analyze", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "POST")
		testHeader(t, r, "Authorization", "Bearer test-token")
		testHeader(t, r, "Content-Type", "application/json")
		testHeader(t, r, "Accept", "application/json, text/javascript, */*; q=0.01")
		testHeader(t, r, "Origin", "https://app.trainingpeaks.com")
		testHeader(t, r, "Referer", "https://app.trainingpeaks.com/")

		var body map[string]int
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatalf("decode body: %v", err)
		}
		if body["workoutId"] != 1001 {
			t.Errorf("workoutId = %d, want 1001", body["workoutId"])
		}
		if body["viewingPersonId"] != 456 {
			t.Errorf("viewingPersonId = %d, want 456", body["viewingPersonId"])
		}

		fmt.Fprint(w, `{
			"workoutId": 1001,
			"startTimestamp": "2026-05-20T08:00:00Z",
			"stopTimestamp": "2026-05-20T09:00:00Z",
			"totals": [{"name": "Duration", "value": 3600, "unit": "s"}],
			"dataElements": [{
				"identifier": "power",
				"name": "Power",
				"unit": "W",
				"min": 0,
				"max": 410,
				"average": 297,
				"zones": [{"label": "Zone 4", "seconds": 600}]
			}],
			"lapData": [{"name": "Lap 1", "duration": 300, "avgPower": 280}],
			"lapColumns": [{"key": "avgPower", "label": "Avg Power"}],
			"data": [{"time": 0, "power": 250}, {"time": 1, "power": 260}]
		}`)
	})

	ctx := context.Background()
	analysis, err := client.Analysis.GetWorkoutAnalysis(ctx, 456, 1001)
	if err != nil {
		t.Fatalf("Analysis.GetWorkoutAnalysis returned error: %v", err)
	}

	if analysis.WorkoutID != 1001 {
		t.Errorf("WorkoutID = %d, want 1001", analysis.WorkoutID)
	}
	if analysis.StartTimestamp == nil || *analysis.StartTimestamp != "2026-05-20T08:00:00Z" {
		t.Errorf("StartTimestamp = %v, want 2026-05-20T08:00:00Z", analysis.StartTimestamp)
	}
	if len(analysis.Totals) != 1 || analysis.Totals[0].Name != "Duration" {
		t.Fatalf("Totals = %+v, want Duration total", analysis.Totals)
	}
	if len(analysis.DataChannels) != 1 || analysis.DataChannels[0].Name == nil || *analysis.DataChannels[0].Name != "Power" {
		t.Fatalf("DataChannels = %+v, want Power channel", analysis.DataChannels)
	}
	if len(analysis.LapData) != 1 || analysis.LapData[0]["name"] != "Lap 1" {
		t.Fatalf("LapData = %+v, want Lap 1", analysis.LapData)
	}
	if len(analysis.LapColumns) != 1 || analysis.LapColumns[0]["key"] != "avgPower" {
		t.Fatalf("LapColumns = %+v, want avgPower", analysis.LapColumns)
	}
	if analysis.TimeSeriesPoints != 2 {
		t.Errorf("TimeSeriesPoints = %d, want 2", analysis.TimeSeriesPoints)
	}
	if len(analysis.Data) != 0 {
		t.Errorf("Data length = %d, want 0 when time series is not requested", len(analysis.Data))
	}
}

func TestAnalysisService_GetWorkoutAnalysis_WithTimeSeries(t *testing.T) {
	t.Parallel()
	client, mux, teardown := setupAnalysis(t)
	defer teardown()

	mux.HandleFunc("/workout-analysis/v1/analyze", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "POST")
		fmt.Fprint(w, `{
			"workoutId": 1001,
			"data": [{"time": 0, "power": 250}, {"time": 1, "power": 260}]
		}`)
	})

	analysis, err := client.Analysis.GetWorkoutAnalysis(
		context.Background(),
		456,
		1001,
		WithWorkoutAnalysisTimeSeries(),
	)
	if err != nil {
		t.Fatalf("Analysis.GetWorkoutAnalysis returned error: %v", err)
	}

	if analysis.TimeSeriesPoints != 2 {
		t.Errorf("TimeSeriesPoints = %d, want 2", analysis.TimeSeriesPoints)
	}
	if len(analysis.Data) != 2 {
		t.Fatalf("Data length = %d, want 2", len(analysis.Data))
	}
	if analysis.Data[0]["power"] != float64(250) {
		t.Errorf("Data[0][power] = %v, want 250", analysis.Data[0]["power"])
	}
}

func TestAnalysisService_GetWorkoutAnalysis_WithFilteredTimeSeries(t *testing.T) {
	t.Parallel()
	client, mux, teardown := setupAnalysis(t)
	defer teardown()

	mux.HandleFunc("/workout-analysis/v1/analyze", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "POST")
		fmt.Fprint(w, `{
			"workoutId": 1001,
			"data": [
				{"time": 0, "Power": 250, "HeartRate": 140, "Cadence": 90},
				{"time": 1, "Power": 260, "HeartRate": 141, "Cadence": 91}
			]
		}`)
	})

	analysis, err := client.Analysis.GetWorkoutAnalysis(
		context.Background(),
		456,
		1001,
		WithWorkoutAnalysisTimeSeries("Power"),
	)
	if err != nil {
		t.Fatalf("Analysis.GetWorkoutAnalysis returned error: %v", err)
	}

	if analysis.TimeSeriesPoints != 2 {
		t.Errorf("TimeSeriesPoints = %d, want 2", analysis.TimeSeriesPoints)
	}
	if len(analysis.Data) != 2 {
		t.Fatalf("Data length = %d, want 2", len(analysis.Data))
	}
	if analysis.Data[0]["time"] != float64(0) {
		t.Errorf("Data[0][time] = %v, want 0", analysis.Data[0]["time"])
	}
	if analysis.Data[0]["Power"] != float64(250) {
		t.Errorf("Data[0][Power] = %v, want 250", analysis.Data[0]["Power"])
	}
	if _, ok := analysis.Data[0]["HeartRate"]; ok {
		t.Errorf("Data[0] includes HeartRate, want filtered out")
	}
	if _, ok := analysis.Data[0]["Cadence"]; ok {
		t.Errorf("Data[0] includes Cadence, want filtered out")
	}
}

func TestAnalysisService_GetWorkoutAnalysis_Error(t *testing.T) {
	t.Parallel()
	client, mux, teardown := setupAnalysis(t)
	defer teardown()

	mux.HandleFunc("/workout-analysis/v1/analyze", func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, `{"message":"analysis failed"}`, http.StatusBadGateway)
	})

	_, err := client.Analysis.GetWorkoutAnalysis(context.Background(), 456, 1001)
	if err == nil {
		t.Fatal("Analysis.GetWorkoutAnalysis error = nil, want error")
	}
}

func TestAnalysisService_GetWorkoutAnalysis_NotFound(t *testing.T) {
	t.Parallel()
	client, mux, teardown := setupAnalysis(t)
	defer teardown()

	mux.HandleFunc("/workout-analysis/v1/analyze", func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "not found", http.StatusNotFound)
	})

	_, err := client.Analysis.GetWorkoutAnalysis(context.Background(), 456, 1001)
	if err == nil {
		t.Fatal("expected error for 404 analysis, got nil")
	}
	// A raw "api: 404 Not Found" reads like a broken tool; the message should
	// explain that the workout simply has no analysis.
	if got := err.Error(); !strings.Contains(got, "no analysis available for workout 1001") {
		t.Errorf("error = %q, want a friendly 'no analysis available' message", got)
	}
}

func setupAnalysis(t *testing.T) (*Client, *http.ServeMux, func()) {
	t.Helper()

	mux := http.NewServeMux()
	server := httptest.NewServer(mux)

	client, err := NewClient(
		WithToken(&oauth2.Token{AccessToken: "test-token"}),
		WithBaseURL(server.URL),
		WithAnalysisBaseURL(server.URL),
	)
	if err != nil {
		server.Close()
		t.Fatalf("Failed to create client: %v", err)
	}

	return client, mux, server.Close
}
