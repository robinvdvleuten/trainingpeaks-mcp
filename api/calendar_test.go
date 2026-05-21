package api

import (
	"context"
	"fmt"
	"net/http"
	"testing"
)

func TestCalendarService_GetAvailability(t *testing.T) {
	t.Parallel()
	client, mux, teardown := setup(t)
	defer teardown()

	mux.HandleFunc("/fitness/v1/athletes/456/availability/2025-01-01/2025-01-31", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		fmt.Fprint(w, `[
			{
				"id": 1,
				"personId": 456,
				"startDate": "2025-01-10",
				"endDate": "2025-01-12",
				"type": 1,
				"description": "Business trip",
				"limitedAvailability": true,
				"availableSportTypes": [2, 3]
			},
			{
				"id": 2,
				"personId": 456,
				"startDate": "2025-01-20",
				"endDate": "2025-01-20",
				"type": 2,
				"reason": "Rest day",
				"limitedAvailability": false
			}
		]`)
	})

	ctx := context.Background()
	availability, err := client.Calendar.GetAvailability(ctx, 456, "2025-01-01", "2025-01-31")
	if err != nil {
		t.Fatalf("Calendar.GetAvailability returned error: %v", err)
	}

	if len(availability) != 2 {
		t.Fatalf("Calendar.GetAvailability returned %d items, want 2", len(availability))
	}

	if availability[0].StartDate != "2025-01-10" {
		t.Errorf("First availability start date = %s, want 2025-01-10", availability[0].StartDate)
	}
	if !availability[0].LimitedAvailability {
		t.Error("First availability should have limited availability")
	}
}

func TestCalendarService_GetNotes(t *testing.T) {
	t.Parallel()
	client, mux, teardown := setup(t)
	defer teardown()

	mux.HandleFunc("/fitness/v1/athletes/456/calendarNote/2025-01-01/2025-01-31", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		fmt.Fprint(w, `[
			{
				"id": 1,
				"athleteId": 456,
				"noteDate": "2025-01-15",
				"title": "Coach Note",
				"description": "Focus on cadence this week",
				"isHidden": false,
				"createdDate": "2025-01-10T10:00:00Z",
				"modifiedDate": "2025-01-10T10:00:00Z"
			}
		]`)
	})

	ctx := context.Background()
	notes, err := client.Calendar.GetNotes(ctx, 456, "2025-01-01", "2025-01-31")
	if err != nil {
		t.Fatalf("Calendar.GetNotes returned error: %v", err)
	}

	if len(notes) != 1 {
		t.Fatalf("Calendar.GetNotes returned %d notes, want 1", len(notes))
	}

	if notes[0].Title != "Coach Note" {
		t.Errorf("Note title = %s, want Coach Note", notes[0].Title)
	}
}

func TestCalendarService_GetNote(t *testing.T) {
	t.Parallel()
	client, mux, teardown := setup(t)
	defer teardown()

	mux.HandleFunc("/fitness/v1/athletes/456/calendarNote/99", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		fmt.Fprint(w, `{
			"id": 99,
			"athleteId": 456,
			"noteDate": "2025-01-15",
			"title": "Coach Note",
			"description": "Focus on cadence this week",
			"isHidden": false,
			"createdDate": "2025-01-10T10:00:00Z",
			"modifiedDate": "2025-01-10T10:00:00Z"
		}`)
	})

	ctx := context.Background()
	note, err := client.Calendar.GetNote(ctx, 456, 99)
	if err != nil {
		t.Fatalf("Calendar.GetNote returned error: %v", err)
	}

	if note.ID != 99 {
		t.Errorf("Note ID = %d, want 99", note.ID)
	}
}

func TestCalendarService_GetNoteComments(t *testing.T) {
	t.Parallel()
	client, mux, teardown := setup(t)
	defer teardown()

	mux.HandleFunc("/fitness/v1/athletes/456/calendarNote/99/comments", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		fmt.Fprint(w, `[{"id": 1, "text": "Looks good"}]`)
	})

	ctx := context.Background()
	comments, err := client.Calendar.GetNoteComments(ctx, 456, 99)
	if err != nil {
		t.Fatalf("Calendar.GetNoteComments returned error: %v", err)
	}

	if len(comments) != 1 || comments[0]["text"] != "Looks good" {
		t.Errorf("comments = %#v, want one raw comment", comments)
	}
}

func TestCalendarService_GetATP(t *testing.T) {
	t.Parallel()
	client, mux, teardown := setup(t)
	defer teardown()

	mux.HandleFunc("/fitness/v1/athletes/456/atp/2025-01-01/2025-12-31", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		fmt.Fprint(w, `[{"week": 1, "plannedTss": 300}]`)
	})

	ctx := context.Background()
	atp, err := client.Calendar.GetATP(ctx, 456, "2025-01-01", "2025-12-31")
	if err != nil {
		t.Fatalf("Calendar.GetATP returned error: %v", err)
	}

	if len(atp) != 1 || atp[0]["plannedTss"] != float64(300) {
		t.Errorf("ATP = %#v, want one raw ATP item", atp)
	}
}

func TestCalendarService_GetWorkoutTypes(t *testing.T) {
	t.Parallel()
	client, mux, teardown := setup(t)
	defer teardown()

	// Note: GetWorkoutTypes doesn't need user/athleteId
	mux.HandleFunc("/fitness/v6/workouttypes", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		fmt.Fprint(w, `[
			{
				"id": 1,
				"name": "Swim",
				"subTypes": [
					{"id": 101, "name": "Pool"},
					{"id": 102, "name": "Open Water"}
				]
			},
			{
				"id": 2,
				"name": "Bike",
				"subTypes": [
					{"id": 201, "name": "Road"},
					{"id": 202, "name": "Mountain"}
				]
			},
			{
				"id": 3,
				"name": "Run",
				"subTypes": []
			}
		]`)
	})

	ctx := context.Background()
	types, err := client.Calendar.GetWorkoutTypes(ctx)
	if err != nil {
		t.Fatalf("Calendar.GetWorkoutTypes returned error: %v", err)
	}

	if len(types) != 3 {
		t.Fatalf("Calendar.GetWorkoutTypes returned %d types, want 3", len(types))
	}

	if types[0].Name != "Swim" {
		t.Errorf("First type name = %s, want Swim", types[0].Name)
	}
	if len(types[0].SubTypes) != 2 {
		t.Errorf("Swim subtypes count = %d, want 2", len(types[0].SubTypes))
	}
}
