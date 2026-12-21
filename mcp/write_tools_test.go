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
