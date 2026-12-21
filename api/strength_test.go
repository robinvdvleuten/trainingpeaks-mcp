package api

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestStrengthService_List(t *testing.T) {
	t.Parallel()
	client, mux, teardown := setup(t)
	defer teardown()

	mux.HandleFunc("/rx/activity/v1/workouts/calendar/456/2026-03-16/2026-12-27", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		testHeader(t, r, "Authorization", "Bearer test-token")
		testHeader(t, r, "Accept", "application/json, text/javascript, */*; q=0.01")
		testHeader(t, r, "Origin", "https://app.trainingpeaks.com")
		testHeader(t, r, "Referer", "https://app.trainingpeaks.com/")

		fmt.Fprint(w, `[{
			"id": "20226205",
			"calendarId": 456,
			"title": "RS-B1.1 (Foundation Strength)",
			"workoutType": "StructuredStrength",
			"prescribedDate": "2026-07-06",
			"startDateTime": "2026-07-06T20:19:42",
			"completedDateTime": "2026-07-06T21:03:39",
			"prescribedDurationInSeconds": 3000.0,
			"executedDurationInSeconds": 2637.5,
			"compliancePercent": 100.0,
			"complianceState": "Compliant",
			"rpe": 5.0,
			"feel": 3,
			"totalBlocks": 3,
			"completedBlocks": 3,
			"totalSets": 20,
			"completedSets": 20,
			"totalPrescriptions": 12,
			"completedPrescriptions": 12,
			"sequenceSummary": [
				{"sequenceOrder": "B1", "title": "Deadlift", "compliancePercent": 100.0, "complianceState": "Compliant"}
			],
			"orderOnDay": 1,
			"isLocked": false,
			"isHidden": false
		}, {
			"id": "20226224",
			"calendarId": 456,
			"title": "RS-B7 (Power and Plyometrics)",
			"workoutType": "StructuredStrength",
			"prescribedDate": "2026-07-10",
			"compliancePercent": null,
			"complianceState": "Unplanned",
			"rpe": null,
			"feel": null,
			"totalBlocks": 3,
			"completedBlocks": 0,
			"totalSets": 21,
			"completedSets": 0,
			"totalPrescriptions": 13,
			"completedPrescriptions": 0,
			"isLocked": false,
			"isHidden": false
		}]`)
	})

	workouts, err := client.Strength.List(context.Background(), 456, "2026-03-16", "2026-12-27")
	if err != nil {
		t.Fatalf("Strength.List returned error: %v", err)
	}

	if len(workouts) != 2 {
		t.Fatalf("len(workouts) = %d, want 2", len(workouts))
	}
	completed := workouts[0]
	if completed.ID != "20226205" {
		t.Errorf("ID = %q, want 20226205", completed.ID)
	}
	if completed.WorkoutType != "StructuredStrength" {
		t.Errorf("WorkoutType = %q, want StructuredStrength", completed.WorkoutType)
	}
	if completed.CompliancePercent == nil || *completed.CompliancePercent != 100.0 {
		t.Errorf("CompliancePercent = %v, want 100.0", completed.CompliancePercent)
	}
	if completed.RPE == nil || *completed.RPE != 5 {
		t.Errorf("RPE = %v, want 5", completed.RPE)
	}
	// TrainingPeaks may return seconds with a decimal; the field must decode as
	// a float rather than crashing the int unmarshaler.
	if completed.ExecutedDurationInSeconds == nil || *completed.ExecutedDurationInSeconds != 2637.5 {
		t.Errorf("ExecutedDurationInSeconds = %v, want 2637.5", completed.ExecutedDurationInSeconds)
	}
	if len(completed.SequenceSummary) != 1 || completed.SequenceSummary[0].Title != "Deadlift" {
		t.Fatalf("SequenceSummary = %+v, want Deadlift entry", completed.SequenceSummary)
	}
	planned := workouts[1]
	if planned.CompliancePercent != nil {
		t.Errorf("CompliancePercent = %v, want nil for unplanned workout", planned.CompliancePercent)
	}
	if planned.ComplianceState != "Unplanned" {
		t.Errorf("ComplianceState = %q, want Unplanned", planned.ComplianceState)
	}
}

func TestStrengthService_List_InvalidAthleteID(t *testing.T) {
	t.Parallel()
	client, _, teardown := setup(t)
	defer teardown()

	if _, err := client.Strength.List(context.Background(), 0, "2026-03-16", "2026-12-27"); err == nil {
		t.Fatal("Strength.List error = nil, want error for athleteID 0")
	}
}

func TestStrengthService_List_InvalidDateRange(t *testing.T) {
	t.Parallel()
	client, _, teardown := setup(t)
	defer teardown()

	if _, err := client.Strength.List(context.Background(), 456, "16-03-2026", "2026-12-27"); err == nil {
		t.Fatal("Strength.List error = nil, want error for malformed date")
	}
}

func TestStrengthService_Get(t *testing.T) {
	t.Parallel()
	client, mux, teardown := setup(t)
	defer teardown()

	mux.HandleFunc("/rx/activity/v1/workouts/20226205", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		testHeader(t, r, "Authorization", "Bearer test-token")
		testHeader(t, r, "Origin", "https://app.trainingpeaks.com")

		fmt.Fprint(w, `{
			"data": {
				"id": "20226205",
				"calendarId": 456,
				"title": "RS-B1.1 (Foundation Strength)",
				"workoutType": "StructuredStrength",
				"prescribedDate": "2026-07-06",
				"compliancePercent": 100.0,
				"complianceState": "Compliant",
				"rpe": 5,
				"feel": 3,
				"snapshot": {
					"totalBlocks": 3,
					"completedBlocks": 3,
					"totalPrescriptions": 12,
					"completedPrescriptions": 12,
					"totalSets": 20,
					"completedSets": 20
				},
				"blocks": [{
					"id": "b1",
					"title": "Main Set",
					"blockType": "Standard",
					"isComplete": true,
					"compliancePercent": 100.0,
					"complianceState": "Compliant",
					"prescriptions": [{
						"id": "p1",
						"exercise": {
							"id": "141",
							"title": "Deadlift",
							"videoUrl": "https://youtu.be/vds4MUa0TKs",
							"instructions": "Stand with your feet hip-width apart."
						},
						"parameters": [{
							"id": "110",
							"parameter": "Reps",
							"title": "Reps",
							"category": "Reps",
							"unit": {"title": "Reps", "abbreviation": "", "unit": "Reps"}
						}, {
							"id": "225",
							"parameter": "WeightLb",
							"title": "Weight lb",
							"category": "Weight",
							"unit": {"title": "Pounds", "abbreviation": "lb", "unit": "Pounds"}
						}],
						"setSummaryTemplate": "{Reps} @ {WeightLb} lb",
						"compliancePercent": 100.0,
						"complianceState": "Compliant",
						"sets": [{
							"id": "s1",
							"isComplete": true,
							"setOrigin": "Prescribed",
							"parameterValues": [{
								"id": "v1",
								"parameter": "Reps",
								"inputFormat": "Integer",
								"prescribedValue": "12",
								"executedValue": "12"
							}, {
								"id": "v2",
								"parameter": "WeightLb",
								"inputFormat": "Decimal",
								"prescribedValue": null,
								"executedValue": "70"
							}]
						}]
					}]
				}]
			},
			"errors": {}
		}`)
	})

	workout, err := client.Strength.Get(context.Background(), 20226205)
	if err != nil {
		t.Fatalf("Strength.Get returned error: %v", err)
	}

	if workout.ID != "20226205" {
		t.Errorf("ID = %q, want 20226205", workout.ID)
	}
	if workout.Snapshot.TotalSets != 20 {
		t.Errorf("Snapshot.TotalSets = %d, want 20", workout.Snapshot.TotalSets)
	}
	if len(workout.Blocks) != 1 {
		t.Fatalf("len(Blocks) = %d, want 1", len(workout.Blocks))
	}
	block := workout.Blocks[0]
	if len(block.Prescriptions) != 1 {
		t.Fatalf("len(Prescriptions) = %d, want 1", len(block.Prescriptions))
	}
	prescription := block.Prescriptions[0]
	if prescription.Exercise.Title != "Deadlift" {
		t.Errorf("Exercise.Title = %q, want Deadlift", prescription.Exercise.Title)
	}
	if prescription.SetSummaryTemplate == nil || *prescription.SetSummaryTemplate != "{Reps} @ {WeightLb} lb" {
		t.Errorf("SetSummaryTemplate = %v, want {Reps} @ {WeightLb} lb", prescription.SetSummaryTemplate)
	}
	if len(prescription.Parameters) != 2 || prescription.Parameters[1].Unit.Abbreviation != "lb" {
		t.Fatalf("Parameters = %+v, want Reps and WeightLb", prescription.Parameters)
	}
	if len(prescription.Sets) != 1 {
		t.Fatalf("len(Sets) = %d, want 1", len(prescription.Sets))
	}
	values := prescription.Sets[0].ParameterValues
	if len(values) != 2 {
		t.Fatalf("len(ParameterValues) = %d, want 2", len(values))
	}
	if values[0].PrescribedValue == nil || *values[0].PrescribedValue != "12" {
		t.Errorf("Reps PrescribedValue = %v, want 12", values[0].PrescribedValue)
	}
	if values[1].PrescribedValue != nil {
		t.Errorf("WeightLb PrescribedValue = %v, want nil", values[1].PrescribedValue)
	}
	if values[1].ExecutedValue == nil || *values[1].ExecutedValue != "70" {
		t.Errorf("WeightLb ExecutedValue = %v, want 70", values[1].ExecutedValue)
	}
}

func TestStrengthService_Get_Error(t *testing.T) {
	t.Parallel()
	client, mux, teardown := setup(t)
	defer teardown()

	mux.HandleFunc("/rx/activity/v1/workouts/999", func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, `{"message":"not found"}`, http.StatusNotFound)
	})

	if _, err := client.Strength.Get(context.Background(), 999); err == nil {
		t.Fatal("Strength.Get error = nil, want error")
	}
}

func TestStrengthService_GetSummary(t *testing.T) {
	t.Parallel()
	client, mux, teardown := setup(t)
	defer teardown()

	// Keys and values trimmed from a live summary response (2026-12-21).
	mux.HandleFunc("/rx/activity/v1/workouts/19324599/summary", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		testHeader(t, r, "Origin", "https://app.trainingpeaks.com")
		fmt.Fprint(w, `{
			"data": {
				"totalComments": 1, "hasPrivateWorkoutNoteForCaller": false, "unreadCommentCount": 0,
				"totalBlocks": 3, "completedBlocks": 3, "totalPrescriptions": 14, "completedPrescriptions": 14,
				"totalSets": 22, "completedSets": 22, "compliancePercent": 100, "complianceState": "Compliant",
				"structureCompliancePercent": null, "rpe": 3, "feel": 7,
				"sequenceSummary": [{"sequenceOrder": "B1", "title": "High Plank Toe Tap", "compliancePercent": 100, "complianceState": "Compliant"}],
				"lastUpdatedAt": "2026-04-29T11:14:17", "eligibleForUnpair": false, "hasFileData": false, "hasPrescribedData": true,
				"prescribedDate": "2026-04-29", "calendarId": 1234567, "title": "RS-P12", "executedDurationInSeconds": 2363,
				"workoutType": "StructuredStrength", "workoutSubTypeId": null, "completedTss": null, "id": "19324599"
			},
			"errors": {}
		}`)
	})

	summary, err := client.Strength.GetSummary(context.Background(), 19324599)
	if err != nil {
		t.Fatalf("GetSummary returned error: %v", err)
	}
	if summary.ID != "19324599" || summary.CompletedSets != 22 || summary.TotalPrescriptions != 14 {
		t.Errorf("summary = %+v", summary)
	}
	if summary.RPE == nil || *summary.RPE != 3 || summary.Feel == nil || *summary.Feel != 7 {
		t.Errorf("RPE/Feel = %v/%v, want 3/7", summary.RPE, summary.Feel)
	}
	if summary.HasPrescribedData == nil || !*summary.HasPrescribedData || summary.HasFileData == nil || *summary.HasFileData {
		t.Errorf("HasPrescribedData/HasFileData = %v/%v", summary.HasPrescribedData, summary.HasFileData)
	}
	if len(summary.SequenceSummary) != 1 || summary.SequenceSummary[0].Title != "High Plank Toe Tap" {
		t.Errorf("SequenceSummary = %+v", summary.SequenceSummary)
	}
}

func TestStrengthService_ListLibraryItems(t *testing.T) {
	t.Parallel()
	client, mux, teardown := setup(t)
	defer teardown()

	// Shape and keys as captured live from the web app (library 2012918).
	mux.HandleFunc("/rx/activity/v1/libraryContent/workoutLibrary/2012918", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		testHeader(t, r, "Origin", "https://app.trainingpeaks.com")
		fmt.Fprint(w, `[{"libraryId":2012918,"title":"ST-H2 (Heavy Lower Body Strength)","workoutLibraryItemType":"ActivityWorkoutTemplate",
			"workout":{"lastUpdatedAt":"2026-12-08T20:21:08","compliancePercent":0.0,"complianceState":"NoCompletion","blocks":[{"title":"Warm Up","blockType":"WarmUp","prescriptions":[],"id":"171182173"}],
			"prescribedDate":null,"prescribedStartTime":null,"calendarId":null,"title":"ST-H2 (Heavy Lower Body Strength)","prescribedDurationInSeconds":3300,"orderOnDay":null,"workoutType":"StructuredStrength","id":"37550329"},
			"id":"344861"}]`)
	})

	items, err := client.Strength.ListLibraryItems(context.Background(), 2012918)
	if err != nil {
		t.Fatalf("ListLibraryItems returned error: %v", err)
	}
	if len(items) != 1 || items[0].ID != "344861" || items[0].LibraryID != 2012918 || items[0].WorkoutLibraryItemType != "ActivityWorkoutTemplate" {
		t.Fatalf("items = %+v, want template 344861", items)
	}
	w := items[0].Workout
	if w.WorkoutType != "StructuredStrength" || len(w.Blocks) != 1 || w.PrescribedDurationInSeconds == nil || *w.PrescribedDurationInSeconds != 3300 {
		t.Errorf("workout = %+v, want the template's structure", w)
	}
}

func TestStrengthService_ScheduleLibraryItem(t *testing.T) {
	t.Parallel()
	client, mux, teardown := setup(t)
	defer teardown()

	mux.HandleFunc("/rx/activity/v1/libraryContent/workoutLibrary/applyToCalendar", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "POST")
		body, _ := io.ReadAll(r.Body)
		// Body as the web app sends it.
		assertJSONEqual(t, body, `{"calendarId":1234567,"workoutLibraryItemId":344861,"prescribedDate":"2026-12-28","prescribedStartTime":null,"orderOnDay":2}`)
		fmt.Fprint(w, `{"data":{"prescribedDate":"2026-12-28","calendarId":1234567,"title":"ST-H2 (Heavy Lower Body Strength)","orderOnDay":2,"workoutType":"StructuredStrength","id":"45663954"},"errors":{}}`)
	})

	got, err := client.Strength.ScheduleLibraryItem(context.Background(), 1234567, 344861, "2026-12-28", 2)
	if err != nil {
		t.Fatalf("ScheduleLibraryItem returned error: %v", err)
	}
	if got.ID != "45663954" || got.PrescribedDate != "2026-12-28" || got.CalendarID != 1234567 {
		t.Errorf("workout = %+v, want the created workout", got)
	}

	if _, err := client.Strength.ScheduleLibraryItem(context.Background(), 1234567, 344861, "28-12-2026", 0); err == nil {
		t.Error("bad date: error = nil")
	}
}

func TestStrengthService_ListExercises(t *testing.T) {
	t.Parallel()
	client, mux, teardown := setup(t)
	defer teardown()

	// Keys and values copied from a live libraryContent response.
	mux.HandleFunc("/rx/activity/v1/libraryContent", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		testHeader(t, r, "Origin", "https://app.trainingpeaks.com")

		fmt.Fprint(w, `{"data": {
			"blocks": [{"blockType": "SingleExercise", "isDisabled": false, "title": "Single Exercise"}],
			"exercises": [{
				"exerciseId": "1",
				"canEdit": false,
				"isGarminSupported": true,
				"searchText": "Air Squat as sqaut Hamstrings Quads",
				"searchAttributes": {
					"alternateTitles": ["as", "sqaut"],
					"primaryMuscleGroups": ["Hamstrings"],
					"secondaryMuscleGroups": ["Quads"]
				},
				"ownerId": null,
				"title": "Air Squat"
			}],
			"muscleGroups": [{"name": "Abs", "enumName": "Abs"}]
		}, "errors": {}}`)
	})

	exercises, err := client.Strength.ListExercises(context.Background())
	if err != nil {
		t.Fatalf("ListExercises returned error: %v", err)
	}
	want := []StrengthLibraryExercise{{
		ID:         "1",
		Title:      "Air Squat",
		SearchText: "Air Squat as sqaut Hamstrings Quads",
		SearchAttributes: StrengthExerciseAttributes{
			AlternateTitles:       []string{"as", "sqaut"},
			PrimaryMuscleGroups:   []string{"Hamstrings"},
			SecondaryMuscleGroups: []string{"Quads"},
		},
		IsGarminSupported: true,
	}}
	if diff := cmp.Diff(want, exercises); diff != "" {
		t.Errorf("ListExercises mismatch (-want +got):\n%s", diff)
	}
}
