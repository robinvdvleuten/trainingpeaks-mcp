package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"golang.org/x/oauth2"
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

type tokenFunc func() (*oauth2.Token, error)

func (f tokenFunc) Token() (*oauth2.Token, error) { return f() }

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func analysisService(token tokenFunc, rt roundTripFunc) *AnalysisService {
	return &AnalysisService{client: &httpClient{client: &http.Client{Transport: rt}, tokenSource: token, logger: slog.New(slog.DiscardHandler)}}
}

func testToken() (*oauth2.Token, error) { return &oauth2.Token{AccessToken: "t"}, nil }

// Charts and laps must start together and only after summary succeeded, and
// every mix of statuses must give the result of asking one by one, whichever
// of the two answers first.
func TestAnalysisService_GetWorkoutAnalysis_Requests(t *testing.T) {
	t.Parallel()
	bodies := map[string]string{"summary": analysisSummaryJSON, "charts": analysisChartsJSON, "laps": analysisLapsJSON}
	synctest.Test(t, func(t *testing.T) {
		for _, sum := range []int{200, 404, 502} {
			for _, charts := range []int{200, 404, 502} {
				for _, laps := range []int{200, 404, 502} {
					for _, chartsFirst := range []bool{true, false} {
						name := fmt.Sprintf("summary %d charts %d laps %d chartsFirst %v", sum, charts, laps, chartsFirst)
						status := map[string]int{"summary": sum, "charts": charts, "laps": laps}
						delay := map[string]time.Duration{"summary": 3 * time.Second, "charts": 2 * time.Second, "laps": time.Second}
						if chartsFirst {
							delay["charts"], delay["laps"] = delay["laps"], delay["charts"]
						}
						start := time.Now()
						var requests atomic.Int64
						svc := analysisService(testToken, func(r *http.Request) (*http.Response, error) {
							requests.Add(1)
							path := r.URL.Path[strings.LastIndex(r.URL.Path, "/")+1:]
							if at := time.Since(start); path != "summary" && at != delay["summary"] {
								t.Errorf("%s: %s started after %v, want right after summary", name, path, at)
							}
							select {
							case <-time.After(delay[path]):
							case <-r.Context().Done():
								return nil, r.Context().Err()
							}
							body := ""
							if status[path] == 200 {
								body = bodies[path]
							}
							return &http.Response{StatusCode: status[path], Body: io.NopCloser(strings.NewReader(body)), Request: r}, nil
						})

						got, err := svc.GetWorkoutAnalysis(t.Context(), 456, 1001, true, nil)
						wantRequests := int64(3)
						if sum != 200 {
							wantRequests = 1
						}
						if n := requests.Load(); n != wantRequests {
							t.Errorf("%s: %d requests, want %d", name, n, wantRequests)
						}
						var apiErr *Error
						switch {
						case sum == 404:
							if err == nil || err.Error() != "no analysis available for workout 1001" {
								t.Errorf("%s: error = %v, want no analysis available", name, err)
							}
						case sum == 502 || charts == 502 || laps == 502:
							if !errors.As(err, &apiErr) || apiErr.StatusCode != 502 {
								t.Errorf("%s: error = %v, want the 502", name, err)
							}
						case err != nil:
							t.Errorf("%s: error = %v", name, err)
						case len(got.Totals) != 2 || (len(got.Data) == 2) != (charts == 200) || (len(got.LapData) == 1) != (laps == 200):
							t.Errorf("%s: analysis = %+v", name, got)
						}
					}
				}
			}
		}
	})
}

func TestAnalysisService_GetWorkoutAnalysis_Cancelled(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		svc := analysisService(testToken, func(r *http.Request) (*http.Response, error) {
			if strings.HasSuffix(r.URL.Path, "/summary") {
				return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(analysisSummaryJSON)), Request: r}, nil
			}
			<-r.Context().Done()
			return nil, r.Context().Err()
		})
		ctx, cancel := context.WithTimeout(t.Context(), time.Second)
		defer cancel()
		start := time.Now()
		_, err := svc.GetWorkoutAnalysis(ctx, 456, 1001, false, nil)
		if !errors.Is(err, context.DeadlineExceeded) || time.Since(start) != time.Second {
			t.Errorf("error = %v after %v, want deadline exceeded after 1s", err, time.Since(start))
		}
	})
}

// A login can take a minute in a browser, so a failing one must not run once
// per request.
func TestAnalysisService_GetWorkoutAnalysis_LogsInOnce(t *testing.T) {
	t.Parallel()
	logins := 0
	svc := analysisService(func() (*oauth2.Token, error) { logins++; return nil, errors.New("login failed") }, nil)
	_, err := svc.GetWorkoutAnalysis(context.Background(), 456, 1001, false, nil)
	if err == nil || err.Error() != "get token: login failed" || logins != 1 {
		t.Errorf("error = %v after %d logins, want get token: login failed after 1", err, logins)
	}
}
