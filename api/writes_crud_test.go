package api

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"sync"
	"testing"
)

func TestWorkoutsCRUDAndReorder(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	t.Run("Update", func(t *testing.T) {
		t.Parallel()
		client, mux, teardown := setup(t)
		defer teardown()

		var putBody map[string]any
		mux.HandleFunc("/fitness/v6/athletes/456/workouts/1001", func(w http.ResponseWriter, r *http.Request) {
			switch r.Method {
			case "GET":
				fmt.Fprint(w, `{"workoutId":1001,"athleteId":456,"title":"Old","workoutDay":"2030-01-01T00:00:00","startTimePlanned":"2030-01-01T06:00:00","extraField":"keep"}`)
			case "PUT":
				b, _ := io.ReadAll(r.Body)
				_ = json.Unmarshal(b, &putBody)
				w.WriteHeader(http.StatusNoContent)
			default:
				t.Fatalf("unexpected method %s", r.Method)
			}
		})

		_, err := client.Workouts.Update(ctx, 456, 1001, WorkoutChanges{
			Title:           Ptr("New"),
			Sport:           Ptr("Bike"),
			Date:            Ptr("2030-01-05"),
			DurationMinutes: Ptr(90.0),
			DistanceKm:      Ptr(40.0),
		})
		if err != nil {
			t.Fatalf("Update failed: %v", err)
		}
		if putBody["title"] != "New" || putBody["extraField"] != "keep" {
			t.Errorf("putBody = %v", putBody)
		}
		if putBody["workoutDay"] != "2030-01-05T00:00:00" || putBody["startTimePlanned"] != "2030-01-05T06:00:00" {
			t.Errorf("dates = (%v, %v)", putBody["workoutDay"], putBody["startTimePlanned"])
		}
		if putBody["totalTimePlanned"] != 1.5 || putBody["distancePlanned"] != 40000.0 {
			t.Errorf("duration/dist = (%v, %v)", putBody["totalTimePlanned"], putBody["distancePlanned"])
		}
	})

	t.Run("Delete", func(t *testing.T) {
		t.Parallel()
		client, mux, teardown := setup(t)
		defer teardown()
		called := false
		mux.HandleFunc("/fitness/v6/athletes/456/workouts/1001", func(w http.ResponseWriter, r *http.Request) {
			testMethod(t, r, "DELETE")
			called = true
			w.WriteHeader(http.StatusNoContent)
		})
		if err := client.Workouts.Delete(ctx, 456, 1001); err != nil {
			t.Fatalf("Delete failed: %v", err)
		}
		if !called {
			t.Fatal("DELETE not called")
		}
	})

	t.Run("Reorder", func(t *testing.T) {
		t.Parallel()
		client, mux, teardown := setup(t)
		defer teardown()
		var mu sync.Mutex
		orders := map[string]float64{}
		for _, id := range []string{"10", "20"} {
			wid := id
			mux.HandleFunc("/fitness/v6/athletes/456/workouts/"+wid, func(w http.ResponseWriter, r *http.Request) {
				if r.Method == "GET" {
					fmt.Fprintf(w, `{"workoutId":%s}`, wid)
					return
				}
				var m map[string]any
				_ = json.NewDecoder(r.Body).Decode(&m)
				mu.Lock()
				orders[wid] = m["orderOnDay"].(float64)
				mu.Unlock()
				w.WriteHeader(http.StatusNoContent)
			})
		}
		if err := client.Workouts.Reorder(ctx, 456, []int{20, 10}); err != nil {
			t.Fatalf("Reorder failed: %v", err)
		}
		if orders["20"] != 0 || orders["10"] != 1 {
			t.Errorf("orders = %v, want 20->0, 10->1", orders)
		}
	})
}

func TestEventsAndNoteDelete(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	client, mux, teardown := setup(t)
	defer teardown()

	var createBody map[string]any
	mux.HandleFunc("/fitness/v6/athletes/456/event", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "POST" {
			_ = json.NewDecoder(r.Body).Decode(&createBody)
			fmt.Fprint(w, `{"id": 99, "name": "Marathon"}`)
			return
		}
		testMethod(t, r, "PUT")
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("/fitness/v6/athletes/456/event/99", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "DELETE")
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("/fitness/v1/athletes/456/calendarNote/77", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "DELETE")
		w.WriteHeader(http.StatusNoContent)
	})

	if _, err := client.Events.Create(ctx, 456, NewEvent{
		Name:       "Marathon",
		Date:       "2030-10-12",
		EventType:  "RunningRoad",
		Priority:   "A",
		DistanceKm: Ptr(42.2),
	}); err != nil {
		t.Fatalf("Events.Create failed: %v", err)
	}
	if createBody["atpPriority"] != "A" || createBody["distanceUnits"] != "Kilometers" {
		t.Errorf("createBody = %v", createBody)
	}
	if err := client.Events.Delete(ctx, 456, 99); err != nil {
		t.Fatalf("Events.Delete failed: %v", err)
	}
	if err := client.Calendar.DeleteNote(ctx, 456, 77); err != nil {
		t.Fatalf("Calendar.DeleteNote failed: %v", err)
	}
}

func TestEquipmentCRUD(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	client, mux, teardown := setup(t)
	defer teardown()

	items := []map[string]any{
		{"equipmentId": float64(1), "name": "Old Shoe", "type": float64(2), "retired": false},
	}
	mux.HandleFunc("/fitness/v1/athletes/456/equipment", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "GET" {
			_ = json.NewEncoder(w).Encode(items)
			return
		}
		testMethod(t, r, "PUT")
		var updated []map[string]any
		_ = json.NewDecoder(r.Body).Decode(&updated)
		items = updated
		w.WriteHeader(http.StatusNoContent)
	})

	if _, err := client.Equipment.Create(ctx, 456, NewEquipment{
		Name: "Race Bike", Type: "bike", MaxDistanceKm: Ptr(5000.0), CrankLengthMm: Ptr(172.5),
	}); err != nil {
		t.Fatalf("Create failed: %v", err)
	}
	if len(items) != 2 {
		t.Fatalf("len(items) = %d, want 2", len(items))
	}
	if _, err := client.Equipment.Update(ctx, 456, 1, EquipmentChanges{Retired: Ptr(true)}); err != nil {
		t.Fatalf("Update failed: %v", err)
	}
	if items[0]["retired"] != true {
		t.Errorf("retired = %v, want true", items[0]["retired"])
	}
	if err := client.Equipment.Delete(ctx, 456, 1); err != nil {
		t.Fatalf("Delete failed: %v", err)
	}
	if len(items) != 1 {
		t.Fatalf("len(items) after delete = %d, want 1", len(items))
	}
}

func TestGroupsWrites(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	client, mux, teardown := setup(t)
	defer teardown()

	mux.HandleFunc("/users/v3/user", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"user":{"userId":999,"personId":999,"athletes":[]}}`)
	})
	mux.HandleFunc("/coaches/v2/coaches/999/tags", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `[{"id":1,"name":"All","isDefault":true,"athleteIds":[]},{"id":2,"name":"Runners","isDefault":false,"athleteIds":[10]}]`)
	})
	mux.HandleFunc("/coaches/v1/coaches/999/tags", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "POST")
		fmt.Fprint(w, `{"id":3,"name":"Sprinters"}`)
	})
	mux.HandleFunc("/coaches/v1/coaches/999/tags/2", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("/coaches/v1/coaches/999/tags/2/athletes", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "POST")
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("/coaches/v1/coaches/999/tags/2/athletes/10", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "DELETE")
		w.WriteHeader(http.StatusNoContent)
	})

	if _, err := client.Groups.CreateGroup(ctx, "Sprinters"); err != nil {
		t.Fatalf("CreateGroup: %v", err)
	}
	if _, err := client.Groups.RenameGroup(ctx, 1, "Nope"); err == nil {
		t.Error("expected error renaming default group")
	}
	if _, err := client.Groups.RenameGroup(ctx, 2, "Distance"); err != nil {
		t.Fatalf("RenameGroup: %v", err)
	}
	if res, err := client.Groups.AddAthletesToGroup(ctx, 2, []int{11}); err != nil || len(res.Succeeded) != 1 {
		t.Fatalf("AddAthletesToGroup: res=%+v err=%v", res, err)
	}
	if res, err := client.Groups.RemoveAthletesFromGroup(ctx, 2, []int{10}); err != nil || len(res.Succeeded) != 1 {
		t.Fatalf("RemoveAthletesFromGroup: res=%+v err=%v", res, err)
	}
	if err := client.Groups.DeleteGroup(ctx, 2); err != nil {
		t.Fatalf("DeleteGroup: %v", err)
	}
}

func TestLibraryAndPlansWrites(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	client, mux, teardown := setup(t)
	defer teardown()

	mux.HandleFunc("/users/v3/user", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"user":{"personId":999}}`)
	})
	mux.HandleFunc("/exerciselibrary/v1/libraries", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "POST")
		fmt.Fprint(w, `{"exerciseLibraryId":5}`)
	})
	mux.HandleFunc("/exerciselibrary/v1/libraries/5", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "DELETE")
		w.WriteHeader(http.StatusNoContent)
	})
	var createdItem map[string]any
	mux.HandleFunc("/exerciselibrary/v1/libraries/5/items", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "POST")
		_ = json.NewDecoder(r.Body).Decode(&createdItem)
		fmt.Fprint(w, `{"exerciseLibraryItemId":55}`)
	})

	if _, err := client.Library.CreateLibrary(ctx, "My Lib"); err != nil {
		t.Fatalf("CreateLibrary: %v", err)
	}
	if _, err := client.Library.CreateLibraryItem(ctx, 5, NewLibraryItem{
		Name:          "Intervals",
		WorkoutTypeID: 2,
		Structure: map[string]any{
			"structure": []any{
				map[string]any{
					"type": "step",
					"steps": []any{
						map[string]any{
							"length":  map[string]any{"value": 600.0},
							"targets": []any{map[string]any{"maxValue": 100.0}},
						},
					},
				},
			},
		},
	}); err != nil {
		t.Fatalf("CreateLibraryItem: %v", err)
	}
	st, _ := createdItem["structure"].(map[string]any)
	if poly, _ := st["polyline"].([]any); len(poly) != 4 {
		t.Errorf("expected backfilled polyline of 4 points, got %v", st["polyline"])
	}
	if err := client.Library.DeleteLibrary(ctx, 5); err != nil {
		t.Fatalf("DeleteLibrary: %v", err)
	}

	// Plans.Apply
	mux.HandleFunc("/plans/v1/plans/7", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"planId":7,"startDate":"2026-01-01T00:00:00","dayCount":7}`)
	})
	mux.HandleFunc("/plans/v1/plans/7/workouts/2026-01-01/2026-01-09", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `[{"workoutDay":"2026-01-01T00:00:00","workoutTypeValueId":1000,"title":"Base"},{"workoutDay":"2026-01-02T00:00:00","workoutTypeValueId":3,"title":"Easy Run"}]`)
	})
	createdWorkouts := 0
	mux.HandleFunc("/fitness/v6/athletes/456/workouts", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "POST")
		createdWorkouts++
		fmt.Fprint(w, `{"workoutId":1}`)
	})
	res, err := client.Plans.Apply(ctx, 456, 7, "2030-06-01")
	if err != nil {
		t.Fatalf("Plans.Apply: %v", err)
	}
	if res.Created != 1 || res.SkippedPeriods != 1 || createdWorkouts != 1 {
		t.Errorf("Apply result = %+v, createdWorkouts = %d", res, createdWorkouts)
	}
}

func TestStrengthCRUD(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	client, mux, teardown := setup(t)
	defer teardown()

	mux.HandleFunc("/rx/activity/v1/libraryContent", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"data":{"exercises":[{"exerciseId":"42","title":"Back Squat"}]}}`)
	})
	var saved map[string]any
	mux.HandleFunc("/rx/activity/v1/workouts/save", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "POST")
		_ = json.NewDecoder(r.Body).Decode(&saved)
		fmt.Fprint(w, `{"data":{"id":"888","calendarId":456,"title":"Legs","workoutType":"StructuredStrength","prescribedDate":"2030-05-01","snapshot":{"totalBlocks":1,"totalSets":2,"completedSets":2}}}`)
	})
	mux.HandleFunc("/rx/activity/v1/workouts/888", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "GET" {
			fmt.Fprint(w, `{"data":{"id":"888","calendarId":456,"title":"Legs","workoutType":"StructuredStrength","prescribedDate":"2030-05-01","blocks":[]}}`)
			return
		}
		testMethod(t, r, "DELETE")
		w.WriteHeader(http.StatusNoContent)
	})

	blocks := []StrengthBlockInput{{
		Type: "SingleExercise",
		Exercises: []StrengthExerciseInput{{
			ID:   "42",
			Sets: []map[string]any{{"Reps": 8, "WeightKg": 100}, {"Reps": 8, "WeightKg": 100}},
		}},
	}}
	created, err := client.Strength.Create(ctx, 456, NewStrengthWorkout{
		Date: "2030-05-01", Title: "Legs", Blocks: blocks,
	})
	if err != nil || created.ID != "888" {
		t.Fatalf("Strength.Create: created=%+v err=%v", created, err)
	}
	updated, err := client.Strength.Update(ctx, 888, StrengthWorkoutChanges{
		Blocks:       blocks,
		MarkComplete: true,
	})
	if err != nil || updated.Snapshot.CompletedSets != 2 {
		t.Fatalf("Strength.Update: updated=%+v err=%v", updated, err)
	}
	snap, _ := saved["snapshot"].(map[string]any)
	if snap["completedSets"] != float64(2) {
		t.Errorf("saved snapshot = %v, want completedSets=2", snap)
	}
	if err := client.Strength.Delete(ctx, 888); err != nil {
		t.Fatalf("Strength.Delete: %v", err)
	}
}

func TestZonesAndPaceParsing(t *testing.T) {
	t.Parallel()
	ms, err := ParsePaceToMS("4:30/km", false)
	if err != nil || math.Abs(ms-(1000.0/270.0)) > 1e-6 {
		t.Fatalf("ParsePaceToMS(4:30/km) = %v, %v", ms, err)
	}
	swimMS, err := ParsePaceToMS("1:40/100m", true)
	if err != nil || math.Abs(swimMS-1.0) > 1e-6 {
		t.Fatalf("ParsePaceToMS(1:40/100m) = %v, %v", swimMS, err)
	}

	ctx := context.Background()
	client, mux, teardown := setup(t)
	defer teardown()

	mux.HandleFunc("/users/v3/user", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"user":{"userId":11,"personId":11}}`)
	})
	mux.HandleFunc("/fitness/v1/athletes/456/settings", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"powerZones":[{"workoutTypeId":2,"calculationMethod":1,"threshold":250,"zones":[{"label":"Z1","minimum":0,"maximum":140},{"label":"Z2","minimum":141,"maximum":2000}]}],"heartRateZones":[{"workoutTypeId":0,"calculationMethod":1,"threshold":170,"maximumHeartRate":190,"restingHeartRate":50,"zones":[{"label":"Z1","minimum":0,"maximum":140},{"label":"Z2","minimum":141,"maximum":250}]}],"speedZones":[{"workoutTypeId":3,"calculationMethod":1,"threshold":3.7,"zones":[{"label":"Z1","minimum":0,"maximum":3.5},{"label":"Z2","minimum":3.51,"maximum":10}]}]}`)
	})
	mux.HandleFunc("/trainingzones/v1/users/11/power/calculate/1", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"lactateThreshold":300,"zones":[{"label":"Z1","minimum":0,"maximum":165},{"label":"Z2","minimum":166,"maximum":2000}]}`)
	})
	mux.HandleFunc("/fitness/v2/athletes/456/powerzones", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "PUT")
		w.WriteHeader(http.StatusNoContent)
	})

	res, err := client.Settings.UpdateFTP(ctx, 456, 300, "bike")
	if err != nil {
		t.Fatalf("UpdateFTP: %v", err)
	}
	if !res.MethodCorrect || res.Threshold != 300 {
		t.Errorf("UpdateFTP res = %+v", res)
	}
}
