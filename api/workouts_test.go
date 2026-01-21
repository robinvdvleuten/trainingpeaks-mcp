package api

import (
	"context"
	"fmt"
	"net/http"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestWorkoutsService_List(t *testing.T) {
	t.Parallel()
	client, mux, teardown := setup(t)
	defer teardown()

	// Mock user endpoint for athleteId
	mux.HandleFunc("/users/v3/user", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"user": {"userId": 123}, "athletes": [{"athleteId": 456}]}`)
	})

	mux.HandleFunc("/fitness/v6/athletes/456/workouts/2025-01-01/2025-01-07", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		fmt.Fprint(w, `[
			{
				"workoutId": 1001,
				"athleteId": 456,
				"title": "Morning Run",
				"workoutDay": "2025-01-02",
				"userTags": "Run,Easy",
				"totalTime": 3600,
				"distance": 10000
			},
			{
				"workoutId": 1002,
				"athleteId": 456,
				"title": "Bike Ride",
				"workoutDay": "2025-01-03",
				"userTags": "Bike",
				"totalTime": 7200,
				"distance": 50000
			}
		]`)
	})

	ctx := context.Background()
	workouts, err := client.Workouts.List(ctx, "2025-01-01", "2025-01-07", nil)
	if err != nil {
		t.Fatalf("Workouts.List returned error: %v", err)
	}

	if len(workouts) != 2 {
		t.Fatalf("Workouts.List returned %d workouts, want 2", len(workouts))
	}

	if workouts[0].WorkoutID != 1001 {
		t.Errorf("First workout ID = %d, want 1001", workouts[0].WorkoutID)
	}
	if workouts[0].WorkoutType != "Run" {
		t.Errorf("First workout type = %s, want Run", workouts[0].WorkoutType)
	}
}

func TestWorkoutsService_List_ExcludeDeleted(t *testing.T) {
	t.Parallel()
	client, mux, teardown := setup(t)
	defer teardown()

	mux.HandleFunc("/users/v3/user", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"user": {"userId": 123}, "athletes": [{"athleteId": 456}]}`)
	})

	mux.HandleFunc("/fitness/v6/athletes/456/workouts/2025-01-01/2025-01-07", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `[
			{"workoutId": 1001, "athleteId": 456, "workoutDay": "2025-01-02", "isDeleted": false},
			{"workoutId": 1002, "athleteId": 456, "workoutDay": "2025-01-03", "isDeleted": true}
		]`)
	})

	ctx := context.Background()
	workouts, err := client.Workouts.List(ctx, "2025-01-01", "2025-01-07", nil)
	if err != nil {
		t.Fatalf("Workouts.List returned error: %v", err)
	}

	if len(workouts) != 1 {
		t.Fatalf("Workouts.List returned %d workouts, want 1 (deleted should be excluded)", len(workouts))
	}
}

func TestWorkoutsService_List_IncludeDeleted(t *testing.T) {
	t.Parallel()
	client, mux, teardown := setup(t)
	defer teardown()

	mux.HandleFunc("/users/v3/user", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"user": {"userId": 123}, "athletes": [{"athleteId": 456}]}`)
	})

	mux.HandleFunc("/fitness/v6/athletes/456/workouts/2025-01-01/2025-01-07", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `[
			{"workoutId": 1001, "athleteId": 456, "workoutDay": "2025-01-02", "isDeleted": false},
			{"workoutId": 1002, "athleteId": 456, "workoutDay": "2025-01-03", "isDeleted": true}
		]`)
	})

	ctx := context.Background()
	workouts, err := client.Workouts.List(ctx, "2025-01-01", "2025-01-07", &GetWorkoutsOptions{IncludeDeleted: true})
	if err != nil {
		t.Fatalf("Workouts.List returned error: %v", err)
	}

	if len(workouts) != 2 {
		t.Fatalf("Workouts.List returned %d workouts, want 2 (including deleted)", len(workouts))
	}
}

func TestWorkoutsService_Get(t *testing.T) {
	t.Parallel()
	client, mux, teardown := setup(t)
	defer teardown()

	mux.HandleFunc("/users/v3/user", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"user": {"userId": 123}, "athletes": [{"athleteId": 456}]}`)
	})

	mux.HandleFunc("/fitness/v6/athletes/456/workouts/1001", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		fmt.Fprint(w, `{
			"workoutId": 1001,
			"athleteId": 456,
			"title": "Morning Run",
			"workoutDay": "2025-01-02",
			"userTags": "Run",
			"totalTime": 3600,
			"distance": 10000,
			"tssActual": 75.5
		}`)
	})

	ctx := context.Background()
	workout, err := client.Workouts.Get(ctx, 1001)
	if err != nil {
		t.Fatalf("Workouts.Get returned error: %v", err)
	}

	if workout.WorkoutID != 1001 {
		t.Errorf("Workout ID = %d, want 1001", workout.WorkoutID)
	}
	if *workout.TSSActual != 75.5 {
		t.Errorf("Workout TSSActual = %v, want 75.5", *workout.TSSActual)
	}
}

func TestWorkoutsService_GetDetails(t *testing.T) {
	t.Parallel()
	client, mux, teardown := setup(t)
	defer teardown()

	mux.HandleFunc("/users/v3/user", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"user": {"userId": 123}, "athletes": [{"athleteId": 456}]}`)
	})

	mux.HandleFunc("/fitness/v6/athletes/456/workouts/1001", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{
			"workoutId": 1001,
			"athleteId": 456,
			"title": "Morning Run",
			"workoutDay": "2025-01-02",
			"heartRateAverage": 145.5,
			"heartRateMaximum": 175,
			"powerAverage": 250,
			"powerMaximum": 400,
			"normalizedPowerActual": 265,
			"cadenceAverage": 85,
			"velocityAverage": 4.5
		}`)
	})

	ctx := context.Background()
	detail, err := client.Workouts.GetDetails(ctx, 1001)
	if err != nil {
		t.Fatalf("Workouts.GetDetails returned error: %v", err)
	}

	if detail.Metrics == nil {
		t.Fatal("Workouts.GetDetails returned nil metrics")
	}

	want := &WorkoutMetrics{
		AverageHeartRate: Ptr(145.5),
		MaxHeartRate:     Ptr(175.0),
		AveragePower:     Ptr(250.0),
		MaxPower:         Ptr(400.0),
		NormalizedPower:  Ptr(265.0),
		AverageCadence:   Ptr(85.0),
		AverageSpeed:     Ptr(4.5),
	}

	if !cmp.Equal(detail.Metrics, want) {
		t.Errorf("Workouts.GetDetails metrics = %+v, want %+v", detail.Metrics, want)
	}
}

func TestChunkDateRange(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		startDate string
		endDate   string
		maxDays   int
		wantCount int
	}{
		{
			name:      "single chunk",
			startDate: "2025-01-01",
			endDate:   "2025-01-30",
			maxDays:   90,
			wantCount: 1,
		},
		{
			name:      "two chunks",
			startDate: "2025-01-01",
			endDate:   "2025-04-30",
			maxDays:   90,
			wantCount: 2,
		},
		{
			name:      "exact boundary",
			startDate: "2025-01-01",
			endDate:   "2025-03-31",
			maxDays:   90,
			wantCount: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ranges := chunkDateRange(tt.startDate, tt.endDate, tt.maxDays)
			if len(ranges) != tt.wantCount {
				t.Errorf("chunkDateRange() returned %d ranges, want %d", len(ranges), tt.wantCount)
			}
		})
	}
}
