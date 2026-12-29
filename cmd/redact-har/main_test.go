package main

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestClassify(t *testing.T) {
	t.Parallel()

	tests := []struct {
		method string
		url    string
		want   string
	}{
		{"GET", "https://tpapi.trainingpeaks.com/users/v3/user", "user"},
		{"GET", "https://tpapi.trainingpeaks.com/fitness/v6/workouttypes", "workout_types"},
		{"GET", "https://tpapi.trainingpeaks.com/fitness/v6/athletes/42/workouts/2026-07-01/2026-07-19", "workouts_list"},
		{"GET", "https://tpapi.trainingpeaks.com/fitness/v6/athletes/42/workouts/999/detaildata", "workout_detail_data"},
		{"POST", "https://tpapi.trainingpeaks.com/fitness/v1/athletes/42/reporting/performancedata/2026-07-01/2026-07-19", "performance_data"},
		{"GET", "https://tpapi.trainingpeaks.com/personalrecord/v2/athletes/42/Run?prType=speed5K", "peaks_run"},
		{"DELETE", "https://tpapi.trainingpeaks.com/fitness/v6/athletes/42/workouts/999", ""},
	}
	for _, tt := range tests {
		if got := classify(tt.method, tt.url); got != tt.want {
			t.Errorf("classify(%s, %s) = %q, want %q", tt.method, tt.url, got, tt.want)
		}
	}
}

func TestRedactValue_ScrubsPIIAndPreservesStructure(t *testing.T) {
	t.Parallel()

	input := map[string]any{
		"userId":             float64(4336532),
		"email":              "real.person@private.org",
		"firstName":          "RealFirst",
		"lastName":           "RealLast",
		"commenterName":      "Real Coach",
		"commenterPersonId":  float64(4336532),
		"workoutsOnly":       "SECRET_CAL_TOKEN",
		"userIdentifierHash": "SECRET_HASH",
		"boundingBox":        []any{[]any{52.37, 4.89}, []any{52.38, 4.90}},
		"positionLat":        map[string]any{"avg": 52.37, "min": 52.36, "max": 52.38},
		"nestedFreeText":     "reach me at leaked@secret.io",
		"samples":            []any{1.0, 2.0, 3.0, 4.0, 5.0},
	}

	got := redactValue("workout_detail_data", "", input)
	raw, err := json.Marshal(got)
	if err != nil {
		t.Fatalf("marshal redacted: %v", err)
	}
	s := string(raw)

	for _, forbidden := range []string{
		"real.person@private.org",
		"RealFirst",
		"RealLast",
		"Real Coach",
		"4336532",
		"SECRET_CAL_TOKEN",
		"SECRET_HASH",
		"52.37",
		"4.89",
		"leaked@secret.io",
	} {
		if strings.Contains(s, forbidden) {
			t.Errorf("redacted output leaked %q:\n%s", forbidden, s)
		}
	}

	m := got.(map[string]any)
	if samples := m["samples"].([]any); len(samples) != 3 {
		t.Errorf("samples length = %d, want 3 (bounded)", len(samples))
	}
}

func TestRedactValue_PreservesWorkoutTypeNames(t *testing.T) {
	t.Parallel()

	input := []any{
		map[string]any{"id": float64(2), "name": "Bike"},
		map[string]any{"id": float64(3), "name": "Run"},
	}
	got := redactValue("workout_types", "", input).([]any)
	if got[0].(map[string]any)["name"] != "Bike" || got[1].(map[string]any)["name"] != "Run" {
		t.Fatalf("workout_types names were altered: %+v", got)
	}
}
