package api

import (
	"encoding/json"
	"testing"
)

func intp(v int) *int { return &v }

func TestSportFromTypeValue(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		valueID *int
		want    *string
	}{
		{"nil id", nil, nil},
		{"swim", intp(1), strp("Swim")},
		{"bike", intp(2), strp("Bike")},
		{"run", intp(3), strp("Run")},
		{"brick", intp(4), strp("Brick")},
		{"crosstrain", intp(5), strp("Crosstrain")},
		{"race", intp(6), strp("Race")},
		{"dayoff", intp(7), strp("DayOff")},
		{"mtnbike", intp(8), strp("MtnBike")},
		{"strength", intp(9), strp("Strength")},
		{"custom", intp(10), strp("Custom")},
		{"xcski", intp(11), strp("XCSki")},
		{"rowing", intp(12), strp("Rowing")},
		{"walk", intp(13), strp("Walk")},
		{"newer strength family", intp(29), strp("Strength")},
		{"other", intp(100), strp("Other")},
		{"unknown id", intp(9999), nil},
		{"zero id", intp(0), nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := sportFromTypeValue(tt.valueID)
			switch {
			case tt.want == nil && got != nil:
				t.Fatalf("sport = %q, want nil", *got)
			case tt.want != nil && got == nil:
				t.Fatalf("sport = nil, want %q", *tt.want)
			case tt.want != nil && got != nil && *got != *tt.want:
				t.Errorf("sport = %q, want %q", *got, *tt.want)
			}
		})
	}
}

func TestWorkoutSummaryDecodeDerivesSport(t *testing.T) {
	t.Parallel()

	var workouts []WorkoutSummary
	if err := json.Unmarshal([]byte(`[{"workoutTypeValueId":3},{"workoutTypeValueId":9999},{}]`), &workouts); err != nil {
		t.Fatal(err)
	}

	if workouts[0].Sport == nil || *workouts[0].Sport != "Run" {
		t.Errorf("workouts[0].Sport = %v, want Run", workouts[0].Sport)
	}
	if workouts[1].Sport != nil {
		t.Errorf("workouts[1].Sport = %v, want nil", *workouts[1].Sport)
	}
	if workouts[2].Sport != nil {
		t.Errorf("workouts[2].Sport = %v, want nil", *workouts[2].Sport)
	}
}
