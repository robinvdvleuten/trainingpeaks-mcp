package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"testing"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/robinvdvleuten/trainingpeaks-mcp/api"
	"golang.org/x/oauth2"
)

var readTools = []string{
	"get_profile",
	"get_workout_types",
	"get_availability",
	"get_calendar_notes",
	"get_atp",
	"get_calendar_note",
	"get_calendar_note_comments",
	"get_workouts",
	"get_workout",
	"get_workout_comments",
	"get_workout_details",
	"get_workout_detail_data",
	"get_workout_analysis",
	"get_workout_private_note",
	"get_strength_workouts",
	"get_strength_workout",
	"get_strength_workout_summary",
	"get_strength_library_items",
	"search_strength_exercises",
	"get_performance_data",
	"get_weekly_summary",
	"get_metrics",
	"get_nutrition",
	"get_peaks",
	"get_all_peaks",
	"get_workout_personal_records",
	"get_equipment",
	"get_events",
	"get_focus_event",
	"get_next_planned_event",
	"get_settings",
	"get_pool_length_settings",
	"get_zone_methods",
	"get_libraries",
	"get_library_items",
	"get_library_item",
	"get_training_plans",
	"get_training_plan",
	"get_groups",
	"get_group_athletes",
}

// writeTools maps each tool that changes data to its {destructive, idempotent} hints.
var writeTools = map[string][2]bool{
	"set_workout_private_note":       {true, true},
	"add_workout_comment":            {false, false},
	"pair_workouts":                  {true, false},
	"unpair_workout":                 {true, false},
	"copy_workout":                   {false, false},
	"schedule_library_item":          {false, false},
	"schedule_strength_library_item": {false, false},
	"create_calendar_note":           {false, false},
	"update_calendar_note":           {true, true},
	"add_calendar_note_comment":      {false, false},
	"create_availability":            {false, false},
	"delete_availability":            {true, true},
	"log_metrics":                    {false, false},
	"update_nutrition_settings":      {true, true},
}

func listTools(t *testing.T, server *mcpsdk.Server) map[string]*mcpsdk.Tool {
	t.Helper()
	session, cleanup := connectTestClient(t, server)
	defer cleanup()
	result, err := session.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatalf("ListTools returned error: %v", err)
	}
	tools := make(map[string]*mcpsdk.Tool, len(result.Tools))
	for _, tool := range result.Tools {
		if tool.Annotations == nil || tool.Annotations.DestructiveHint == nil || tool.Annotations.OpenWorldHint == nil || !*tool.Annotations.OpenWorldHint {
			t.Fatalf("tool %q annotations = %+v, want destructive and openWorld hints set", tool.Name, tool.Annotations)
		}
		tools[tool.Name] = tool
	}
	return tools
}

func TestNewServerRegistersEndpointAlignedTools(t *testing.T) {
	t.Parallel()
	apiClient := api.NewClient(oauth2.StaticTokenSource(&oauth2.Token{AccessToken: "test-token"}))
	tools := listTools(t, NewServer(apiClient))

	for _, name := range readTools {
		tool, ok := tools[name]
		if !ok {
			t.Fatalf("read tool %q is not registered", name)
		}
		if !tool.Annotations.ReadOnlyHint || *tool.Annotations.DestructiveHint {
			t.Errorf("read tool %q annotations = %+v, want readOnly and not destructive", name, tool.Annotations)
		}
	}
	for name, hints := range writeTools {
		tool, ok := tools[name]
		if !ok {
			t.Fatalf("write tool %q is not registered", name)
		}
		a := tool.Annotations
		if a.ReadOnlyHint || *a.DestructiveHint != hints[0] || a.IdempotentHint != hints[1] {
			t.Errorf("write tool %q annotations = readOnly %v destructive %v idempotent %v, want false %v %v",
				name, a.ReadOnlyHint, *a.DestructiveHint, a.IdempotentHint, hints[0], hints[1])
		}
	}
	if want := len(readTools) + len(writeTools); len(tools) != want {
		t.Fatalf("registered %d tools, want %d", len(tools), want)
	}
}

func TestNewServerReadOnlyLeavesOutWriteTools(t *testing.T) {
	t.Parallel()
	apiClient := api.NewClient(oauth2.StaticTokenSource(&oauth2.Token{AccessToken: "test-token"}))
	tools := listTools(t, NewServer(apiClient, WithReadOnly(true)))

	if len(tools) != len(readTools) {
		t.Fatalf("registered %d tools, want only the %d read tools", len(tools), len(readTools))
	}
	for name, tool := range tools {
		if !tool.Annotations.ReadOnlyHint {
			t.Errorf("read-only server lists %q, which can change data", name)
		}
	}
}

// TestToolSchemasHaveNoBooleanSubschemas guards against the schema inferrer
// emitting the boolean shorthand `true` for Go `any` fields. claude.ai and
// Claude Desktop reject the entire tool list over a single boolean subschema,
// which breaks the connector's tools refresh.
func TestToolSchemasHaveNoBooleanSubschemas(t *testing.T) {
	t.Parallel()

	apiClient := api.NewClient(oauth2.StaticTokenSource(&oauth2.Token{AccessToken: "test-token"}))
	server := NewServer(apiClient)

	session, cleanup := connectTestClient(t, server)
	defer cleanup()

	result, err := session.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatalf("ListTools returned error: %v", err)
	}

	var walk func(t *testing.T, tool string, path string, v any)
	walk = func(t *testing.T, tool, path string, v any) {
		switch vv := v.(type) {
		case bool:
			t.Errorf("tool %q has boolean subschema at %s", tool, path)
		case map[string]any:
			for k, sub := range vv {
				// The boolean form of additionalProperties is accepted by
				// claude's validator; only property/item subschemas are not.
				if k == "additionalProperties" {
					if _, isBool := sub.(bool); isBool {
						continue
					}
				}
				walk(t, tool, path+"/"+k, sub)
			}
		case []any:
			for i, sub := range vv {
				walk(t, tool, fmt.Sprintf("%s[%d]", path, i), sub)
			}
		}
	}
	for _, tool := range result.Tools {
		for name, schema := range map[string]any{"inputSchema": tool.InputSchema, "outputSchema": tool.OutputSchema} {
			raw, err := json.Marshal(schema)
			if err != nil {
				t.Fatalf("marshal %s of %q: %v", name, tool.Name, err)
			}
			var decoded any
			if err := json.Unmarshal(raw, &decoded); err != nil {
				t.Fatalf("unmarshal %s of %q: %v", name, tool.Name, err)
			}
			walk(t, tool.Name, name, decoded)
		}
	}
}

type logToolOutput struct {
	OK bool `json:"ok"`
}

func TestAddToolLogsSuccessfulCall(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&buf, nil))
	server := mcpsdk.NewServer(&mcpsdk.Implementation{Name: "test-server", Version: "1.0.0"}, nil)

	addTool(server, logger, &mcpsdk.Tool{Name: "test_tool"},
		func(ctx context.Context, req *mcpsdk.CallToolRequest, input struct{}) (
			*mcpsdk.CallToolResult, *logToolOutput, error,
		) {
			return nil, &logToolOutput{OK: true}, nil
		})

	session, cleanup := connectTestClient(t, server)
	defer cleanup()

	result, err := session.CallTool(context.Background(), &mcpsdk.CallToolParams{Name: "test_tool"})
	if err != nil {
		t.Fatalf("CallTool returned error: %v", err)
	}
	if result.IsError {
		t.Fatalf("CallTool IsError = true, want false")
	}

	logs := buf.String()
	for _, want := range []string{
		`msg="tool call started"`,
		`msg="tool call completed"`,
		`tool=test_tool`,
		`duration=`,
	} {
		if !strings.Contains(logs, want) {
			t.Fatalf("logs missing %q:\n%s", want, logs)
		}
	}
	if strings.Contains(logs, `msg="tool call failed"`) {
		t.Fatalf("logs include failure for successful call:\n%s", logs)
	}
}

func TestAddToolLogsFailedCall(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&buf, nil))
	server := mcpsdk.NewServer(&mcpsdk.Implementation{Name: "test-server", Version: "1.0.0"}, nil)
	handlerErr := errors.New("boom")

	addTool(server, logger, &mcpsdk.Tool{Name: "test_tool"},
		func(ctx context.Context, req *mcpsdk.CallToolRequest, input struct{}) (
			*mcpsdk.CallToolResult, *logToolOutput, error,
		) {
			return nil, nil, handlerErr
		})

	session, cleanup := connectTestClient(t, server)
	defer cleanup()

	result, err := session.CallTool(context.Background(), &mcpsdk.CallToolParams{Name: "test_tool"})
	if err != nil {
		t.Fatalf("CallTool returned protocol error: %v", err)
	}
	if !result.IsError {
		t.Fatalf("CallTool IsError = false, want true")
	}

	logs := buf.String()
	for _, want := range []string{
		`msg="tool call started"`,
		`msg="tool call failed"`,
		`tool=test_tool`,
		`duration=`,
		`error=boom`,
	} {
		if !strings.Contains(logs, want) {
			t.Fatalf("logs missing %q:\n%s", want, logs)
		}
	}
	if strings.Contains(logs, `msg="tool call completed"`) {
		t.Fatalf("logs include completion for failed call:\n%s", logs)
	}
}

func connectTestClient(t *testing.T, server *mcpsdk.Server) (*mcpsdk.ClientSession, func()) {
	t.Helper()

	serverTransport, clientTransport := mcpsdk.NewInMemoryTransports()
	client := mcpsdk.NewClient(&mcpsdk.Implementation{Name: "test-client", Version: "1.0.0"}, nil)

	ctx, cancel := context.WithCancel(context.Background())
	errc := make(chan error, 1)
	go func() {
		_, err := server.Connect(ctx, serverTransport, nil)
		errc <- err
	}()

	session, err := client.Connect(ctx, clientTransport, nil)
	if err != nil {
		cancel()
		t.Fatalf("client.Connect returned error: %v", err)
	}

	cleanup := func() {
		session.Close()
		cancel()
		if err := <-errc; err != nil && err != context.Canceled {
			t.Fatalf("server.Connect returned error: %v", err)
		}
	}

	return session, cleanup
}
