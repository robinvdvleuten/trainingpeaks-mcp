package mcp

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/robinvdvleuten/trainingpeaks-mcp/api"
	"golang.org/x/oauth2"
)

// TrainingPeaks answers 204 for a workout without a private note.
func TestRawObjectToolsAcceptNoContent(t *testing.T) {
	t.Parallel()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	t.Cleanup(server.Close)
	client := api.NewClient(oauth2.StaticTokenSource(&oauth2.Token{AccessToken: "t"}), api.WithBaseURL(server.URL))
	session, cleanup := connectTestClient(t, NewServer(client))
	t.Cleanup(cleanup)

	for name, args := range map[string]map[string]any{
		"get_workout_private_note": {"workoutId": 1001},
		"get_pool_length_settings": {"athleteId": 456},
	} {
		result, err := session.CallTool(context.Background(), &mcpsdk.CallToolParams{Name: name, Arguments: args})
		if err != nil {
			t.Fatalf("%s returned error: %v", name, err)
		}
		if result.IsError || fmt.Sprint(result.StructuredContent) != "map[]" {
			t.Errorf("%s = %v (IsError %v), want an empty object", name, result.StructuredContent, result.IsError)
		}
	}
}
