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

func TestGetPeaksAllTypesLimitsEachType(t *testing.T) {
	t.Parallel()
	// Keys and the zero-based rank are from a real reply; ranks 0 and 1 tie.
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprint(w, `[
			{"id": 1, "athleteId": 456, "workoutId": 1001, "workoutDate": "2025-01-15T00:00:00", "workoutTypeId": 2, "workoutTitle": "Test", "class": "Power", "type": "Pr5Minutes", "timeFrame": null, "value": 350.0, "invalid": false, "rank": 0, "eventName": null},
			{"id": 2, "athleteId": 456, "workoutId": 1002, "workoutDate": "2025-02-15T00:00:00", "workoutTypeId": 2, "workoutTitle": "Test", "class": "Power", "type": "Pr5Minutes", "timeFrame": null, "value": 350.0, "invalid": false, "rank": 1, "eventName": null},
			{"id": 3, "athleteId": 456, "workoutId": 1003, "workoutDate": "2025-03-15T00:00:00", "workoutTypeId": 2, "workoutTitle": "Test", "class": "Power", "type": "Pr5Minutes", "timeFrame": null, "value": 340.0, "invalid": false, "rank": 2, "eventName": null}
		]`)
	}))
	defer upstream.Close()
	client := api.NewClient(oauth2.StaticTokenSource(&oauth2.Token{AccessToken: "test-token"}), api.WithBaseURL(upstream.URL))
	session, cleanup := connectTestClient(t, NewServer(client))
	defer cleanup()

	for limit, perType := range map[int]int{0: 3, 1: 1, 2: 2} {
		result, err := session.CallTool(context.Background(), &mcpsdk.CallToolParams{
			Name:      "get_peaks",
			Arguments: map[string]any{"athleteId": 456, "sport": "Bike", "limit": limit},
		})
		if err != nil || result.IsError {
			t.Fatalf("limit %d: err = %v, result = %+v", limit, err, result)
		}
		raw, err := json.Marshal(result.StructuredContent)
		if err != nil {
			t.Fatal(err)
		}
		var out PeaksOutput
		if err := json.Unmarshal(raw, &out); err != nil {
			t.Fatal(err)
		}
		if want := 14 * perType; len(out.Peaks) != want {
			t.Fatalf("limit %d: got %d records, want %d", limit, len(out.Peaks), want)
		}
		for i, peak := range out.Peaks {
			if peak["rank"] != float64(i%perType) {
				t.Errorf("limit %d: record %d has rank %v, want %d", limit, i, peak["rank"], i%perType)
			}
		}
	}
}
