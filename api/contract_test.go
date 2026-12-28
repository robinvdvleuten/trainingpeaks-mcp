package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"testing"
)

func goldenFixture(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", "golden", name+".json"))
	if err != nil {
		t.Fatalf("read golden fixture %s: %v", name, err)
	}
	return data
}

// TestGoldenFixturesContract replays scrubbed real TrainingPeaks payloads
// (generated from captures/trainingpeaks-readonly.har via cmd/redact-har)
// through the actual Client methods to guard against JSON key or numeric type
// regressions in CI.
func TestGoldenFixturesContract(t *testing.T) {
	t.Parallel()
	client, mux, teardown := setup(t)
	defer teardown()

	serve := func(pattern, fixture string) {
		body := goldenFixture(t, fixture)
		mux.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write(body)
		})
	}

	serve("/users/v3/user", "user")
	serve("/fitness/v6/workouttypes", "workout_types")
	serve("/fitness/v6/athletes/1001/workouts/2026-07-01/2026-07-19", "workouts_list")
	serve("/fitness/v6/athletes/1001/workouts/50001", "workout_single")
	serve("/fitness/v6/athletes/1001/workouts/50001/details", "workout_details")
	serve("/fitness/v6/athletes/1001/workouts/50001/detaildata", "workout_detail_data")
	serve("/fitness/v6/athletes/1001/events/2026-06-01/2026-10-25", "events_list")
	serve("/fitness/v6/athletes/1001/events/focusevent", "event_focus")
	serve("/fitness/v6/athletes/1001/events/nextplannedevent", "event_next")
	serve("/fitness/v1/athletes/1001/equipment", "equipment")
	serve("/fitness/v1/athletes/1001/settings", "settings")
	serve("/fitness/v1/athletes/1001/poollengthsettings", "pool_length_settings")
	serve("/fitness/v1/athletes/1001/reporting/performancedata/2026-07-01/2026-07-19", "performance_data")
	serve("/fitness/v1/athletes/1001/calendarNote/2026-06-01/2027-01-03", "calendar_notes")
	serve("/metrics/v3/athletes/1001/consolidatedtimedmetrics/2026-07-01/2026-07-19", "metrics")
	serve("/personalrecord/v2/athletes/1001/Run", "peaks_run")
	serve("/personalrecord/v2/athletes/1001/Bike", "peaks_bike")
	serve("/personalrecord/v2/athletes/1001/workouts/50001", "workout_prs")
	serve("/exerciselibrary/v2/libraries", "libraries")
	serve("/exerciselibrary/v2/libraries/8001/items", "library_items")

	ctx := context.Background()

	user, err := client.User.Get(ctx)
	assertNilError(t, err)
	if user.ID == 0 || user.AthleteID == 0 {
		t.Errorf("user decoded empty IDs: %+v", user)
	}

	types, err := client.Calendar.GetWorkoutTypes(ctx)
	assertNilError(t, err)
	if len(types) == 0 {
		t.Error("expected non-empty workout types")
	}

	workouts, err := client.Workouts.List(ctx, 1001, "2026-07-01", "2026-07-19")
	assertNilError(t, err)
	if len(workouts) == 0 || workouts[0].WorkoutID == 0 {
		t.Errorf("expected non-empty workouts with IDs, got %d", len(workouts))
	}

	workout, err := client.Workouts.Get(ctx, 1001, 50001)
	assertNilError(t, err)
	if workout.WorkoutID == 0 || workout.Sport == nil {
		t.Errorf("workout single missing fields: %+v", workout)
	}

	details, err := client.Workouts.GetDetails(ctx, 1001, 50001)
	assertNilError(t, err)
	if details == nil {
		t.Error("expected non-nil workout details")
	}

	detailData, err := client.Workouts.GetDetailData(ctx, 1001, 50001, true)
	assertNilError(t, err)
	if detailData.TotalStats == nil || len(detailData.LapStats) == 0 {
		t.Errorf("detaildata missing totalStats or lapsStats: totalStats=%v laps=%d", detailData.TotalStats != nil, len(detailData.LapStats))
	}
	if detailData.SampleList == nil || len(detailData.SampleList.Samples) == 0 {
		t.Errorf("detaildata missing samples when includeSamples=true")
	}

	events, err := client.Events.List(ctx, 1001, "2026-06-01", "2026-10-25")
	assertNilError(t, err)
	if len(events) == 0 || events[0].ID == 0 {
		t.Error("expected non-empty events")
	}

	focus, err := client.Events.GetFocusEvent(ctx, 1001)
	assertNilError(t, err)
	if focus.ID == 0 {
		t.Error("expected focus event ID")
	}

	next, err := client.Events.GetNextPlannedEvent(ctx, 1001)
	assertNilError(t, err)
	if next.ID == 0 {
		t.Error("expected next planned event ID")
	}

	gear, err := client.Equipment.List(ctx, 1001)
	assertNilError(t, err)
	if len(gear) == 0 || gear[0].Type == 0 || gear[0].ActualDistance == 0 {
		t.Errorf("equipment key mismatch (type/actualDistance): %+v", gear)
	}

	settings, err := client.Settings.Get(ctx, 1001)
	assertNilError(t, err)
	if settings.AthleteID == 0 {
		t.Error("expected settings athleteId")
	}

	pool, err := client.Settings.GetPoolLengthSettings(ctx, 1001)
	assertNilError(t, err)
	if len(pool) == 0 {
		t.Error("expected non-empty pool length settings")
	}

	perf, err := client.Performance.GetData(ctx, 1001, "2026-07-01", "2026-07-19", nil)
	assertNilError(t, err)
	if len(perf.Data) == 0 {
		t.Error("expected non-empty performance data")
	}

	notes, err := client.Calendar.GetNotes(ctx, 1001, "2026-06-01", "2027-01-03")
	assertNilError(t, err)
	if len(notes) == 0 || notes[0].ID == 0 {
		t.Error("expected non-empty calendar notes")
	}

	metrics, err := client.Metrics.GetConsolidatedTimedMetrics(ctx, 1001, "2026-07-01", "2026-07-19")
	assertNilError(t, err)
	if len(metrics) == 0 {
		t.Error("expected non-empty health metrics")
	}

	runPeaks, err := client.Peaks.Get(ctx, 1001, "Run", "speed5K", nil)
	assertNilError(t, err)
	if len(runPeaks) == 0 {
		t.Error("expected non-empty run peaks")
	}

	bikePeaks, err := client.Peaks.Get(ctx, 1001, "Bike", "power5min", nil)
	assertNilError(t, err)
	if len(bikePeaks) == 0 {
		t.Error("expected non-empty bike peaks")
	}

	prs, err := client.Peaks.GetPersonalRecordWorkout(ctx, 1001, 50001)
	assertNilError(t, err)
	if prs.WorkoutID == 0 {
		t.Error("expected workout PRs workoutId")
	}

	libs, err := client.Library.GetLibraries(ctx)
	assertNilError(t, err)
	if len(libs) == 0 {
		t.Error("expected non-empty libraries")
	}

	items, err := client.Library.GetLibraryItems(ctx, 8001)
	assertNilError(t, err)
	if len(items) == 0 {
		t.Error("expected non-empty library items")
	}
}

// TestLiveHARContract decodes every captured response in the local (git-ignored)
// captures/trainingpeaks-readonly.har against the real API structs. It skips
// cleanly in CI where the PII-bearing HAR is absent.
func TestLiveHARContract(t *testing.T) {
	t.Parallel()

	harPath := filepath.Join("..", "captures", "trainingpeaks-readonly.har")
	raw, err := os.ReadFile(harPath)
	if os.IsNotExist(err) {
		t.Skip("local captures/trainingpeaks-readonly.har not present; skipping live HAR contract check")
	}
	assertNilError(t, err)

	var har struct {
		Log struct {
			Entries []struct {
				Request struct {
					Method string `json:"method"`
					URL    string `json:"url"`
				} `json:"request"`
				Response struct {
					Status  int `json:"status"`
					Content struct {
						Text string `json:"text"`
					} `json:"content"`
				} `json:"response"`
			} `json:"entries"`
		} `json:"log"`
	}
	assertNilError(t, json.Unmarshal(raw, &har))

	reWorkoutsList := regexp.MustCompile(`^/fitness/v[67]/athletes/\d+/workouts/\d{4}-\d{2}-\d{2}/\d{4}-\d{2}-\d{2}$`)
	reWorkout := regexp.MustCompile(`^/fitness/v6/athletes/\d+/workouts/\d+$`)
	reDetails := regexp.MustCompile(`^/fitness/v6/athletes/\d+/workouts/\d+/details$`)
	reDetailData := regexp.MustCompile(`^/fitness/v6/athletes/\d+/workouts/\d+/detaildata$`)
	reEvents := regexp.MustCompile(`^/fitness/v6/athletes/\d+/events/\d{4}-\d{2}-\d{2}/\d{4}-\d{2}-\d{2}$`)
	reSingleEvent := regexp.MustCompile(`^/fitness/v6/athletes/\d+/events/(focusevent|nextplannedevent)$`)
	reEquipment := regexp.MustCompile(`^/fitness/v1/athletes/\d+/equipment$`)
	reSettings := regexp.MustCompile(`^/fitness/v1/athletes/\d+/settings$`)
	reNotes := regexp.MustCompile(`^/fitness/v[13]/athletes/\d+/calendarNote/\d{4}-\d{2}-\d{2}/\d{4}-\d{2}-\d{2}$`)
	rePerf := regexp.MustCompile(`^/fitness/v1/athletes/\d+/reporting/performancedata/\d{4}-\d{2}-\d{2}/\d{4}-\d{2}-\d{2}$`)
	reWorkoutPRs := regexp.MustCompile(`^/personalrecord/v2/athletes/\d+/workouts/\d+$`)

	checked := 0
	for _, entry := range har.Log.Entries {
		if entry.Response.Status != http.StatusOK || entry.Response.Content.Text == "" {
			continue
		}
		u, err := url.Parse(entry.Request.URL)
		if err != nil {
			continue
		}
		body := []byte(entry.Response.Content.Text)
		p := u.Path

		switch {
		case p == "/users/v3/user":
			var v userResponse
			assertNilError(t, json.Unmarshal(body, &v))
			if v.User.UserID == 0 {
				t.Errorf("%s: zero userId", p)
			}
			checked++
		case p == "/fitness/v6/workouttypes":
			var v []WorkoutType
			assertNilError(t, json.Unmarshal(body, &v))
			checked++
		case reWorkoutsList.MatchString(p):
			var v []WorkoutSummary
			assertNilError(t, json.Unmarshal(body, &v))
			checked++
		case reWorkout.MatchString(p):
			var v WorkoutSummary
			assertNilError(t, json.Unmarshal(body, &v))
			checked++
		case reDetails.MatchString(p):
			var v WorkoutDetails
			assertNilError(t, json.Unmarshal(body, &v))
			checked++
		case reDetailData.MatchString(p):
			var v WorkoutDetailData
			assertNilError(t, json.Unmarshal(body, &v))
			if v.TotalStats == nil || len(v.LapStats) == 0 {
				t.Errorf("%s: missing totalStats or lapsStats", p)
			}
			checked++
		case reEvents.MatchString(p):
			var v []RaceEvent
			assertNilError(t, json.Unmarshal(body, &v))
			checked++
		case reSingleEvent.MatchString(p):
			var v RaceEvent
			assertNilError(t, json.Unmarshal(body, &v))
			checked++
		case reEquipment.MatchString(p):
			var v []Equipment
			assertNilError(t, json.Unmarshal(body, &v))
			if len(v) > 0 && v[0].Type == 0 {
				t.Errorf("%s: equipment[0].Type decoded to 0", p)
			}
			checked++
		case reSettings.MatchString(p):
			var v AthleteSettings
			assertNilError(t, json.Unmarshal(body, &v))
			checked++
		case reNotes.MatchString(p):
			var v []CalendarNote
			assertNilError(t, json.Unmarshal(body, &v))
			checked++
		case rePerf.MatchString(p):
			var v []PerformanceDataPoint
			assertNilError(t, json.Unmarshal(body, &v))
			checked++
		case reWorkoutPRs.MatchString(p):
			var v PersonalRecordWorkout
			assertNilError(t, json.Unmarshal(body, &v))
			checked++
		}
	}

	if checked < 10 {
		t.Errorf("expected at least 10 HAR entries checked, got %d", checked)
	}
}
