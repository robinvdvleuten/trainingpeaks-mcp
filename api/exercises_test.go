package api

import (
	"strings"
	"testing"
)

func TestSearchExercises_TitleMatch(t *testing.T) {
	t.Parallel()

	results, err := SearchExercises("squat", "", 0)
	if err != nil {
		t.Fatalf("SearchExercises returned error: %v", err)
	}
	if len(results) == 0 {
		t.Fatal("SearchExercises(squat) returned no results")
	}
	for _, ex := range results {
		if !strings.Contains(strings.ToLower(ex.Title), "squat") {
			t.Errorf("result title %q does not contain 'squat'", ex.Title)
		}
	}
}

func TestSearchExercises_LimitClamp(t *testing.T) {
	t.Parallel()

	// A broad single-letter query matches many exercises; default limit is 20.
	results, err := SearchExercises("a", "", 0)
	if err != nil {
		t.Fatalf("SearchExercises returned error: %v", err)
	}
	if len(results) > 20 {
		t.Errorf("default limit not applied: got %d results, want <= 20", len(results))
	}

	// Explicit limit above the cap is clamped to 100.
	capped, err := SearchExercises("a", "", 1000)
	if err != nil {
		t.Fatalf("SearchExercises returned error: %v", err)
	}
	if len(capped) > 100 {
		t.Errorf("limit not clamped: got %d results, want <= 100", len(capped))
	}
}

func TestSearchExercises_ExactRankedFirst(t *testing.T) {
	t.Parallel()

	// "Air Squat" is a known catalog entry; an exact title query should surface
	// it as the first result even though other titles contain "air squat".
	results, err := SearchExercises("air squat", "", 5)
	if err != nil {
		t.Fatalf("SearchExercises returned error: %v", err)
	}
	if len(results) == 0 {
		t.Fatal("expected at least one result for 'air squat'")
	}
	if !strings.EqualFold(results[0].Title, "Air Squat") {
		t.Errorf("first result = %q, want exact match 'Air Squat' ranked first", results[0].Title)
	}
}

func TestSearchExercises_MuscleFilter(t *testing.T) {
	t.Parallel()

	results, err := SearchExercises("", "hamstrings", 50)
	if err != nil {
		t.Fatalf("SearchExercises returned error: %v", err)
	}
	if len(results) == 0 {
		t.Fatal("expected results for muscleGroup=hamstrings")
	}
	for _, ex := range results {
		joined := strings.ToLower(strings.Join(ex.MuscleGroups, " "))
		if !strings.Contains(joined, "hamstrings") {
			t.Errorf("result %q muscle groups %v do not include hamstrings", ex.Title, ex.MuscleGroups)
		}
	}
}

func TestSearchExercises_RequiresInput(t *testing.T) {
	t.Parallel()

	if _, err := SearchExercises("", "", 10); err == nil {
		t.Error("SearchExercises with empty query and muscleGroup should error")
	}
}

func TestSearchExercises_ResultShape(t *testing.T) {
	t.Parallel()

	results, err := SearchExercises("air squat", "", 1)
	if err != nil {
		t.Fatalf("SearchExercises returned error: %v", err)
	}
	if len(results) != 1 {
		t.Fatalf("got %d results, want 1", len(results))
	}
	ex := results[0]
	if ex.ID == "" || ex.Title == "" {
		t.Errorf("result missing id/title: %+v", ex)
	}
	if len(ex.Parameters) == 0 {
		t.Errorf("expected Air Squat to carry at least one parameter, got none")
	}
}
