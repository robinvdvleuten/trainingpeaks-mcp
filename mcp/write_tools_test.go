package mcp

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/robinvdvleuten/trainingpeaks-mcp/api"
)

func TestCopyWorkoutPayload(t *testing.T) {
	t.Parallel()
	var source api.WorkoutSummary
	// Planned and completed fields as a real v6 workout returns them.
	if err := json.Unmarshal([]byte(`{
		"workoutId": 4092783080, "title": "RF25 (Foundation Run)", "workoutTypeValueId": 3, "workoutSubTypeId": 12,
		"totalTimePlanned": 0.6666666666666666, "distancePlanned": 8132, "tssPlanned": 42.45, "ifPlanned": 0.80,
		"description": "5:00 in Zone 1", "coachComments": "", "userTags": "Running",
		"startTimePlanned": "2026-12-09T07:30:00", "tssActual": 41.13, "distance": 8026.56, "heartRateAverage": 122,
		"structure": {"primaryLengthMetric": "duration", "structure": [{"type": "step"}]}
	}`), &source); err != nil {
		t.Fatal(err)
	}

	got, err := copyWorkoutPayload(&source, 456, "2030-01-02", "")
	if err != nil {
		t.Fatalf("copyWorkoutPayload returned error: %v", err)
	}
	gotJSON, _ := json.Marshal(got)
	var gotMap, want map[string]any
	_ = json.Unmarshal(gotJSON, &gotMap)
	_ = json.Unmarshal([]byte(`{
		"athleteId": 456, "workoutDay": "2030-01-02T00:00:00", "title": "RF25 (Foundation Run)",
		"workoutTypeValueId": 3, "workoutTypeFamilyId": 3, "workoutSubTypeId": 12,
		"totalTimePlanned": 0.6666666666666666, "distancePlanned": 8132, "tssPlanned": 42.45, "ifPlanned": 0.80,
		"description": "5:00 in Zone 1", "coachComments": "", "userTags": "Running",
		"startTimePlanned": "2030-01-02T07:30:00",
		"structure": "{\"primaryLengthMetric\":\"duration\",\"structure\":[{\"type\":\"step\"}]}"
	}`), &want)
	if !reflect.DeepEqual(gotMap, want) {
		t.Errorf("payload =\n%s\nwant no completed data, shifted start time and structure as a string", gotJSON)
	}

	renamed, _ := copyWorkoutPayload(&source, 456, "2030-01-02", "Copy")
	if renamed["title"] != "Copy" {
		t.Errorf("title = %v, want Copy", renamed["title"])
	}
	if _, err := copyWorkoutPayload(&source, 456, "2030/01/02", ""); err == nil {
		t.Error("bad date: error = nil")
	}
}

func TestLibraryItemPayload(t *testing.T) {
	t.Parallel()
	item := map[string]any{
		"exerciseLibraryItemId": float64(5), "itemName": "Tempo", "workoutTypeId": float64(3),
		"totalTimePlanned": 1.0, "tssPlanned": 70.0, "ifPlanned": nil, "description": "Steady",
		"structure": map[string]any{"structure": []any{}},
	}

	got, err := libraryItemPayload(item, 456, "2030-01-02")
	if err != nil {
		t.Fatalf("libraryItemPayload returned error: %v", err)
	}
	want := map[string]any{
		"athleteId": 456, "workoutDay": "2030-01-02T00:00:00", "title": "Tempo",
		"workoutTypeFamilyId": float64(3), "workoutTypeValueId": float64(3),
		"totalTimePlanned": 1.0, "tssPlanned": 70.0, "description": "Steady",
		"structure": `{"structure":[]}`,
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("payload = %v, want %v", got, want)
	}
}

func TestCreateWorkoutPayload(t *testing.T) {
	t.Parallel()
	dur := 90.0
	dist := 15.0
	tss := 75.0
	got, err := createWorkoutPayload(456, CreateWorkoutInput{
		Date:            "2030-05-10T07:30:00",
		Sport:           "Run",
		Title:           "Tempo Run",
		DurationMinutes: &dur,
		DistanceKm:      &dist,
		TSSPlanned:      &tss,
		Description:     "Warm up + 30m tempo",
		Structure:       map[string]any{"structure": []any{}},
	})
	if err != nil {
		t.Fatalf("createWorkoutPayload returned error: %v", err)
	}
	if got["workoutDay"] != "2030-05-10T00:00:00" {
		t.Errorf("workoutDay = %v, want 2030-05-10T00:00:00", got["workoutDay"])
	}
	if got["startTimePlanned"] != "2030-05-10T07:30:00" {
		t.Errorf("startTimePlanned = %v, want 2030-05-10T07:30:00", got["startTimePlanned"])
	}
	if got["workoutTypeValueId"] != 3 || got["workoutTypeFamilyId"] != 3 {
		t.Errorf("sport ids = (%v, %v), want (3, 3)", got["workoutTypeFamilyId"], got["workoutTypeValueId"])
	}
	if got["totalTimePlanned"] != 1.5 {
		t.Errorf("totalTimePlanned = %v, want 1.5", got["totalTimePlanned"])
	}
	if got["distancePlanned"] != 15000.0 {
		t.Errorf("distancePlanned = %v, want 15000", got["distancePlanned"])
	}
	if got["structure"] != `{"structure":[]}` {
		t.Errorf("structure = %v, want JSON string", got["structure"])
	}
	if _, err := createWorkoutPayload(456, CreateWorkoutInput{Date: "2030-05-10", Sport: "Quidditch", Title: "Bad"}); err == nil {
		t.Error("unknown sport: expected error")
	}
}
