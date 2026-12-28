package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/robinvdvleuten/trainingpeaks-mcp/api"
	"golang.org/x/oauth2"
)

func TestOptionalAthleteIDDefaultsToSignedInAthlete(t *testing.T) {
	t.Parallel()

	var userHits atomic.Int32
	mux := http.NewServeMux()
	mux.HandleFunc("/users/v3/user", func(w http.ResponseWriter, r *http.Request) {
		userHits.Add(1)
		fmt.Fprint(w, `{"user":{"userId":10,"athletes":[{"athleteId":456,"firstName":"Alex","lastName":"Rider"}]}}`)
	})
	mux.HandleFunc("/fitness/v1/athletes/456/equipment", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `[{"equipmentId":1,"athleteId":456,"type":2,"name":"Shoes","actualDistance":1000}]`)
	})
	mux.HandleFunc("/fitness/v6/athletes/456/workouts/2026-07-01/2026-07-07", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `[{"workoutId":99,"athleteId":456,"workoutDay":"2026-07-02T00:00:00"}]`)
	})
	mux.HandleFunc("/rx/activity/v1/workouts/calendar/456/2026-07-01/2026-07-07", func(w http.ResponseWriter, r *http.Request) {
		// Simulate an account without Strength enabled: default include tolerates 404.
		w.WriteHeader(http.StatusNotFound)
	})

	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	client := api.NewClient(
		oauth2.StaticTokenSource(&oauth2.Token{AccessToken: "t"}),
		api.WithBaseURL(srv.URL),
		api.WithPeakswareBaseURL(srv.URL),
	)
	session, cleanup := connectTestClient(t, NewServer(client))
	t.Cleanup(cleanup)

	// Call get_equipment without athleteId.
	res, err := session.CallTool(context.Background(), &mcpsdk.CallToolParams{
		Name:      "get_equipment",
		Arguments: map[string]any{},
	})
	if err != nil || res.IsError {
		t.Fatalf("get_equipment without athleteId failed: err=%v res=%+v", err, res)
	}

	// Call get_calendar without athleteId — should reuse cached profile (still 1 /users/v3/user hit).
	res, err = session.CallTool(context.Background(), &mcpsdk.CallToolParams{
		Name:      "get_calendar",
		Arguments: map[string]any{"startDate": "2026-07-01", "endDate": "2026-07-07"},
	})
	if err != nil || res.IsError {
		t.Fatalf("get_calendar without athleteId failed: err=%v res=%+v", err, res)
	}
	raw, _ := json.Marshal(res.StructuredContent)
	var cal CalendarOutput
	if err := json.Unmarshal(raw, &cal); err != nil {
		t.Fatal(err)
	}
	if len(cal.Workouts) != 1 || cal.Workouts[0].WorkoutID != 99 {
		t.Errorf("cal.Workouts = %+v, want workout 99", cal.Workouts)
	}
	if userHits.Load() != 1 {
		t.Errorf("userHits = %d, want 1 (profile should be cached)", userHits.Load())
	}
}

func TestGetZoneMethodsIsCachedAcrossCalls(t *testing.T) {
	t.Parallel()

	var calcHits atomic.Int32
	mux := http.NewServeMux()
	mux.HandleFunc("/users/v3/user", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"user":{"userId":777,"personId":777,"athletes":[{"athleteId":777}]}}`)
	})
	mux.HandleFunc("/trainingzones/v1/users/777/power/calculate/{method}", func(w http.ResponseWriter, r *http.Request) {
		calcHits.Add(1)
		if r.PathValue("method") == "1" {
			fmt.Fprint(w, `{"zones":[{"label":"1","maximum":140}],"lactateThreshold":250,"calculationMethod":1}`)
			return
		}
		http.Error(w, `{"message":"unknown"}`, http.StatusBadRequest)
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	client := api.NewClient(oauth2.StaticTokenSource(&oauth2.Token{AccessToken: "t"}), api.WithBaseURL(srv.URL))
	session, cleanup := connectTestClient(t, NewServer(client))
	t.Cleanup(cleanup)

	for range 2 {
		res, err := session.CallTool(context.Background(), &mcpsdk.CallToolParams{
			Name:      "get_zone_methods",
			Arguments: map[string]any{"metric": "power"},
		})
		if err != nil || res.IsError {
			t.Fatalf("get_zone_methods failed: err=%v res=%+v", err, res)
		}
	}

	if got := int(calcHits.Load()); got != len(zoneProbeMethods) {
		t.Fatalf("calcHits = %d, want %d (second call should hit cache)", got, len(zoneProbeMethods))
	}
}
