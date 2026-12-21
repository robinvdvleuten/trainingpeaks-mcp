package mcp

import (
	"errors"
	"sort"
	"strings"

	"github.com/robinvdvleuten/trainingpeaks-mcp/api"
)

// searchExercises filters the strength exercise library. query matches
// TrainingPeaks' own search text (title, alternate titles and muscle groups),
// muscleGroup matches a primary or secondary muscle group; both ignore case.
// Title matches rank first: exact, then prefix, then substring. limit is
// clamped to [1, 100] (default 20).
func searchExercises(exercises []api.StrengthLibraryExercise, query, muscleGroup string, limit int) ([]api.StrengthLibraryExercise, error) {
	q := strings.ToLower(strings.TrimSpace(query))
	mg := strings.ToLower(strings.TrimSpace(muscleGroup))
	if q == "" && mg == "" {
		return nil, errors.New("provide a query or muscleGroup to search exercises")
	}

	switch {
	case limit <= 0:
		limit = 20
	case limit > 100:
		limit = 100
	}

	out := []api.StrengthLibraryExercise{}
	for _, ex := range exercises {
		if q != "" && !strings.Contains(strings.ToLower(ex.SearchText+" "+ex.Title), q) {
			continue
		}
		if mg != "" && !worksMuscle(ex, mg) {
			continue
		}
		out = append(out, ex)
	}

	sort.SliceStable(out, func(i, j int) bool {
		ri, rj := titleRank(out[i].Title, q), titleRank(out[j].Title, q)
		if ri != rj {
			return ri < rj
		}
		return strings.ToLower(out[i].Title) < strings.ToLower(out[j].Title)
	})
	if len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

func worksMuscle(ex api.StrengthLibraryExercise, mg string) bool {
	for _, g := range append(append([]string{}, ex.SearchAttributes.PrimaryMuscleGroups...), ex.SearchAttributes.SecondaryMuscleGroups...) {
		if strings.Contains(strings.ToLower(g), mg) {
			return true
		}
	}
	return false
}

func titleRank(title, q string) int {
	t := strings.ToLower(title)
	switch {
	case q == "":
		return 0
	case t == q:
		return 0
	case strings.HasPrefix(t, q):
		return 1
	case strings.Contains(t, q):
		return 2
	default:
		return 3
	}
}
