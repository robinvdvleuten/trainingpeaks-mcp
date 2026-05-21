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
					"time": 10800,
					"pr": true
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
	if *events[0].ATPPriority != "A" {
		t.Errorf("First event priority = %s, want A", *events[0].ATPPriority)
	}
	if events[0].Goals == nil {
		t.Error("First event goals should not be nil")
	} else if events[0].Goals.PR == nil || !*events[0].Goals.PR {
		t.Error("First event PR goal should be true")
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

	mux.HandleFunc("/fitness/v6/athletes/456/events/nextplannedevent", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		fmt.Fprint(w, `{
			"id": 1002,
			"personId": 456,
			"eventDate": "2025-05-15",
			"name": "Next Race",
			"eventType": "Race",
			"isHidden": false,
			"isLocked": false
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
}
