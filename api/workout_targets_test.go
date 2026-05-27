package api

import "testing"

func TestParseWorkoutTargets_SingleStep(t *testing.T) {
	t.Parallel()

	targets := parseWorkoutTargets(map[string]any{
		"primaryIntensityMetric":        "percentOfFtp",
		"primaryLengthMetric":           "duration",
		"primaryIntensityTargetOrRange": "range",
		"structure": []any{
			map[string]any{
				"type":  "step",
				"begin": float64(0),
				"end":   float64(600),
				"steps": []any{
					map[string]any{
						"name":           "Warm Up",
						"type":           "step",
						"length":         map[string]any{"value": float64(600), "unit": "second"},
						"intensityClass": "warmUp",
						"targets": []any{
							map[string]any{"minValue": float64(40), "maxValue": float64(55)},
						},
					},
				},
			},
		},
	})

	if targets == nil {
		t.Fatal("targets = nil, want parsed targets")
	}
	if targets.PrimaryIntensityMetric == nil || *targets.PrimaryIntensityMetric != "percentOfFtp" {
		t.Fatalf("PrimaryIntensityMetric = %v, want percentOfFtp", targets.PrimaryIntensityMetric)
	}
	if targets.TotalDurationSeconds == nil || *targets.TotalDurationSeconds != 600 {
		t.Fatalf("TotalDurationSeconds = %v, want 600", targets.TotalDurationSeconds)
	}
	if len(targets.Steps) != 1 {
		t.Fatalf("steps length = %d, want 1", len(targets.Steps))
	}
	step := targets.Steps[0]
	if step.Name == nil || *step.Name != "Warm Up" {
		t.Fatalf("step name = %v, want Warm Up", step.Name)
	}
	if step.DurationSeconds == nil || *step.DurationSeconds != 600 {
		t.Fatalf("step duration = %v, want 600", step.DurationSeconds)
	}
	if step.IntensityMin == nil || *step.IntensityMin != 40 {
		t.Fatalf("step intensityMin = %v, want 40", step.IntensityMin)
	}
	if step.IntensityMax == nil || *step.IntensityMax != 55 {
		t.Fatalf("step intensityMax = %v, want 55", step.IntensityMax)
	}
	if step.IntensityClass == nil || *step.IntensityClass != "warmUp" {
		t.Fatalf("step intensityClass = %v, want warmUp", step.IntensityClass)
	}
}

func TestParseWorkoutTargets_RepetitionWithCadence(t *testing.T) {
	t.Parallel()

	targets := parseWorkoutTargets(map[string]any{
		"primaryIntensityMetric": "percentOfFtp",
		"structure": []any{
			map[string]any{
				"type":   "repetition",
				"begin":  float64(0),
				"end":    float64(1680),
				"length": map[string]any{"value": float64(4), "unit": "repetition"},
				"steps": []any{
					map[string]any{
						"name":           "Hard",
						"length":         map[string]any{"value": float64(300), "unit": "second"},
						"intensityClass": "active",
						"targets": []any{
							map[string]any{"minValue": float64(90), "maxValue": float64(100)},
							map[string]any{"minValue": float64(95), "maxValue": float64(105), "unit": "roundOrStridePerMinute"},
						},
					},
					map[string]any{
						"name":           "Easy",
						"length":         map[string]any{"value": float64(120), "unit": "second"},
						"intensityClass": "rest",
						"targets": []any{
							map[string]any{"minValue": float64(50), "maxValue": float64(60)},
						},
					},
				},
			},
		},
	})

	if targets == nil {
		t.Fatal("targets = nil, want parsed targets")
	}
	if targets.TotalDurationSeconds == nil || *targets.TotalDurationSeconds != 1680 {
		t.Fatalf("TotalDurationSeconds = %v, want 1680", targets.TotalDurationSeconds)
	}
	if len(targets.Steps) != 1 {
		t.Fatalf("steps length = %d, want 1", len(targets.Steps))
	}
	block := targets.Steps[0]
	if block.Type != "repetition" {
		t.Fatalf("block type = %q, want repetition", block.Type)
	}
	if block.Reps == nil || *block.Reps != 4 {
		t.Fatalf("block reps = %v, want 4", block.Reps)
	}
	if len(block.Steps) != 2 {
		t.Fatalf("block steps length = %d, want 2", len(block.Steps))
	}
	if block.Steps[0].CadenceMin == nil || *block.Steps[0].CadenceMin != 95 {
		t.Fatalf("cadenceMin = %v, want 95", block.Steps[0].CadenceMin)
	}
	if block.Steps[0].CadenceMax == nil || *block.Steps[0].CadenceMax != 105 {
		t.Fatalf("cadenceMax = %v, want 105", block.Steps[0].CadenceMax)
	}
	if len(block.Steps[0].Targets) != 2 {
		t.Fatalf("inner targets length = %d, want 2", len(block.Steps[0].Targets))
	}
}

func TestParseWorkoutTargets_MalformedStructure(t *testing.T) {
	t.Parallel()

	if targets := parseWorkoutTargets(map[string]any{"structure": []any{"bad"}}); targets != nil {
		t.Fatalf("targets = %+v, want nil", targets)
	}
	if targets := parseWorkoutTargets(map[string]any{"structure": "bad"}); targets != nil {
		t.Fatalf("targets = %+v, want nil", targets)
	}
}
