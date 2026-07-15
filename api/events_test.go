package api

import (
	"context"
	"fmt"
	"net/http"
	"testing"
)

func TestEventsService_List(t *testing.T) {
	t.Parallel()
	client, mux, teardown := setup(t)
	defer teardown()

	mux.HandleFunc("/fitness/v6/athletes/456/events/2025-01-01/2025-12-31", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		fmt.Fprint(w, `[
			{
				"id": 1001,
				"personId": 456,
				"eventDate": "2025-04-15",
				"name": "Boston Marathon",
				"eventType": "Race",
				"atpPriority": "A",
				"distance": 42195,
				"distanceUnits": "meters",
				"isHidden": false,
				"isLocked": false,
				"ctlTarget": 100,
				"goals": {
					"athleteEventId": 1001,
					"athleteId": 456,
					"distance": {
						"displayUnits": "Kilometers",
						"eventGoalId": 111,
						"setByPersonId": 456,
						"complete": false,
						"sortOrder": 0,
						"value": 42195.0
					},
					"time": null,
					"place": null,
					"pr": {
						"eventGoalId": 112,
						"setByPersonId": 456,
						"complete": false,
						"sortOrder": 0,
						"value": true
					},
					"written": []
				}
			},
			{
				"id": 1002,
				"personId": 456,
				"eventDate": "2025-06-20",
				"name": "Local 5K",
				"eventType": "Race",
				"atpPriority": "C",
				"isHidden": false,
				"isLocked": false
			}
		]`)
	})

	ctx := context.Background()
	events, err := client.Events.List(ctx, 456, "2025-01-01", "2025-12-31")
	if err != nil {
		t.Fatalf("Events.List returned error: %v", err)
	}

	if len(events) != 2 {
		t.Fatalf("Events.List returned %d events, want 2", len(events))
	}

	if events[0].Name != "Boston Marathon" {
		t.Errorf("First event name = %s, want Boston Marathon", events[0].Name)
	}
	if events[0].DistanceKm == nil || *events[0].DistanceKm != 42.195 {
		t.Errorf("First event DistanceKm = %v, want 42.195", events[0].DistanceKm)
	}
	if events[1].DistanceKm != nil {
		t.Errorf("Second event DistanceKm = %v, want nil (no distance)", *events[1].DistanceKm)
	}
	if *events[0].ATPPriority != "A" {
		t.Errorf("First event priority = %s, want A", *events[0].ATPPriority)
	}
	if events[0].Goals == nil {
		t.Error("First event goals should not be nil")
	} else {
		if events[0].Goals.PR == nil || events[0].Goals.PR.Value != true {
			t.Error("First event PR goal value should be true")
		}
		if events[0].Goals.Distance == nil || events[0].Goals.Distance.Value != 42195.0 {
			t.Errorf("First event distance goal value = %v, want 42195", events[0].Goals.Distance)
		}
	}
}

func TestEventsService_List_Empty(t *testing.T) {
	t.Parallel()
	client, mux, teardown := setup(t)
	defer teardown()

	mux.HandleFunc("/fitness/v6/athletes/456/events/2025-01-01/2025-01-31", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `[]`)
	})

	ctx := context.Background()
	events, err := client.Events.List(ctx, 456, "2025-01-01", "2025-01-31")
	if err != nil {
		t.Fatalf("Events.List returned error: %v", err)
	}

	if len(events) != 0 {
		t.Errorf("Events.List returned %d events, want 0", len(events))
	}
}

func TestEventsService_GetFocusEvent(t *testing.T) {
	t.Parallel()
	client, mux, teardown := setup(t)
	defer teardown()

	mux.HandleFunc("/fitness/v6/athletes/456/events/focusevent", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		fmt.Fprint(w, `{
			"id": 1001,
			"personId": 456,
			"eventDate": "2025-04-15",
			"name": "A Race",
			"eventType": "Race",
			"isHidden": false,
			"isLocked": false
		}`)
	})

	ctx := context.Background()
	event, err := client.Events.GetFocusEvent(ctx, 456)
	if err != nil {
		t.Fatalf("Events.GetFocusEvent returned error: %v", err)
	}

	if event.Name != "A Race" {
		t.Errorf("Focus event name = %s, want A Race", event.Name)
	}
}

func TestEventsService_GetNextPlannedEvent(t *testing.T) {
	t.Parallel()
	client, mux, teardown := setup(t)
	defer teardown()

	// Real payload shape captured from the TrainingPeaks API: goal metrics are
	// structured objects (with a numeric or boolean "value"), not bare scalars.
	mux.HandleFunc("/fitness/v6/athletes/456/events/nextplannedevent", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		fmt.Fprint(w, `{
			"id": 38624122,
			"personId": 456,
			"eventDate": "2026-09-26T00:00:00",
			"name": "Next Race",
			"eventType": "RunningTrail",
			"atpPriority": "A",
			"raceTypeDuration": "RunOverTwoHours",
			"isHidden": false,
			"isLocked": false,
			"distance": 100000.0,
			"distanceUnits": "Meters",
			"goals": {
				"athleteEventId": 38624122,
				"athleteId": 456,
				"distance": {
					"displayUnits": "Kilometers",
					"eventGoalId": 6428102,
					"setByPersonId": 456,
					"complete": false,
					"sortOrder": 0,
					"value": 56000.0
				},
				"time": null,
				"place": null,
				"finish": {
					"eventGoalId": 6428103,
					"setByPersonId": 456,
					"complete": false,
					"sortOrder": 0,
					"value": true
				},
				"pr": {
					"eventGoalId": 6432954,
					"setByPersonId": 456,
					"complete": false,
					"sortOrder": 0,
					"value": true
				},
				"written": []
			}
		}`)
	})

	ctx := context.Background()
	event, err := client.Events.GetNextPlannedEvent(ctx, 456)
	if err != nil {
		t.Fatalf("Events.GetNextPlannedEvent returned error: %v", err)
	}

	if event.Name != "Next Race" {
		t.Errorf("Next event name = %s, want Next Race", event.Name)
	}
	if event.DistanceKm == nil || *event.DistanceKm != 100 {
		t.Errorf("Next event DistanceKm = %v, want 100 (100000 Meters)", event.DistanceKm)
	}
	if event.Goals == nil {
		t.Fatal("Next event goals should not be nil")
	}
	if event.Goals.Distance == nil || event.Goals.Distance.Value != 56000.0 {
		t.Errorf("distance goal value = %v, want 56000", event.Goals.Distance)
	}
	if event.Goals.Distance == nil || event.Goals.Distance.DisplayUnits == nil || *event.Goals.Distance.DisplayUnits != "Kilometers" {
		t.Error("distance goal displayUnits should be Kilometers")
	}
	if event.Goals.Finish == nil || event.Goals.Finish.Value != true {
		t.Error("finish goal value should be true")
	}
	if event.Goals.Time != nil {
		t.Error("time goal should be nil when API returns null")
	}
}
