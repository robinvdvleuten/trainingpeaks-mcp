package mcp

import (
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/robinvdvleuten/trainingpeaks-mcp/api"
)

func exercise(id, title, searchText string, primary, secondary []string) api.StrengthLibraryExercise {
	return api.StrengthLibraryExercise{
		ID:         id,
		Title:      title,
		SearchText: searchText,
		SearchAttributes: api.StrengthExerciseAttributes{
			PrimaryMuscleGroups:   primary,
			SecondaryMuscleGroups: secondary,
		},
	}
}

// Titles and search texts follow the live libraryContent response.
var testLibrary = []api.StrengthLibraryExercise{
	exercise("2", "Jump Squat", "Jump Squat Quads Glutes", []string{"Quads"}, []string{"Glutes"}),
	exercise("3", "Goblet Squat", "Goblet Squat Quads", []string{"Quads"}, nil),
	exercise("1", "Air Squat", "Air Squat as sqaut Hamstrings Quads", []string{"Hamstrings"}, []string{"Quads"}),
	exercise("4", "Deadlift", "Deadlift dl Hamstrings Glutes", []string{"Hamstrings"}, []string{"Glutes"}),
	exercise("5", "Squat", "Squat Quads", []string{"Quads"}, nil),
}

func ids(exercises []api.StrengthLibraryExercise) []string {
	out := []string{}
	for _, ex := range exercises {
		out = append(out, ex.ID)
	}
	return out
}

func TestSearchExercises(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		query       string
		muscleGroup string
		limit       int
		want        []string
	}{
		{name: "exact then prefix then substring", query: "squat", want: []string{"5", "1", "3", "2"}},
		{name: "alternate title", query: "sqaut", want: []string{"1"}},
		{name: "query hits muscle groups after titles", query: "hamstrings", want: []string{"1", "4"}},
		{name: "muscle group filter is case-insensitive", muscleGroup: "glutes", want: []string{"4", "2"}},
		{name: "query and muscle group combine", query: "squat", muscleGroup: "hamstrings", want: []string{"1"}},
		{name: "limit", query: "squat", limit: 2, want: []string{"5", "1"}},
		{name: "no match", query: "bench", want: []string{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := searchExercises(testLibrary, tt.query, tt.muscleGroup, tt.limit)
			if err != nil {
				t.Fatalf("searchExercises returned error: %v", err)
			}
			if diff := cmp.Diff(tt.want, ids(got)); diff != "" {
				t.Errorf("ids mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestSearchExercises_RequiresQueryOrMuscleGroup(t *testing.T) {
	t.Parallel()

	if _, err := searchExercises(testLibrary, " ", "", 10); err == nil {
		t.Error("searchExercises without query or muscleGroup should error")
	}
}
