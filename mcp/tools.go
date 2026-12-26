package mcp

import (
	"context"
	"log/slog"
	"reflect"
	"time"

	"github.com/google/jsonschema-go/jsonschema"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/robinvdvleuten/trainingpeaks-mcp/api"
)

// registerTools registers all MCP tools. Each maps 1:1 to an API service
// method, except composed tools such as get_weekly_summary. Tools that change
// TrainingPeaks data are left out entirely when readOnly is set.
func registerTools(server *mcp.Server, client *api.Client, logger *slog.Logger, readOnly bool) {
	registerUserTools(server, client, logger)
	registerCalendarTools(server, client, logger)
	registerWorkoutTools(server, client, logger)
	registerStrengthTools(server, client, logger)
	registerPerformanceTools(server, client, logger)
	registerMetricsTools(server, client, logger)
	registerPeaksTools(server, client, logger)
	registerEquipmentTools(server, client, logger)
	registerEventsTools(server, client, logger)
	registerSettingsTools(server, client, logger)
	registerZoneMethodsTool(server, client, logger)
	registerLibraryTools(server, client, logger)
	registerPlanTools(server, client, logger)
	registerGroupsTools(server, client, logger)
	if !readOnly {
		registerWriteTools(server, client, logger)
	}
}

// addTool registers a read-only tool, logging each call.
func addTool[In, Out any](server *mcp.Server, logger *slog.Logger, tool *mcp.Tool, handler mcp.ToolHandlerFor[In, Out]) {
	destructive, openWorld := false, true
	tool.Annotations = &mcp.ToolAnnotations{
		ReadOnlyHint:    true,
		DestructiveHint: &destructive,
		OpenWorldHint:   &openWorld,
	}
	registerTool(server, logger, tool, handler)
}

// addWriteTool registers a tool that changes TrainingPeaks data. destructive
// marks tools that overwrite or remove data; idempotent marks tools whose
// repeated calls have no further effect (creates and comments are not).
func addWriteTool[In, Out any](server *mcp.Server, logger *slog.Logger, tool *mcp.Tool, destructive, idempotent bool, handler mcp.ToolHandlerFor[In, Out]) {
	openWorld := true
	tool.Annotations = &mcp.ToolAnnotations{
		DestructiveHint: &destructive,
		IdempotentHint:  idempotent,
		OpenWorldHint:   &openWorld,
	}
	registerTool(server, logger, tool, handler)
}

func registerTool[In, Out any](server *mcp.Server, logger *slog.Logger, tool *mcp.Tool, handler mcp.ToolHandlerFor[In, Out]) {
	wrapped := func(ctx context.Context, req *mcp.CallToolRequest, input In) (
		*mcp.CallToolResult, Out, error,
	) {
		start := time.Now()
		logger.InfoContext(ctx, "tool call started", "tool", tool.Name)

		result, output, err := handler(ctx, req, input)
		if err != nil {
			logger.ErrorContext(ctx, "tool call failed", "tool", tool.Name, "duration", time.Since(start), "error", err)
			return result, output, err
		}

		logger.InfoContext(ctx, "tool call completed", "tool", tool.Name, "duration", time.Since(start))
		return result, output, nil
	}
	tool.OutputSchema = sanitizedSchemaFor[Out]()
	mcp.AddTool(server, tool, wrapped)
}

// sanitizedSchemaFor infers the JSON Schema for Out and replaces every
// unrestricted subschema with an explicit object-form equivalent. The inferrer
// emits the boolean schema `true` for Go `any` fields (e.g. syncedTo,
// swimLengthList); that is valid JSON Schema, but claude.ai and Claude Desktop
// only accept object-form schemas and reject the ENTIRE tool list over a single
// `true` — which breaks the connector's tools refresh.
func sanitizedSchemaFor[Out any]() *jsonschema.Schema {
	rt := reflect.TypeFor[Out]()
	// Mirror the SDK's inference: a pointer output derives its schema from the
	// element type.
	if rt.Kind() == reflect.Pointer {
		rt = rt.Elem()
	}
	schema, err := jsonschema.ForType(rt, &jsonschema.ForOptions{})
	if err != nil {
		// Fall back to SDK inference; it will surface the same error on AddTool.
		return nil
	}
	sanitizeSchema(schema)
	return schema
}

// anyValueSchema accepts any JSON value, expressed in object form so strict
// clients don't choke on the boolean shorthand `true`.
func anyValueSchema() *jsonschema.Schema {
	return &jsonschema.Schema{Types: []string{"null", "boolean", "number", "string", "array", "object"}}
}

func isUnrestrictedSchema(s *jsonschema.Schema) bool {
	return s != nil && reflect.DeepEqual(*s, jsonschema.Schema{})
}

// sanitizeSchema walks the schema tree and rewrites unrestricted subschemas
// into anyValueSchema. It covers the subschema slots the inferrer can populate.
func sanitizeSchema(s *jsonschema.Schema) {
	if s == nil {
		return
	}
	fix := func(sub **jsonschema.Schema) {
		if isUnrestrictedSchema(*sub) {
			*sub = anyValueSchema()
		} else {
			sanitizeSchema(*sub)
		}
	}
	for name, sub := range s.Properties {
		if isUnrestrictedSchema(sub) {
			s.Properties[name] = anyValueSchema()
		} else {
			sanitizeSchema(sub)
		}
	}
	for name, sub := range s.Defs {
		if isUnrestrictedSchema(sub) {
			s.Defs[name] = anyValueSchema()
		} else {
			sanitizeSchema(sub)
		}
	}
	fix(&s.Items)
	fix(&s.AdditionalProperties)
	for i := range s.ItemsArray {
		fix(&s.ItemsArray[i])
	}
	for i := range s.PrefixItems {
		fix(&s.PrefixItems[i])
	}
	for i := range s.AnyOf {
		fix(&s.AnyOf[i])
	}
	for i := range s.AllOf {
		fix(&s.AllOf[i])
	}
	for i := range s.OneOf {
		fix(&s.OneOf[i])
	}
}

type WorkoutTypesOutput struct {
	WorkoutTypes []api.WorkoutType `json:"workoutTypes"`
}

type AvailabilityOutput struct {
	Availability []api.Availability `json:"availability"`
}

type CalendarNotesOutput struct {
	Notes []api.CalendarNote `json:"notes"`
}

type WorkoutsOutput struct {
	Workouts []api.WorkoutSummary `json:"workouts"`
}

type EquipmentOutput struct {
	Equipment []api.Equipment `json:"equipment"`
}

type EventsOutput struct {
	Events []api.RaceEvent `json:"events"`
}

type ConsolidatedTimedMetricsOutput struct {
	Metrics []map[string]any `json:"metrics"`
}

type NutritionOutput struct {
	Nutrition []map[string]any `json:"nutrition"`
}

type ATPOutput struct {
	ATP []map[string]any `json:"atp"`
}

type WorkoutCommentsOutput struct {
	Comments []map[string]any `json:"comments"`
}

type CalendarNoteCommentsOutput struct {
	Comments []map[string]any `json:"comments"`
}

type RawObjectOutput struct {
	// Left out when TrainingPeaks answers 204, as it does for a workout without a
	// private note: null would not pass the output schema.
	Data map[string]any `json:"data,omitempty"`
}

type LibrariesOutput struct {
	Libraries []map[string]any `json:"libraries"`
}

type TrainingPlansOutput struct {
	Plans []map[string]any `json:"plans"`
}

type TrainingPlanOutput struct {
	Plan map[string]any `json:"plan"`
}

type LibraryItemsOutput struct {
	Items []map[string]any `json:"items"`
}

type LibraryItemOutput struct {
	Item map[string]any `json:"item"`
}

type AthleteIDInput struct {
	AthleteID int `json:"athleteId"`
}

type DateRangeInput struct {
	AthleteID int    `json:"athleteId"`
	StartDate string `json:"startDate"`
	EndDate   string `json:"endDate"`
}

func registerUserTools(server *mcp.Server, client *api.Client, logger *slog.Logger) {
	addTool(server, logger, &mcp.Tool{
		Name:        "get_profile",
		Description: "Get the signed-in user's profile, including the athleteId most other tools require. athletes lists every athlete the user can see: their own for an athlete account, the roster for a coach, whose athleteIds the other tools accept",
	}, func(ctx context.Context, req *mcp.CallToolRequest, input struct{}) (
		*mcp.CallToolResult, *api.User, error,
	) {
		user, err := client.User.Get(ctx)
		return nil, user, err
	})
}

func registerCalendarTools(server *mcp.Server, client *api.Client, logger *slog.Logger) {
	addTool(server, logger, &mcp.Tool{
		Name:        "get_workout_types",
		Description: "Get the master list of workout types and subtypes",
	}, func(ctx context.Context, req *mcp.CallToolRequest, input struct{}) (
		*mcp.CallToolResult, *WorkoutTypesOutput, error,
	) {
		types, err := client.Calendar.GetWorkoutTypes(ctx)
		if err != nil {
			return nil, nil, err
		}
		return nil, &WorkoutTypesOutput{WorkoutTypes: types}, nil
	})

	addTool(server, logger, &mcp.Tool{
		Name:        "get_availability",
		Description: "Get athlete availability periods for a date range. Requires athleteId, startDate (YYYY-MM-DD), endDate (YYYY-MM-DD)",
	}, func(ctx context.Context, req *mcp.CallToolRequest, input DateRangeInput) (
		*mcp.CallToolResult, *AvailabilityOutput, error,
	) {
		availability, err := client.Calendar.GetAvailability(ctx, input.AthleteID, input.StartDate, input.EndDate)
		if err != nil {
			return nil, nil, err
		}
		return nil, &AvailabilityOutput{Availability: availability}, nil
	})

	addTool(server, logger, &mcp.Tool{
		Name:        "get_calendar_notes",
		Description: "Get calendar notes and announcements for a date range. Requires athleteId, startDate (YYYY-MM-DD), endDate (YYYY-MM-DD)",
	}, func(ctx context.Context, req *mcp.CallToolRequest, input DateRangeInput) (
		*mcp.CallToolResult, *CalendarNotesOutput, error,
	) {
		notes, err := client.Calendar.GetNotes(ctx, input.AthleteID, input.StartDate, input.EndDate)
		if err != nil {
			return nil, nil, err
		}
		return nil, &CalendarNotesOutput{Notes: notes}, nil
	})

	addTool(server, logger, &mcp.Tool{
		Name:        "get_atp",
		Description: "Get Annual Training Plan data from /fitness/v1/athletes/{athleteId}/atp/{startDate}/{endDate}. Requires athleteId, startDate (YYYY-MM-DD), endDate (YYYY-MM-DD)",
	}, func(ctx context.Context, req *mcp.CallToolRequest, input DateRangeInput) (
		*mcp.CallToolResult, *ATPOutput, error,
	) {
		atp, err := client.Calendar.GetATP(ctx, input.AthleteID, input.StartDate, input.EndDate)
		if err != nil {
			return nil, nil, err
		}
		return nil, &ATPOutput{ATP: atp}, nil
	})

	addTool(server, logger, &mcp.Tool{
		Name:        "get_calendar_note",
		Description: "Get a calendar note from /fitness/v1/athletes/{athleteId}/calendarNote/{noteId}. Requires athleteId and noteId",
	}, func(ctx context.Context, req *mcp.CallToolRequest, input NoteIDInput) (
		*mcp.CallToolResult, *api.CalendarNote, error,
	) {
		note, err := client.Calendar.GetNote(ctx, input.AthleteID, input.NoteID)
		return nil, note, err
	})

	addTool(server, logger, &mcp.Tool{
		Name:        "get_calendar_note_comments",
		Description: "Get calendar note comments from /fitness/v1/athletes/{athleteId}/calendarNote/{noteId}/comments. Requires athleteId and noteId",
	}, func(ctx context.Context, req *mcp.CallToolRequest, input NoteIDInput) (
		*mcp.CallToolResult, *CalendarNoteCommentsOutput, error,
	) {
		comments, err := client.Calendar.GetNoteComments(ctx, input.AthleteID, input.NoteID)
		if err != nil {
			return nil, nil, err
		}
		return nil, &CalendarNoteCommentsOutput{Comments: comments}, nil
	})
}

type WorkoutIDInput struct {
	AthleteID int `json:"athleteId"`
	WorkoutID int `json:"workoutId"`
}

type WorkoutAnalysisInput struct {
	WorkoutIDInput
	IncludeTimeSeries bool     `json:"includeTimeSeries,omitempty"`
	TimeSeriesFields  []string `json:"timeSeriesFields,omitempty"`
}

type WorkoutIDOnlyInput struct {
	WorkoutID int `json:"workoutId"`
}

type WorkoutDetailDataInput struct {
	WorkoutIDInput
	IncludeSamples bool `json:"includeSamples,omitempty"`
}

type NoteIDInput struct {
	AthleteID int `json:"athleteId"`
	NoteID    int `json:"noteId"`
}

type LibraryIDInput struct {
	LibraryID int `json:"libraryId"`
}

type PlanIDInput struct {
	PlanID int `json:"planId"`
}

type LibraryItemIDInput struct {
	LibraryID int `json:"libraryId"`
	ItemID    int `json:"itemId"`
}

func registerWorkoutTools(server *mcp.Server, client *api.Client, logger *slog.Logger) {
	addTool(server, logger, &mcp.Tool{
		Name:        "get_workouts",
		Description: "Get workouts within a date range, including planned targets and normalized interval structure when TrainingPeaks returns them. Structured strength workouts (TrainingPeaks Strength feature) are not included here; use get_strength_workouts for those. Requires athleteId (>0), startDate (YYYY-MM-DD), endDate (YYYY-MM-DD). Call get_profile first for athleteId; do not guess or use 0",
	}, func(ctx context.Context, req *mcp.CallToolRequest, input DateRangeInput) (
		*mcp.CallToolResult, *WorkoutsOutput, error,
	) {
		workouts, err := client.Workouts.List(ctx, input.AthleteID, input.StartDate, input.EndDate)
		if err != nil {
			return nil, nil, err
		}
		return nil, &WorkoutsOutput{Workouts: workouts}, nil
	})

	addTool(server, logger, &mcp.Tool{
		Name:        "get_workout",
		Description: "Get a single workout by ID, including completed summary fields, planned targets, normalized interval structure, and raw structure when available. Requires athleteId and workoutId",
	}, func(ctx context.Context, req *mcp.CallToolRequest, input WorkoutIDInput) (
		*mcp.CallToolResult, *api.WorkoutSummary, error,
	) {
		workout, err := client.Workouts.Get(ctx, input.AthleteID, input.WorkoutID)
		return nil, workout, err
	})

	addTool(server, logger, &mcp.Tool{
		Name:        "get_workout_comments",
		Description: "Get the comment thread on a workout (athlete and coach comments with commenter name and dateCreated). Requires athleteId and workoutId. For the private note use get_workout_private_note",
	}, func(ctx context.Context, req *mcp.CallToolRequest, input WorkoutIDInput) (
		*mcp.CallToolResult, *WorkoutCommentsOutput, error,
	) {
		// TrainingPeaks has no GET endpoint for comments (v2 .../comments only
		// accepts POST); the thread comes embedded in the workout itself.
		workout, err := client.Workouts.Get(ctx, input.AthleteID, input.WorkoutID)
		if err != nil {
			return nil, nil, err
		}
		comments := workout.WorkoutComments
		if comments == nil {
			comments = []map[string]any{}
		}
		return nil, &WorkoutCommentsOutput{Comments: comments}, nil
	})

	addTool(server, logger, &mcp.Tool{
		Name:        "get_workout_details",
		Description: "Get workout details from /fitness/v6/athletes/{athleteId}/workouts/{workoutId}/details. Requires athleteId and workoutId",
	}, func(ctx context.Context, req *mcp.CallToolRequest, input WorkoutIDInput) (
		*mcp.CallToolResult, *api.WorkoutDetails, error,
	) {
		details, err := client.Workouts.GetDetails(ctx, input.AthleteID, input.WorkoutID)
		return nil, details, err
	})

	addTool(server, logger, &mcp.Tool{
		Name:        "get_workout_detail_data",
		Description: "Get workout detail data from /fitness/v6/athletes/{athleteId}/workouts/{workoutId}/detaildata: totalStats, per-lap lapsStats, mean-max peak curves (peakPowers/peakHeartRates/peakSpeeds/peakCadences/peakSpeedsByDistance), GPS boundingBox, and the time-series channel set. Requires athleteId and workoutId. Optional includeSamples (boolean) also returns the raw time-series samples (can be large; omitted by default).",
	}, func(ctx context.Context, req *mcp.CallToolRequest, input WorkoutDetailDataInput) (
		*mcp.CallToolResult, *api.WorkoutDetailData, error,
	) {
		detailData, err := client.Workouts.GetDetailData(ctx, input.AthleteID, input.WorkoutID, input.IncludeSamples)
		return nil, detailData, err
	})

	addTool(server, logger, &mcp.Tool{
		Name:        "get_workout_analysis",
		Description: "Get workout analysis including totals, data channels, zones, lapData, and lapColumns. Requires athleteId and workoutId. Optional includeTimeSeries (boolean) returns raw time-series points; optional timeSeriesFields limits them to specific fields such as [\"Power\", \"HeartRate\"].",
	}, func(ctx context.Context, req *mcp.CallToolRequest, input WorkoutAnalysisInput) (
		*mcp.CallToolResult, *api.WorkoutAnalysis, error,
	) {
		analysis, err := client.Analysis.GetWorkoutAnalysis(ctx, input.AthleteID, input.WorkoutID, input.IncludeTimeSeries, input.TimeSeriesFields)
		return nil, analysis, err
	})

	addTool(server, logger, &mcp.Tool{
		Name:        "get_workout_private_note",
		Description: "Get private workout note from /fitness/v6/workouts/{workoutId}/privateWorkoutNote. Without data in the result, the workout has no private note. Requires workoutId",
	}, func(ctx context.Context, req *mcp.CallToolRequest, input WorkoutIDOnlyInput) (
		*mcp.CallToolResult, *RawObjectOutput, error,
	) {
		note, err := client.Workouts.GetPrivateWorkoutNote(ctx, input.WorkoutID)
		if err != nil {
			return nil, nil, err
		}
		return nil, &RawObjectOutput{Data: note}, nil
	})
}

type StrengthLibraryItemsOutput struct {
	Items []api.StrengthLibraryItem `json:"items"`
}

type StrengthWorkoutsOutput struct {
	Workouts []api.StrengthWorkoutSummary `json:"workouts"`
}

func registerStrengthTools(server *mcp.Server, client *api.Client, logger *slog.Logger) {
	addTool(server, logger, &mcp.Tool{
		Name:        "get_strength_workouts",
		Description: "Get structured strength workouts (TrainingPeaks Strength feature) within a date range, including compliance, per-exercise sequence summaries, RPE, and feel. These workouts are not returned by get_workouts. The strength calendar is keyed by the athlete's own ID, so athleteId doubles as the calendar ID. Requires athleteId (>0), startDate (YYYY-MM-DD), endDate (YYYY-MM-DD). Call get_profile first for athleteId; do not guess or use 0",
	}, func(ctx context.Context, req *mcp.CallToolRequest, input DateRangeInput) (
		*mcp.CallToolResult, *StrengthWorkoutsOutput, error,
	) {
		workouts, err := client.Strength.List(ctx, input.AthleteID, input.StartDate, input.EndDate)
		if err != nil {
			return nil, nil, err
		}
		return nil, &StrengthWorkoutsOutput{Workouts: workouts}, nil
	})

	addTool(server, logger, &mcp.Tool{
		Name:        "get_strength_workout",
		Description: "Get a single structured strength workout with its full structure: blocks, exercise prescriptions, and sets with prescribed and executed values (reps, weight, etc.). Requires workoutId, the numeric id from get_strength_workouts results",
	}, func(ctx context.Context, req *mcp.CallToolRequest, input WorkoutIDOnlyInput) (
		*mcp.CallToolResult, *api.StrengthWorkoutDetail, error,
	) {
		workout, err := client.Strength.Get(ctx, input.WorkoutID)
		return nil, workout, err
	})

	addTool(server, logger, &mcp.Tool{
		Name:        "get_strength_workout_summary",
		Description: "Get a strength workout's completion summary: completed vs total blocks, prescriptions and sets, compliance, per-exercise sequence summary, RPE and feel. Lighter than get_strength_workout. Requires workoutId, the numeric id from get_strength_workouts results",
	}, func(ctx context.Context, req *mcp.CallToolRequest, input WorkoutIDOnlyInput) (
		*mcp.CallToolResult, *api.StrengthWorkoutSummary, error,
	) {
		summary, err := client.Strength.GetSummary(ctx, input.WorkoutID)
		return nil, summary, err
	})

	addTool(server, logger, &mcp.Tool{
		Name:        "get_strength_library_items",
		Description: "List the strength workout templates in a workout library, each with its id, title and full structure (blocks, exercises, sets, coach notes). Libraries without strength templates return an empty list. Requires libraryId (from get_libraries). Use an item's id with schedule_strength_library_item",
	}, func(ctx context.Context, req *mcp.CallToolRequest, input LibraryIDInput) (
		*mcp.CallToolResult, *StrengthLibraryItemsOutput, error,
	) {
		items, err := client.Strength.ListLibraryItems(ctx, input.LibraryID)
		if err != nil {
			return nil, nil, err
		}
		if items == nil {
			items = []api.StrengthLibraryItem{}
		}
		return nil, &StrengthLibraryItemsOutput{Items: items}, nil
	})

	addTool(server, logger, &mcp.Tool{
		Name:        "search_strength_exercises",
		Description: "Search the strength exercise library of the TrainingPeaks workout builder: TrainingPeaks' exercises plus any the user created. Provide query (case-insensitive; matches title, alternate titles and muscle groups) and/or muscleGroup (matches a primary or secondary muscle group, e.g. Quads, Hamstrings, Abs). Optional limit (1-100, default 20). Returns each exercise's exerciseId, title, alternate titles, primary and secondary muscle groups, whether it is Garmin-supported and whether the user can edit it (their own exercise).",
	}, func(ctx context.Context, req *mcp.CallToolRequest, input SearchExercisesInput) (
		*mcp.CallToolResult, *ExercisesOutput, error,
	) {
		library, err := client.Strength.ListExercises(ctx)
		if err != nil {
			return nil, nil, err
		}
		exercises, err := searchExercises(library, input.Query, input.MuscleGroup, input.Limit)
		if err != nil {
			return nil, nil, err
		}
		return nil, &ExercisesOutput{Exercises: exercises, Count: len(exercises)}, nil
	})
}

type SearchExercisesInput struct {
	Query       string `json:"query,omitempty"`
	MuscleGroup string `json:"muscleGroup,omitempty"`
	Limit       int    `json:"limit,omitempty"`
}

type ExercisesOutput struct {
	Exercises []api.StrengthLibraryExercise `json:"exercises"`
	Count     int                           `json:"count"`
}

type PerformanceDataInput struct {
	DateRangeInput
	ATLConstant int `json:"atlConstant,omitempty"`
	CTLConstant int `json:"ctlConstant,omitempty"`
}

func registerPerformanceTools(server *mcp.Server, client *api.Client, logger *slog.Logger) {
	addTool(server, logger, &mcp.Tool{
		Name:        "get_performance_data",
		Description: "Get TrainingPeaks performance data for a date range, including CTL, ATL, TSB, TSS, and IF when TrainingPeaks returns them. Requires athleteId, startDate (YYYY-MM-DD), endDate (YYYY-MM-DD). Optional atlConstant (default 7), ctlConstant (default 42)",
	}, func(ctx context.Context, req *mcp.CallToolRequest, input PerformanceDataInput) (
		*mcp.CallToolResult, *api.PerformanceDataResponse, error,
	) {
		opts := &api.PerformanceDataOptions{
			ATLConstant: input.ATLConstant,
			CTLConstant: input.CTLConstant,
		}
		metrics, err := client.Performance.GetData(ctx, input.AthleteID, input.StartDate, input.EndDate, opts)
		return nil, metrics, err
	})

	addTool(server, logger, &mcp.Tool{
		Name:        "get_weekly_summary",
		Description: "Get a combined Monday-Sunday weekly summary with workouts, actual and planned TSS and duration totals (each summed only from workouts that report that value; planned values never stand in for missing actual ones), and end-of-week CTL/ATL/TSB. Requires athleteId. Optional weekOf (YYYY-MM-DD, defaults to today).",
	}, func(ctx context.Context, req *mcp.CallToolRequest, input WeeklySummaryInput) (
		*mcp.CallToolResult, *WeeklySummaryOutput, error,
	) {
		summary, err := weeklySummary(ctx, client, input, time.Now)
		return nil, summary, err
	})
}

func registerMetricsTools(server *mcp.Server, client *api.Client, logger *slog.Logger) {
	addTool(server, logger, &mcp.Tool{
		Name:        "get_metrics",
		Description: "Get health metrics from /metrics/v3/athletes/{athleteId}/consolidatedtimedmetrics/{startDate}/{endDate}. Requires athleteId, startDate (YYYY-MM-DD), endDate (YYYY-MM-DD)",
	}, func(ctx context.Context, req *mcp.CallToolRequest, input DateRangeInput) (
		*mcp.CallToolResult, *ConsolidatedTimedMetricsOutput, error,
	) {
		metrics, err := client.Metrics.GetConsolidatedTimedMetrics(ctx, input.AthleteID, input.StartDate, input.EndDate)
		if err != nil {
			return nil, nil, err
		}
		return nil, &ConsolidatedTimedMetricsOutput{Metrics: metrics}, nil
	})

	addTool(server, logger, &mcp.Tool{
		Name:        "get_nutrition",
		Description: "Get nutrition data from /fitness/v1/athletes/{athleteId}/nutrition/{startDate}/{endDate}. Requires athleteId, startDate (YYYY-MM-DD), endDate (YYYY-MM-DD)",
	}, func(ctx context.Context, req *mcp.CallToolRequest, input DateRangeInput) (
		*mcp.CallToolResult, *NutritionOutput, error,
	) {
		nutrition, err := client.Metrics.GetNutrition(ctx, input.AthleteID, input.StartDate, input.EndDate)
		if err != nil {
			return nil, nil, err
		}
		return nil, &NutritionOutput{Nutrition: nutrition}, nil
	})
}

type PeaksOutput struct {
	Peaks []map[string]any `json:"peaks"`
}

type GetPeaksInput struct {
	AthleteID int    `json:"athleteId"`
	Sport     string `json:"sport"`
	Type      string `json:"type"`
	StartDate string `json:"startDate,omitempty"`
	EndDate   string `json:"endDate,omitempty"`
	Limit     int    `json:"limit,omitempty"`
}

type GetAllPeaksInput struct {
	AthleteID int    `json:"athleteId"`
	Sport     string `json:"sport"`
	StartDate string `json:"startDate,omitempty"`
	EndDate   string `json:"endDate,omitempty"`
	Limit     int    `json:"limit,omitempty"`
}

func registerPeaksTools(server *mcp.Server, client *api.Client, logger *slog.Logger) {
	addTool(server, logger, &mcp.Tool{
		Name:        "get_peaks",
		Description: "Get peaks/personal records for a specific sport and type from /personalrecord/v2/athletes/{athleteId}/{sport}. Requires athleteId, sport (Bike/Run), type (prType, e.g. power5min, speed5K). Optional: startDate, endDate (default ~10 years), limit",
	}, func(ctx context.Context, req *mcp.CallToolRequest, input GetPeaksInput) (
		*mcp.CallToolResult, *PeaksOutput, error,
	) {
		opts := &api.ListPeaksOptions{
			StartDate: input.StartDate,
			EndDate:   input.EndDate,
			Limit:     input.Limit,
		}
		peaks, err := client.Peaks.Get(ctx, input.AthleteID, input.Sport, input.Type, opts)
		if err != nil {
			return nil, nil, err
		}
		return nil, &PeaksOutput{Peaks: peaks}, nil
	})

	addTool(server, logger, &mcp.Tool{
		Name:        "get_all_peaks",
		Description: "Get all peaks/personal records for a sport by querying every PR type. Requires athleteId, sport (Bike/Run). Optional: startDate, endDate, limit (keeps the first records of each PR type in TrainingPeaks' order, where rank 0 is the best; use 1 when only the best matters). Each record is tagged with its prType.",
	}, func(ctx context.Context, req *mcp.CallToolRequest, input GetAllPeaksInput) (
		*mcp.CallToolResult, *PeaksOutput, error,
	) {
		opts := &api.ListPeaksOptions{
			StartDate: input.StartDate,
			EndDate:   input.EndDate,
			Limit:     input.Limit,
		}
		peaks, err := client.Peaks.GetAll(ctx, input.AthleteID, input.Sport, opts)
		if err != nil {
			return nil, nil, err
		}
		return nil, &PeaksOutput{Peaks: peaks}, nil
	})

	addTool(server, logger, &mcp.Tool{
		Name:        "get_workout_personal_records",
		Description: "Get personal records for a workout from /personalrecord/v2/athletes/{athleteId}/workouts/{workoutId}. Requires athleteId and workoutId",
	}, func(ctx context.Context, req *mcp.CallToolRequest, input WorkoutIDInput) (
		*mcp.CallToolResult, *api.PersonalRecordWorkout, error,
	) {
		records, err := client.Peaks.GetPersonalRecordWorkout(ctx, input.AthleteID, input.WorkoutID)
		return nil, records, err
	})
}

func registerEquipmentTools(server *mcp.Server, client *api.Client, logger *slog.Logger) {
	addTool(server, logger, &mcp.Tool{
		Name:        "get_equipment",
		Description: "Get all equipment (shoes, bikes, etc.) with distance tracking. Requires athleteId",
	}, func(ctx context.Context, req *mcp.CallToolRequest, input AthleteIDInput) (
		*mcp.CallToolResult, *EquipmentOutput, error,
	) {
		equipment, err := client.Equipment.List(ctx, input.AthleteID)
		if err != nil {
			return nil, nil, err
		}
		return nil, &EquipmentOutput{Equipment: equipment}, nil
	})
}

func registerEventsTools(server *mcp.Server, client *api.Client, logger *slog.Logger) {
	addTool(server, logger, &mcp.Tool{
		Name:        "get_events",
		Description: "Get races and events for a date range. Requires athleteId, startDate (YYYY-MM-DD), endDate (YYYY-MM-DD)",
	}, func(ctx context.Context, req *mcp.CallToolRequest, input DateRangeInput) (
		*mcp.CallToolResult, *EventsOutput, error,
	) {
		events, err := client.Events.List(ctx, input.AthleteID, input.StartDate, input.EndDate)
		if err != nil {
			return nil, nil, err
		}
		return nil, &EventsOutput{Events: events}, nil
	})

	addTool(server, logger, &mcp.Tool{
		Name:        "get_focus_event",
		Description: "Get focus event from /fitness/v6/athletes/{athleteId}/events/focusevent. Requires athleteId",
	}, func(ctx context.Context, req *mcp.CallToolRequest, input AthleteIDInput) (
		*mcp.CallToolResult, *api.RaceEvent, error,
	) {
		event, err := client.Events.GetFocusEvent(ctx, input.AthleteID)
		return nil, event, err
	})

	addTool(server, logger, &mcp.Tool{
		Name:        "get_next_planned_event",
		Description: "Get next planned event from /fitness/v6/athletes/{athleteId}/events/nextplannedevent. Requires athleteId",
	}, func(ctx context.Context, req *mcp.CallToolRequest, input AthleteIDInput) (
		*mcp.CallToolResult, *api.RaceEvent, error,
	) {
		event, err := client.Events.GetNextPlannedEvent(ctx, input.AthleteID)
		return nil, event, err
	})
}

func registerSettingsTools(server *mcp.Server, client *api.Client, logger *slog.Logger) {
	addTool(server, logger, &mcp.Tool{
		Name:        "get_settings",
		Description: "Get athlete settings including profile info and training zones. Requires athleteId",
	}, func(ctx context.Context, req *mcp.CallToolRequest, input AthleteIDInput) (
		*mcp.CallToolResult, *api.AthleteSettings, error,
	) {
		settings, err := client.Settings.Get(ctx, input.AthleteID)
		return nil, settings, err
	})

	addTool(server, logger, &mcp.Tool{
		Name:        "get_pool_length_settings",
		Description: "Get pool length settings from /fitness/v1/athletes/{athleteId}/poollengthsettings. Requires athleteId",
	}, func(ctx context.Context, req *mcp.CallToolRequest, input AthleteIDInput) (
		*mcp.CallToolResult, *RawObjectOutput, error,
	) {
		settings, err := client.Settings.GetPoolLengthSettings(ctx, input.AthleteID)
		if err != nil {
			return nil, nil, err
		}
		return nil, &RawObjectOutput{Data: settings}, nil
	})
}

func registerLibraryTools(server *mcp.Server, client *api.Client, logger *slog.Logger) {
	addTool(server, logger, &mcp.Tool{
		Name:        "get_libraries",
		Description: "Get workout libraries from /exerciselibrary/v2/libraries",
	}, func(ctx context.Context, req *mcp.CallToolRequest, input struct{}) (
		*mcp.CallToolResult, *LibrariesOutput, error,
	) {
		libraries, err := client.Library.GetLibraries(ctx)
		if err != nil {
			return nil, nil, err
		}
		return nil, &LibrariesOutput{Libraries: libraries}, nil
	})

	addTool(server, logger, &mcp.Tool{
		Name:        "get_library_items",
		Description: "Get workout library items from /exerciselibrary/v2/libraries/{libraryId}/items. Requires libraryId",
	}, func(ctx context.Context, req *mcp.CallToolRequest, input LibraryIDInput) (
		*mcp.CallToolResult, *LibraryItemsOutput, error,
	) {
		items, err := client.Library.GetLibraryItems(ctx, input.LibraryID)
		if err != nil {
			return nil, nil, err
		}
		return nil, &LibraryItemsOutput{Items: items}, nil
	})

	addTool(server, logger, &mcp.Tool{
		Name:        "get_library_item",
		Description: "Get one workout library item from /exerciselibrary/v2/libraries/{libraryId}/items by itemId. Requires libraryId and itemId",
	}, func(ctx context.Context, req *mcp.CallToolRequest, input LibraryItemIDInput) (
		*mcp.CallToolResult, *LibraryItemOutput, error,
	) {
		item, err := client.Library.GetLibraryItem(ctx, input.LibraryID, input.ItemID)
		if err != nil {
			return nil, nil, err
		}
		return nil, &LibraryItemOutput{Item: item}, nil
	})
}

func registerPlanTools(server *mcp.Server, client *api.Client, logger *slog.Logger) {
	addTool(server, logger, &mcp.Tool{
		Name:        "get_training_plans",
		Description: "Get the training plans the user bought, was shared or wrote, from /plans/v1/plans: title, author, weeks, workout count and description. Training plans are separate from workout libraries and the ATP",
	}, func(ctx context.Context, req *mcp.CallToolRequest, input struct{}) (
		*mcp.CallToolResult, *TrainingPlansOutput, error,
	) {
		plans, err := client.Plans.List(ctx)
		if err != nil {
			return nil, nil, err
		}
		return nil, &TrainingPlansOutput{Plans: plans}, nil
	})

	addTool(server, logger, &mcp.Tool{
		Name:        "get_training_plan",
		Description: "Get one training plan from /plans/v1/plans/{planId}, with its training duration (hours) and distance (meters) per week, planned time per sport and the user's applications of it. Requires planId from get_training_plans",
	}, func(ctx context.Context, req *mcp.CallToolRequest, input PlanIDInput) (
		*mcp.CallToolResult, *TrainingPlanOutput, error,
	) {
		plan, err := client.Plans.Get(ctx, input.PlanID)
		if err != nil {
			return nil, nil, err
		}
		return nil, &TrainingPlanOutput{Plan: plan}, nil
	})
}

type GroupsOutput struct {
	Groups []api.AthleteGroup `json:"groups"`
}

type GroupIDInput struct {
	GroupID int `json:"groupId"`
}

func registerGroupsTools(server *mcp.Server, client *api.Client, logger *slog.Logger) {
	addTool(server, logger, &mcp.Tool{
		Name:        "get_groups",
		Description: "List the coach's athlete groups (TrainingPeaks tags) from /coaches/v2/coaches/{coachId}/tags. Coach accounts only; takes no athleteId. Returns each group's id, name, athleteCount and isDefault.",
	}, func(ctx context.Context, req *mcp.CallToolRequest, input struct{}) (
		*mcp.CallToolResult, *GroupsOutput, error,
	) {
		groups, err := client.Groups.ListGroups(ctx)
		if err != nil {
			return nil, nil, err
		}
		return nil, &GroupsOutput{Groups: groups}, nil
	})

	addTool(server, logger, &mcp.Tool{
		Name:        "get_group_athletes",
		Description: "List the athletes in one athlete group, with names resolved from the coach's roster. Requires groupId (from get_groups). Coach accounts only.",
	}, func(ctx context.Context, req *mcp.CallToolRequest, input GroupIDInput) (
		*mcp.CallToolResult, *api.GroupMembers, error,
	) {
		members, err := client.Groups.GetGroupMembers(ctx, input.GroupID)
		return nil, members, err
	})
}
