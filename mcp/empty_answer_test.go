package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/robinvdvleuten/trainingpeaks-mcp/api"
	"golang.org/x/oauth2"
)

// TrainingPeaks answers 204 for a workout without a private note or empty pool settings.
func TestNoContentSubfieldsHandledCleanly(t *testing.T) {
	t.Parallel()
	mux := http.NewServeMux()
	mux.HandleFunc("/fitness/v6/athletes/456/workouts/1001", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"workoutId":1001,"athleteId":456,"workoutDay":"2026-07-01T00:00:00"}`)
	})
	mux.HandleFunc("/fitness/v6/workouts/1001/privateWorkoutNote", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("/fitness/v1/athletes/456/settings", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"athleteId":456,"userName":"alex"}`)
	})
	mux.HandleFunc("/fitness/v1/athletes/456/poollengthsettings", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)

	client := api.NewClient(oauth2.StaticTokenSource(&oauth2.Token{AccessToken: "t"}), api.WithBaseURL(server.URL))
	session, cleanup := connectTestClient(t, NewServer(client))
	t.Cleanup(cleanup)

	res, err := session.CallTool(context.Background(), &mcpsdk.CallToolParams{
		Name:      "get_workout",
		Arguments: map[string]any{"athleteId": 456, "workoutId": 1001, "include": []string{"private_note"}},
	})
	if err != nil || res.IsError {
		t.Fatalf("get_workout with 204 private_note failed: err=%v res=%+v", err, res)
	}
	raw, _ := json.Marshal(res.StructuredContent)
	var wo WorkoutOutput
	if err := json.Unmarshal(raw, &wo); err != nil {
		t.Fatal(err)
	}
	if wo.Workout == nil || wo.Workout.WorkoutID != 1001 || wo.PrivateNote != nil {
		t.Errorf("unexpected workout output: %+v", wo)
	}

	res, err = session.CallTool(context.Background(), &mcpsdk.CallToolParams{
		Name:      "get_settings",
		Arguments: map[string]any{"athleteId": 456, "includePoolLength": true},
	})
	if err != nil || res.IsError {
		t.Fatalf("get_settings with 204 pool length failed: err=%v res=%+v", err, res)
	}
}
