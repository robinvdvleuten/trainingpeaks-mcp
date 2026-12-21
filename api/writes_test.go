package api

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"reflect"
	"testing"
)

// TestWriteRequests checks method, path and exact body of every write. Each
// handler answers 204 with no body, which writes must treat as success.
func TestWriteRequests(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	tests := []struct {
		name     string
		method   string
		path     string
		wantBody string // JSON; "" means no body
		call     func(c *Client) error
	}{
		{"SetPrivateWorkoutNote", "PUT", "/fitness/v6/workouts/1001/privateWorkoutNote", `{"note":"felt strong"}`,
			func(c *Client) error {
				_, err := c.Workouts.SetPrivateWorkoutNote(ctx, 1001, "felt strong")
				return err
			}},
		{"AddComment", "POST", "/fitness/v2/athletes/456/workouts/1001/comments", `{"value":"nice"}`,
			func(c *Client) error { _, err := c.Workouts.AddComment(ctx, 456, 1001, "  nice "); return err }},
		{"Pair", "POST", "/fitness/v6/athletes/456/commands/workouts/combine", `{"athleteId":456,"completedWorkoutId":1,"plannedWorkoutId":2}`,
			func(c *Client) error { _, err := c.Workouts.Pair(ctx, 456, 1, 2); return err }},
		{"Unpair", "POST", "/fitness/v6/athletes/456/commands/workouts/1001/split", "",
			func(c *Client) error { _, err := c.Workouts.Unpair(ctx, 456, 1001); return err }},
		{"Create", "POST", "/fitness/v6/athletes/456/workouts", `{"title":"Run"}`,
			func(c *Client) error {
				_, err := c.Workouts.Create(ctx, 456, map[string]any{"title": "Run"})
				return err
			}},
		{"CreateNote", "POST", "/fitness/v1/athletes/456/calendarNote", `{"athleteId":456,"noteDate":"2030-01-02T00:00:00","title":"Travel","description":"Flight"}`,
			func(c *Client) error {
				_, err := c.Calendar.CreateNote(ctx, 456, "2030-01-02", " Travel ", "Flight")
				return err
			}},
		{"AddNoteComment", "PUT", "/fitness/v1/athletes/456/calendarNote/77/comment", `{"Comment":"ok"}`,
			func(c *Client) error { _, err := c.Calendar.AddNoteComment(ctx, 456, 77, "ok"); return err }},
		{"CreateAvailability", "POST", "/fitness/v1/athletes/456/availability",
			`{"personId":456,"startDate":"2030-01-01T00:00:00","endDate":"2030-01-03T00:00:00","type":2,"reason":"Other","description":"Holiday","availableSportTypes":[3,13]}`,
			func(c *Client) error {
				_, err := c.Calendar.CreateAvailability(ctx, 456, NewAvailability{StartDate: "2030-01-01", EndDate: "2030-01-03", Limited: true, SportTypeIDs: []int{3, 13}, Description: "Holiday"})
				return err
			}},
		{"DeleteAvailability", "DELETE", "/fitness/v1/athletes/456/availability/88", "",
			func(c *Client) error { return c.Calendar.DeleteAvailability(ctx, 456, 88) }},
		{"LogMetrics", "POST", "/metrics/v3/athletes/456/consolidatedtimedmetric",
			`{"athleteId":456,"timeStamp":"2030-01-02T00:00:00","id":null,"details":[
				{"type":9,"label":"Weight","value":72.5,"time":"2030-01-02T12:00:00","temporaryId":0,"units":"kg","formatedUnits":"kg","min":0,"max":1000},
				{"type":60,"label":"HRV","value":61,"time":"2030-01-02T12:00:00","temporaryId":0,"units":"","formatedUnits":"","min":0,"max":200}]}`,
			func(c *Client) error {
				_, err := c.Metrics.LogMetrics(ctx, 456, "2030-01-02", HealthMetrics{WeightKg: Ptr(72.5), HRV: Ptr(61.0)})
				return err
			}},
		{"UpdateNutritionSettings", "POST", "/fitness/v1/athletes/456/nutritionsettings", `{"plannedCalories":2500}`,
			func(c *Client) error { _, err := c.Settings.UpdateNutritionSettings(ctx, 456, 2500); return err }},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			client, mux, teardown := setup(t)
			defer teardown()

			called := false
			mux.HandleFunc(tt.path, func(w http.ResponseWriter, r *http.Request) {
				called = true
				testMethod(t, r, tt.method)
				body, _ := io.ReadAll(r.Body)
				if tt.wantBody == "" {
					if len(body) != 0 {
						t.Errorf("body = %s, want none", body)
					}
				} else {
					assertJSONEqual(t, body, tt.wantBody)
				}
				w.WriteHeader(http.StatusNoContent)
			})

			if err := tt.call(client); err != nil {
				t.Fatalf("returned error: %v", err)
			}
			if !called {
				t.Fatalf("%s %s was not called", tt.method, tt.path)
			}
		})
	}
}

func assertJSONEqual(t *testing.T, got []byte, want string) {
	t.Helper()
	var g, w any
	if err := json.Unmarshal(got, &g); err != nil {
		t.Fatalf("body %s is not JSON: %v", got, err)
	}
	if err := json.Unmarshal([]byte(want), &w); err != nil {
		t.Fatalf("want %s is not JSON: %v", want, err)
	}
	if !reflect.DeepEqual(g, w) {
		t.Errorf("body = %s, want %s", got, want)
	}
}

func TestWriteReturnsResponseBody(t *testing.T) {
	t.Parallel()
	client, mux, teardown := setup(t)
	defer teardown()
	mux.HandleFunc("/fitness/v6/athletes/456/workouts", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"workoutId": 9001, "title": "Run"}`)
	})

	got, err := client.Workouts.Create(context.Background(), 456, map[string]any{"title": "Run"})
	if err != nil {
		t.Fatalf("Create returned error: %v", err)
	}
	if got["workoutId"] != float64(9001) {
		t.Errorf("result = %v, want workoutId 9001", got)
	}
}

func TestCalendarService_UpdateNoteKeepsUnknownFields(t *testing.T) {
	t.Parallel()
	client, mux, teardown := setup(t)
	defer teardown()

	mux.HandleFunc("/fitness/v1/athletes/456/calendarNote/77", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case "GET":
			fmt.Fprint(w, `{"id":77,"title":"Old","noteDate":"2030-01-02T00:00:00","isHidden":false,"attachments":[{"id":1}]}`)
		case "PUT":
			body, _ := io.ReadAll(r.Body)
			assertJSONEqual(t, body, `{"id":77,"title":"New","noteDate":"2030-01-05T00:00:00","isHidden":false,"attachments":[{"id":1}]}`)
			w.WriteHeader(http.StatusNoContent)
		default:
			t.Errorf("unexpected method %s", r.Method)
		}
	})

	got, err := client.Calendar.UpdateNote(context.Background(), 456, 77, NoteChanges{Title: Ptr("New"), Date: Ptr("2030-01-05")})
	if err != nil {
		t.Fatalf("UpdateNote returned error: %v", err)
	}
	if got["title"] != "New" {
		t.Errorf("result = %v, want the merged note", got)
	}
}

func TestWriteValidation(t *testing.T) {
	t.Parallel()
	client, _, teardown := setup(t)
	defer teardown()
	ctx := context.Background()

	for name, err := range map[string]error{
		"empty comment":     second(client.Workouts.AddComment(ctx, 456, 1, "  ")),
		"empty note title":  second(client.Calendar.CreateNote(ctx, 456, "2030-01-02", " ", "")),
		"bad note date":     second(client.Calendar.CreateNote(ctx, 456, "02-01-2030", "T", "")),
		"no note changes":   second(client.Calendar.UpdateNote(ctx, 456, 77, NoteChanges{})),
		"no metrics":        second(client.Metrics.LogMetrics(ctx, 456, "2030-01-02", HealthMetrics{})),
		"metric range":      second(client.Metrics.LogMetrics(ctx, 456, "2030-01-02", HealthMetrics{Injury: Ptr(11.0)})),
		"calories range":    second(client.Settings.UpdateNutritionSettings(ctx, 456, 20001)),
		"missing athleteId": second(client.Workouts.Pair(ctx, 0, 1, 2)),
	} {
		if err == nil {
			t.Errorf("%s: error = nil, want a validation error", name)
		}
	}
}

func second[T any](_ T, err error) error { return err }
