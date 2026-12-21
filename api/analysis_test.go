package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"
)

// Payloads below are trimmed from live v2 responses (2026-12-21, a Stryd run);
// keys and value shapes are copied verbatim, including a developer-field channel.
const (
	analysisSummaryJSON = `{
		"startTimestamp": "2026-12-19T15:23:50",
		"data": {
			"TotalElapsedTime": {"friendlyName": "Elapsed time", "value": 2355, "type": "time"},
			"NormalizedPower": {"friendlyName": "NP", "value": 312, "unit": "W", "type": "number"}
		}
	}`
	analysisChartsJSON = `{
		"metadata": {
			"HeartRate": {"friendlyName": "Heart Rate", "unit": "bpm", "minimum": 0, "maximum": 128, "average": 122,
				"zones": [{"label": "Zone 1", "min": 119, "max": 134}], "origin": "Native"},
			"35b80e2c1a393007": {"friendlyName": "Stryd Humidity", "unit": "%", "minimum": 0, "maximum": 68, "average": 63, "origin": "Developer"}
		},
		"data": [
			{"time": 0, "Power": 250, "HeartRate": 110, "Cadence": 164},
			{"time": 1, "Power": 260, "HeartRate": 111, "Cadence": 165}
		]
	}`
	analysisLapsJSON = `{
		"columnMetadata": {
			"Name": {"friendlyName": "Name", "type": "string"},
			"AveragePace": {"friendlyName": "Avg pace", "type": "pace", "unit": "min/km"}
		},
		"data": [{"id": 0, "startOffsetSeconds": 0, "stopOffsetSeconds": 300, "Name": "Lap 1", "Source": "Device", "AveragePace": 331}],
		"lapDetectionState": {"climbsDetected": false},
		"lapSources": {"Device": 1}
	}`
)

// handleAnalysis serves the three v2 endpoints; a nil payload responds 404.
func handleAnalysis(t *testing.T, mux *http.ServeMux, summary, charts, laps *string) {
	t.Helper()
	for path, payload := range map[string]*string{"summary": summary, "charts": charts, "laps": laps} {
		mux.HandleFunc("/workout-analysis/v2/analyze/"+path, func(w http.ResponseWriter, r *http.Request) {
			testMethod(t, r, "POST")
			testHeader(t, r, "Authorization", "Bearer test-token")
			testHeader(t, r, "Origin", "https://app.trainingpeaks.com")
			testHeader(t, r, "Referer", "https://app.trainingpeaks.com/")

			var body map[string]int
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Fatalf("decode body: %v", err)
			}
			if len(body) != 1 || body["workoutId"] != 1001 {
				t.Errorf("%s body = %v, want only workoutId 1001", path, body)
			}
			if payload == nil {
				http.Error(w, "not found", http.StatusNotFound)
				return
			}
			fmt.Fprint(w, *payload)
		})
	}
}

func TestAnalysisService_GetWorkoutAnalysis(t *testing.T) {
	t.Parallel()
	client, mux, teardown := setup(t)
	defer teardown()
	handleAnalysis(t, mux, Ptr(analysisSummaryJSON), Ptr(analysisChartsJSON), Ptr(analysisLapsJSON))

	analysis, err := client.Analysis.GetWorkoutAnalysis(context.Background(), 456, 1001, false, nil)
	if err != nil {
		t.Fatalf("GetWorkoutAnalysis returned error: %v", err)
	}

	if analysis.WorkoutID != 1001 {
		t.Errorf("WorkoutID = %d, want 1001", analysis.WorkoutID)
	}
	if analysis.StartTimestamp == nil || *analysis.StartTimestamp != "2026-12-19T15:23:50" {
		t.Errorf("StartTimestamp = %v", analysis.StartTimestamp)
	}

	wantTotals := []AnalysisTotal{
		{Identifier: "NormalizedPower", Name: "NP", Value: float64(312), Unit: "W", Type: "number"},
		{Identifier: "TotalElapsedTime", Name: "Elapsed time", Value: float64(2355), Type: "time"},
	}
	if fmt.Sprint(analysis.Totals) != fmt.Sprint(wantTotals) {
		t.Errorf("Totals = %+v, want %+v", analysis.Totals, wantTotals)
	}

	if len(analysis.DataChannels) != 2 {
		t.Fatalf("DataChannels = %+v, want 2", analysis.DataChannels)
	}
	dev, hr := analysis.DataChannels[0], analysis.DataChannels[1]
	if dev.Identifier != "35b80e2c1a393007" || dev.Name != "Stryd Humidity" {
		t.Errorf("developer channel = %+v", dev)
	}
	if hr.Identifier != "HeartRate" || hr.Unit != "bpm" || hr.Average == nil || *hr.Average != 122 || len(hr.Zones) != 1 {
		t.Errorf("HeartRate channel = %+v", hr)
	}

	if len(analysis.LapData) != 1 || analysis.LapData[0]["Name"] != "Lap 1" {
		t.Errorf("LapData = %+v", analysis.LapData)
	}
	if len(analysis.LapColumns) != 2 || analysis.LapColumns[0]["identifier"] != "AveragePace" || analysis.LapColumns[0]["unit"] != "min/km" {
		t.Errorf("LapColumns = %+v", analysis.LapColumns)
	}

	if analysis.TimeSeriesPoints != 2 {
		t.Errorf("TimeSeriesPoints = %d, want 2", analysis.TimeSeriesPoints)
	}
	if len(analysis.Data) != 0 {
		t.Errorf("Data length = %d, want 0 when time series is not requested", len(analysis.Data))
	}
}

func TestAnalysisService_GetWorkoutAnalysis_WithFilteredTimeSeries(t *testing.T) {
	t.Parallel()
	client, mux, teardown := setup(t)
	defer teardown()
	handleAnalysis(t, mux, Ptr(analysisSummaryJSON), Ptr(analysisChartsJSON), Ptr(analysisLapsJSON))

	analysis, err := client.Analysis.GetWorkoutAnalysis(context.Background(), 456, 1001, false, []string{"power"})
	if err != nil {
		t.Fatalf("GetWorkoutAnalysis returned error: %v", err)
	}

	if len(analysis.Data) != 2 {
		t.Fatalf("Data length = %d, want 2", len(analysis.Data))
	}
	if got := analysis.Data[1]; len(got) != 2 || got["time"] != float64(1) || got["Power"] != float64(260) {
		t.Errorf("Data[1] = %v, want only time and Power", got)
	}
}

func TestAnalysisService_GetWorkoutAnalysis_WithoutChartsOrLaps(t *testing.T) {
	t.Parallel()
	client, mux, teardown := setup(t)
	defer teardown()
	handleAnalysis(t, mux, Ptr(analysisSummaryJSON), nil, nil)

	analysis, err := client.Analysis.GetWorkoutAnalysis(context.Background(), 456, 1001, true, nil)
	if err != nil {
		t.Fatalf("GetWorkoutAnalysis returned error: %v", err)
	}
	if len(analysis.Totals) != 2 || len(analysis.DataChannels) != 0 || len(analysis.LapData) != 0 || analysis.TimeSeriesPoints != 0 {
		t.Errorf("analysis = %+v, want totals only", analysis)
	}
}

func TestAnalysisService_GetWorkoutAnalysis_Error(t *testing.T) {
	t.Parallel()
	client, mux, teardown := setup(t)
	defer teardown()
	mux.HandleFunc("/workout-analysis/v2/analyze/summary", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, analysisSummaryJSON)
	})
	mux.HandleFunc("/workout-analysis/v2/analyze/charts", func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, `{"message":"analysis failed"}`, http.StatusBadGateway)
	})

	// Only a 404 on charts/laps means "no data"; anything else must surface.
	if _, err := client.Analysis.GetWorkoutAnalysis(context.Background(), 456, 1001, false, nil); err == nil {
		t.Fatal("GetWorkoutAnalysis error = nil, want error for a 502 on charts")
	}
}

func TestAnalysisService_GetWorkoutAnalysis_NotFound(t *testing.T) {
	t.Parallel()
	client, mux, teardown := setup(t)
	defer teardown()
	handleAnalysis(t, mux, nil, nil, nil)

	_, err := client.Analysis.GetWorkoutAnalysis(context.Background(), 456, 1001, false, nil)
	if err == nil {
		t.Fatal("expected error for 404 analysis, got nil")
	}
	// A raw "api: 404 Not Found" reads like a broken tool; the message should
	// explain that the workout simply has no analysis.
	if got := err.Error(); !strings.Contains(got, "no analysis available for workout 1001") {
		t.Errorf("error = %q, want a friendly 'no analysis available' message", got)
	}
}
