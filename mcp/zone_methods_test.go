package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/robinvdvleuten/trainingpeaks-mcp/api"
	"golang.org/x/oauth2"
)

// zoneMethodsServer fakes /users/v3/user and the zone calculator: power method 1
// echoes the threshold, method 3 derives a different one, method 5 answers
// with statusFor5, and every other method is rejected with 400 like the live API.
func zoneMethodsServer(t *testing.T, statusFor5 int) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/users/v3/user", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"user": {"userId": 777, "personId": 777, "athletes": [{"athleteId": 777}]}}`)
	})
	mux.HandleFunc("/trainingzones/v1/users/777/power/calculate/{method}", func(w http.ResponseWriter, r *http.Request) {
		zones := `[{"label": "1", "maximum": 139}, {"label": "2", "maximum": 189}]`
		switch r.PathValue("method") {
		case "1":
			fmt.Fprintf(w, `{"zones": %s, "lactateThreshold": 250, "calculationMethod": 1}`, zones)
		case "3":
			fmt.Fprintf(w, `{"zones": %s, "lactateThreshold": 280, "calculationMethod": 3}`, zones)
		case "5":
			w.WriteHeader(statusFor5)
			fmt.Fprint(w, `{"message": "boom"}`)
		default:
			http.Error(w, `{"message": "unknown method"}`, http.StatusBadRequest)
		}
	})
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)
	return server
}

func callZoneMethods(t *testing.T, baseURL string, args map[string]any) *mcpsdk.CallToolResult {
	t.Helper()
	client := api.NewClient(oauth2.StaticTokenSource(&oauth2.Token{AccessToken: "t"}), api.WithBaseURL(baseURL))
	session, cleanup := connectTestClient(t, NewServer(client))
	t.Cleanup(cleanup)
	result, err := session.CallTool(context.Background(), &mcpsdk.CallToolParams{Name: "get_zone_methods", Arguments: args})
	if err != nil {
		t.Fatalf("CallTool returned error: %v", err)
	}
	return result
}

func TestGetZoneMethods(t *testing.T) {
	t.Parallel()
	server := zoneMethodsServer(t, http.StatusBadRequest)

	result := callZoneMethods(t, server.URL, map[string]any{"metric": "power"})
	if result.IsError {
		t.Fatalf("IsError = true: %v", result.Content)
	}
	raw, _ := json.Marshal(result.StructuredContent)
	var out ZoneMethodsOutput
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("decode output: %v", err)
	}

	want := []ZoneMethod{
		{Method: 1, ZoneCount: 2, Labels: []string{"1", "2"}, DerivesThreshold: false},
		{Method: 3, ZoneCount: 2, Labels: []string{"1", "2"}, DerivesThreshold: true},
	}
	if fmt.Sprint(out.Methods["power"]) != fmt.Sprint(want) || len(out.Methods) != 1 {
		t.Errorf("Methods = %+v, want power: %+v", out.Methods, want)
	}
}

func TestGetZoneMethodsSurfacesServerErrors(t *testing.T) {
	t.Parallel()
	// Only 400/404 mean "not a method"; a 500 must not silently drop a method.
	server := zoneMethodsServer(t, http.StatusInternalServerError)

	result := callZoneMethods(t, server.URL, map[string]any{"metric": "power"})
	if !result.IsError {
		t.Fatalf("IsError = false, want the 500 surfaced")
	}
}

func TestGetZoneMethodsRejectsUnknownMetric(t *testing.T) {
	t.Parallel()
	server := zoneMethodsServer(t, http.StatusBadRequest)

	result := callZoneMethods(t, server.URL, map[string]any{"metric": "cadence"})
	if !result.IsError || !strings.Contains(fmt.Sprint(result.Content[0]), "metric must be") {
		t.Fatalf("result = %+v, want metric validation error", result.Content)
	}
}
