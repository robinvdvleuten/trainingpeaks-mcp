package mcp

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"strings"
	"testing"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/robinvdvleuten/trainingpeaks-mcp/api"
	"golang.org/x/oauth2"
)

func TestNewServerRegistersEndpointAlignedTools(t *testing.T) {
	t.Parallel()

	apiClient, err := api.NewClient(api.WithToken(&oauth2.Token{AccessToken: "test-token"}))
	if err != nil {
		t.Fatalf("api.NewClient returned error: %v", err)
	}

	serverTransport, clientTransport := mcpsdk.NewInMemoryTransports()
	server := NewServer(apiClient)
	client := mcpsdk.NewClient(&mcpsdk.Implementation{Name: "test-client", Version: "1.0.0"}, nil)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	errc := make(chan error, 1)
	go func() {
		_, err := server.Connect(ctx, serverTransport, nil)
		errc <- err
	}()

	session, err := client.Connect(ctx, clientTransport, nil)
	if err != nil {
		t.Fatalf("client.Connect returned error: %v", err)
	}
	defer session.Close()

	result, err := session.ListTools(ctx, nil)
	if err != nil {
		t.Fatalf("ListTools returned error: %v", err)
	}

	tools := make(map[string]bool, len(result.Tools))
	descriptions := make(map[string]string, len(result.Tools))
	for _, tool := range result.Tools {
		tools[tool.Name] = true
		descriptions[tool.Name] = tool.Description

		if tool.Annotations == nil {
			t.Fatalf("tool %q annotations are nil", tool.Name)
		}
		if !tool.Annotations.ReadOnlyHint {
			t.Fatalf("tool %q readOnlyHint = false, want true", tool.Name)
		}
		if tool.Annotations.DestructiveHint == nil {
			t.Fatalf("tool %q destructiveHint is nil", tool.Name)
		}
		if *tool.Annotations.DestructiveHint {
			t.Fatalf("tool %q destructiveHint = true, want false", tool.Name)
		}
		if tool.Annotations.OpenWorldHint == nil {
			t.Fatalf("tool %q openWorldHint is nil", tool.Name)
		}
		if !*tool.Annotations.OpenWorldHint {
			t.Fatalf("tool %q openWorldHint = false, want true", tool.Name)
		}
	}

	want := []string{
		"get_user",
		"get_workout_types",
		"get_availability",
		"get_calendar_notes",
		"get_atp",
		"get_calendar_note",
		"get_calendar_note_comments",
		"get_workouts",
		"get_workout",
		"get_workout_details",
		"get_workout_detail_data",
		"get_workout_analysis",
		"get_private_workout_note",
		"get_performance_data",
		"get_weekly_summary",
		"get_consolidated_timed_metrics",
		"get_nutrition",
		"get_peaks",
		"get_all_peaks",
		"get_personalrecord_workout",
		"get_equipment",
		"get_events",
		"get_focus_event",
		"get_next_planned_event",
		"get_settings",
		"get_pool_length_settings",
		"get_libraries",
		"get_library_items",
		"get_library_item",
	}
	for _, name := range want {
		if !tools[name] {
			t.Fatalf("tool %q is not registered; registered tools: %v", name, tools)
		}
	}
	if len(tools) != len(want) {
		t.Fatalf("registered %d tools, want %d: %v", len(tools), len(want), tools)
	}

	for _, name := range []string{"get_athlete_id", "get_workout_peaks"} {
		if tools[name] {
			t.Fatalf("removed tool %q is still registered", name)
		}
	}
	for _, name := range []string{"get_workouts", "get_workout"} {
		description := descriptions[name]
		if !strings.Contains(description, "planned targets") {
			t.Fatalf("tool %q description %q does not mention planned targets", name, description)
		}
		if !strings.Contains(description, "structure") {
			t.Fatalf("tool %q description %q does not mention structure", name, description)
		}
	}

	cancel()
	if err := <-errc; err != nil && err != context.Canceled {
		t.Fatalf("server.Connect returned error: %v", err)
	}
}

func TestParseIncludeTimeSeries(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		value      any
		want       bool
		wantFields []string
	}{
		{name: "nil", value: nil, want: false},
		{name: "false", value: false, want: false},
		{name: "true", value: true, want: true},
		{name: "string slice", value: []string{"Power", "HeartRate"}, want: true, wantFields: []string{"Power", "HeartRate"}},
		{name: "any slice", value: []any{"Power", "HeartRate"}, want: true, wantFields: []string{"Power", "HeartRate"}},
		{name: "invalid", value: "Power", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, gotFields := parseIncludeTimeSeries(tt.value)
			if got != tt.want {
				t.Fatalf("include = %v, want %v", got, tt.want)
			}
			if strings.Join(gotFields, ",") != strings.Join(tt.wantFields, ",") {
				t.Fatalf("fields = %v, want %v", gotFields, tt.wantFields)
			}
		})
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

	addTool(server, logger, &mcpsdk.Tool{Name: "test_tool"}, readOnlyToolAnnotations(),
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

	addTool(server, logger, &mcpsdk.Tool{Name: "test_tool"}, readOnlyToolAnnotations(),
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
