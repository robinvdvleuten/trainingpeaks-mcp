package api

import (
	_ "embed"
	"encoding/json"
	"errors"
	"sort"
	"strings"
	"sync"
)

// exercisesJSON is a static snapshot of the TrainingPeaks strength-exercise
// library, keyed by string id. It backs the offline search_exercises tool so
// exercises can be looked up by name without an API call.
//
//go:embed data/exercises.json
var exercisesJSON []byte

// rawExercise mirrors one entry in the embedded exercises catalog.
type rawExercise struct {
	ID                    string   `json:"id"`
	Title                 string   `json:"title"`
	VideoURL              *string  `json:"videoUrl"`
	PrimaryMuscleGroups   []string `json:"primaryMuscleGroups"`
	SecondaryMuscleGroups []string `json:"secondaryMuscleGroups"`
	Parameters            []struct {
		Parameter string `json:"parameter"`
	} `json:"parameters"`
}

// Exercise is a single result from the offline strength-exercise catalog.
type Exercise struct {
	ID           string   `json:"id"`
	Title        string   `json:"title"`
	VideoURL     *string  `json:"videoUrl,omitempty"`
	MuscleGroups []string `json:"muscleGroups"`
	Parameters   []string `json:"parameters"`
}

var (
	exerciseOnce    sync.Once
	exerciseCatalog []rawExercise
	exerciseErr     error
)

// loadExercises parses the embedded catalog once into a title-sorted slice for
// deterministic ordering (map iteration order is randomized in Go).
func loadExercises() ([]rawExercise, error) {
	exerciseOnce.Do(func() {
		var m map[string]rawExercise
		if err := json.Unmarshal(exercisesJSON, &m); err != nil {
			exerciseErr = err
			return
		}
		exerciseCatalog = make([]rawExercise, 0, len(m))
		for _, e := range m {
			exerciseCatalog = append(exerciseCatalog, e)
		}
		sort.SliceStable(exerciseCatalog, func(i, j int) bool {
			return strings.ToLower(exerciseCatalog[i].Title) < strings.ToLower(exerciseCatalog[j].Title)
		})
	})
	return exerciseCatalog, exerciseErr
}

// SearchExercises searches the offline exercise catalog by title substring
// (case-insensitive) and/or muscle group. limit is clamped to [1, 100]
// (default 20). Exact-title then prefix matches are ranked first. At least one
// of query or muscleGroup must be provided.
func SearchExercises(query, muscleGroup string, limit int) ([]Exercise, error) {
	catalog, err := loadExercises()
	if err != nil {
		return nil, err
	}

	q := strings.ToLower(strings.TrimSpace(query))
	mg := strings.ToLower(strings.TrimSpace(muscleGroup))
	if q == "" && mg == "" {
		return nil, errors.New("api: provide a query or muscleGroup to search exercises")
	}

	switch {
	case limit <= 0:
		limit = 20
	case limit > 100:
		limit = 100
	}

	out := []Exercise{}
	for _, ex := range catalog {
		if q != "" && !strings.Contains(strings.ToLower(ex.Title), q) {
			continue
		}
		if mg != "" && !exerciseMatchesMuscle(ex, mg) {
			continue
		}
		out = append(out, toExercise(ex))
	}

	if q != "" {
		sort.SliceStable(out, func(i, j int) bool {
			return exerciseRank(out[i].Title, q) < exerciseRank(out[j].Title, q)
		})
	}
	if len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

func exerciseMatchesMuscle(ex rawExercise, mg string) bool {
	groups := strings.ToLower(strings.Join(append(append([]string{}, ex.PrimaryMuscleGroups...), ex.SecondaryMuscleGroups...), " "))
	return strings.Contains(groups, mg)
}

func exerciseRank(title, q string) int {
	t := strings.ToLower(title)
	switch {
	case t == q:
		return 0
	case strings.HasPrefix(t, q):
		return 1
	default:
		return 2
	}
}

func toExercise(ex rawExercise) Exercise {
	groups := append(append([]string{}, ex.PrimaryMuscleGroups...), ex.SecondaryMuscleGroups...)
	params := make([]string, 0, len(ex.Parameters))
	for _, p := range ex.Parameters {
		params = append(params, p.Parameter)
	}
	return Exercise{
		ID:           ex.ID,
		Title:        ex.Title,
		VideoURL:     ex.VideoURL,
		MuscleGroups: groups,
		Parameters:   params,
	}
}
