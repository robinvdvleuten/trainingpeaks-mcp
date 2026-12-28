package mcp

import (
	"context"
	"log/slog"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/robinvdvleuten/trainingpeaks-mcp/api"
)

type registrar struct {
	server *mcp.Server
	client *api.Client
	logger *slog.Logger
}

// registerTools registers all MCP tools. Each maps 1:1 to an API service
// method, except composed tools such as get_weekly_summary. Tools that change
// TrainingPeaks data are left out entirely when readOnly is set.
func registerTools(server *mcp.Server, client *api.Client, logger *slog.Logger, readOnly bool) {
	r := &registrar{server: server, client: client, logger: logger}
	r.registerUserTools()
	r.registerCalendarTools()
	r.registerWorkoutTools()
	r.registerStrengthTools()
	r.registerPerformanceTools()
	r.registerMetricsTools()
	r.registerPeaksTools()
	r.registerEquipmentTools()
	r.registerEventsTools()
	r.registerSettingsTools()
	r.registerZoneMethodsTool()
	r.registerLibraryTools()
	r.registerPlanTools()
	r.registerGroupsTools()
	if !readOnly {
		r.registerWriteTools()
	}
}

// addTool registers a read-only tool, logging each call.
func addTool[In, Out any](r *registrar, name, description string, handler func(context.Context, In) (Out, error)) {
	destructive, openWorld := false, true
	registerTool(r, &mcp.Tool{
		Name:        name,
		Description: description,
		Annotations: &mcp.ToolAnnotations{
			ReadOnlyHint:    true,
			DestructiveHint: &destructive,
			OpenWorldHint:   &openWorld,
		},
	}, handler)
}

// addWriteTool registers a tool that changes TrainingPeaks data. destructive
// marks tools that overwrite or remove data; idempotent marks tools whose
// repeated calls have no further effect (creates and comments are not).
func addWriteTool[In, Out any](r *registrar, name, description string, destructive, idempotent bool, handler func(context.Context, In) (Out, error)) {
	openWorld := true
	registerTool(r, &mcp.Tool{
		Name:        name,
		Description: description,
		Annotations: &mcp.ToolAnnotations{
			DestructiveHint: &destructive,
			IdempotentHint:  idempotent,
			OpenWorldHint:   &openWorld,
		},
	}, handler)
}

func registerTool[In, Out any](r *registrar, tool *mcp.Tool, handler func(context.Context, In) (Out, error)) {
	wrapped := func(ctx context.Context, _ *mcp.CallToolRequest, input In) (*mcp.CallToolResult, Out, error) {
		start := time.Now()
		r.logger.InfoContext(ctx, "tool call started", "tool", tool.Name)

		output, err := handler(ctx, input)
		if err != nil {
			r.logger.ErrorContext(ctx, "tool call failed", "tool", tool.Name, "duration", time.Since(start), "error", err)
			return nil, output, err
		}

		r.logger.InfoContext(ctx, "tool call completed", "tool", tool.Name, "duration", time.Since(start))
		return nil, output, nil
	}
	tool.OutputSchema = sanitizedSchemaFor[Out]()
	mcp.AddTool(r.server, tool, wrapped)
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

func (r *registrar) registerUserTools() {
	addTool(r, "get_profile",
		"Get the signed-in user's profile, including the athleteId most other tools require. athletes lists every athlete the user can see: their own for an athlete account, the roster for a coach, whose athleteIds the other tools accept",
		func(ctx context.Context, _ struct{}) (*api.User, error) {
			return r.client.User.Get(ctx)
		})
}

func (r *registrar) registerCalendarTools() {
	addTool(r, "get_workout_types",
		"Get the master list of workout types and subtypes",
		func(ctx context.Context, _ struct{}) (*WorkoutTypesOutput, error) {
			types, err := r.client.Calendar.GetWorkoutTypes(ctx)
			if err != nil {
				return nil, err
			}
			return &WorkoutTypesOutput{WorkoutTypes: types}, nil
		})

	addTool(r, "get_availability",
		"Get athlete availability periods for a date range. Requires athleteId, startDate (YYYY-MM-DD), endDate (YYYY-MM-DD)",
		func(ctx context.Context, in DateRangeInput) (*AvailabilityOutput, error) {
			availability, err := r.client.Calendar.GetAvailability(ctx, in.AthleteID, in.StartDate, in.EndDate)
			if err != nil {
				return nil, err
			}
			return &AvailabilityOutput{Availability: availability}, nil
		})

	addTool(r, "get_calendar_notes",
		"Get calendar notes and announcements for a date range. Requires athleteId, startDate (YYYY-MM-DD), endDate (YYYY-MM-DD)",
		func(ctx context.Context, in DateRangeInput) (*CalendarNotesOutput, error) {
			notes, err := r.client.Calendar.GetNotes(ctx, in.AthleteID, in.StartDate, in.EndDate)
			if err != nil {
				return nil, err
			}
			return &CalendarNotesOutput{Notes: notes}, nil
		})

	addTool(r, "get_atp",
		"Get Annual Training Plan data from /fitness/v1/athletes/{athleteId}/atp/{startDate}/{endDate}. Requires athleteId, startDate (YYYY-MM-DD), endDate (YYYY-MM-DD)",
		func(ctx context.Context, in DateRangeInput) (*ATPOutput, error) {
			atp, err := r.client.Calendar.GetATP(ctx, in.AthleteID, in.StartDate, in.EndDate)
			if err != nil {
				return nil, err
			}
			return &ATPOutput{ATP: atp}, nil
		})

	addTool(r, "get_calendar_note",
		"Get a calendar note from /fitness/v1/athletes/{athleteId}/calendarNote/{noteId}. Requires athleteId and noteId",
		func(ctx context.Context, in NoteIDInput) (*api.CalendarNote, error) {
			return r.client.Calendar.GetNote(ctx, in.AthleteID, in.NoteID)
		})

	addTool(r, "get_calendar_note_comments",
		"Get calendar note comments from /fitness/v1/athletes/{athleteId}/calendarNote/{noteId}/comments. Requires athleteId and noteId",
		func(ctx context.Context, in NoteIDInput) (*CalendarNoteCommentsOutput, error) {
			comments, err := r.client.Calendar.GetNoteComments(ctx, in.AthleteID, in.NoteID)
			if err != nil {
				return nil, err
			}
			return &CalendarNoteCommentsOutput{Comments: comments}, nil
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

func (r *registrar) registerWorkoutTools() {
	addTool(r, "get_workouts",
		"Get workouts within a date range, including planned targets and normalized interval structure when TrainingPeaks returns them. Structured strength workouts (TrainingPeaks Strength feature) are not included here; use get_strength_workouts for those. Requires athleteId (>0), startDate (YYYY-MM-DD), endDate (YYYY-MM-DD). Call get_profile first for athleteId; do not guess or use 0",
		func(ctx context.Context, in DateRangeInput) (*WorkoutsOutput, error) {
			workouts, err := r.client.Workouts.List(ctx, in.AthleteID, in.StartDate, in.EndDate)
			if err != nil {
				return nil, err
			}
			return &WorkoutsOutput{Workouts: workouts}, nil
		})

	addTool(r, "get_workout",
		"Get a single workout by ID, including completed summary fields, planned targets, normalized interval structure, and raw structure when available. Requires athleteId and workoutId",
		func(ctx context.Context, in WorkoutIDInput) (*api.WorkoutSummary, error) {
			return r.client.Workouts.Get(ctx, in.AthleteID, in.WorkoutID)
		})

	addTool(r, "get_workout_comments",
		"Get the comment thread on a workout (athlete and coach comments with commenter name and dateCreated). Requires athleteId and workoutId. For the private note use get_workout_private_note",
		func(ctx context.Context, in WorkoutIDInput) (*WorkoutCommentsOutput, error) {
			// TrainingPeaks has no GET endpoint for comments (v2 .../comments only
			// accepts POST); the thread comes embedded in the workout itself.
			workout, err := r.client.Workouts.Get(ctx, in.AthleteID, in.WorkoutID)
			if err != nil {
				return nil, err
			}
			comments := workout.WorkoutComments
			if comments == nil {
				comments = []map[string]any{}
			}
			return &WorkoutCommentsOutput{Comments: comments}, nil
		})

	addTool(r, "get_workout_details",
		"Get workout details from /fitness/v6/athletes/{athleteId}/workouts/{workoutId}/details. Requires athleteId and workoutId",
		func(ctx context.Context, in WorkoutIDInput) (*api.WorkoutDetails, error) {
			return r.client.Workouts.GetDetails(ctx, in.AthleteID, in.WorkoutID)
		})

	addTool(r, "get_workout_detail_data",
		"Get workout detail data from /fitness/v6/athletes/{athleteId}/workouts/{workoutId}/detaildata: totalStats, per-lap lapsStats, mean-max peak curves (peakPowers/peakHeartRates/peakSpeeds/peakCadences/peakSpeedsByDistance), GPS boundingBox, and the time-series channel set. Requires athleteId and workoutId. Optional includeSamples (boolean) also returns the raw time-series samples (can be large; omitted by default).",
		func(ctx context.Context, in WorkoutDetailDataInput) (*api.WorkoutDetailData, error) {
			return r.client.Workouts.GetDetailData(ctx, in.AthleteID, in.WorkoutID, in.IncludeSamples)
		})

	addTool(r, "get_workout_analysis",
		"Get workout analysis including totals, data channels, zones, lapData, and lapColumns. Requires athleteId and workoutId. Optional includeTimeSeries (boolean) returns raw time-series points; optional timeSeriesFields limits them to specific fields such as [\"Power\", \"HeartRate\"].",
		func(ctx context.Context, in WorkoutAnalysisInput) (*api.WorkoutAnalysis, error) {
			return r.client.Analysis.GetWorkoutAnalysis(ctx, in.AthleteID, in.WorkoutID, in.IncludeTimeSeries, in.TimeSeriesFields)
		})

	addTool(r, "get_workout_private_note",
		"Get private workout note from /fitness/v6/workouts/{workoutId}/privateWorkoutNote. Without data in the result, the workout has no private note. Requires workoutId",
		func(ctx context.Context, in WorkoutIDOnlyInput) (*RawObjectOutput, error) {
			note, err := r.client.Workouts.GetPrivateWorkoutNote(ctx, in.WorkoutID)
			if err != nil {
				return nil, err
			}
			return &RawObjectOutput{Data: note}, nil
		})
}

type StrengthLibraryItemsOutput struct {
	Items []api.StrengthLibraryItem `json:"items"`
}

type StrengthWorkoutsOutput struct {
	Workouts []api.StrengthWorkoutSummary `json:"workouts"`
}

func (r *registrar) registerStrengthTools() {
	addTool(r, "get_strength_workouts",
		"Get structured strength workouts (TrainingPeaks Strength feature) within a date range, including compliance, per-exercise sequence summaries, RPE, and feel. These workouts are not returned by get_workouts. The strength calendar is keyed by the athlete's own ID, so athleteId doubles as the calendar ID. Requires athleteId (>0), startDate (YYYY-MM-DD), endDate (YYYY-MM-DD). Call get_profile first for athleteId; do not guess or use 0",
		func(ctx context.Context, in DateRangeInput) (*StrengthWorkoutsOutput, error) {
			workouts, err := r.client.Strength.List(ctx, in.AthleteID, in.StartDate, in.EndDate)
			if err != nil {
				return nil, err
			}
			return &StrengthWorkoutsOutput{Workouts: workouts}, nil
		})

	addTool(r, "get_strength_workout",
		"Get a single structured strength workout with its full structure: blocks, exercise prescriptions, and sets with prescribed and executed values (reps, weight, etc.). Requires workoutId, the numeric id from get_strength_workouts results",
		func(ctx context.Context, in WorkoutIDOnlyInput) (*api.StrengthWorkoutDetail, error) {
			return r.client.Strength.Get(ctx, in.WorkoutID)
		})

	addTool(r, "get_strength_workout_summary",
		"Get a strength workout's completion summary: completed vs total blocks, prescriptions and sets, compliance, per-exercise sequence summary, RPE and feel. Lighter than get_strength_workout. Requires workoutId, the numeric id from get_strength_workouts results",
		func(ctx context.Context, in WorkoutIDOnlyInput) (*api.StrengthWorkoutSummary, error) {
			return r.client.Strength.GetSummary(ctx, in.WorkoutID)
		})

	addTool(r, "get_strength_library_items",
		"List the strength workout templates in a workout library, each with its id, title and full structure (blocks, exercises, sets, coach notes). Libraries without strength templates return an empty list. Requires libraryId (from get_libraries). Use an item's id with schedule_strength_library_item",
		func(ctx context.Context, in LibraryIDInput) (*StrengthLibraryItemsOutput, error) {
			items, err := r.client.Strength.ListLibraryItems(ctx, in.LibraryID)
			if err != nil {
				return nil, err
			}
			if items == nil {
				items = []api.StrengthLibraryItem{}
			}
			return &StrengthLibraryItemsOutput{Items: items}, nil
		})

	addTool(r, "search_strength_exercises",
		"Search the strength exercise library of the TrainingPeaks workout builder: TrainingPeaks' exercises plus any the user created. Provide query (case-insensitive; matches title, alternate titles and muscle groups) and/or muscleGroup (matches a primary or secondary muscle group, e.g. Quads, Hamstrings, Abs). Optional limit (1-100, default 20). Returns each exercise's exerciseId, title, alternate titles, primary and secondary muscle groups, whether it is Garmin-supported and whether the user can edit it (their own exercise).",
		func(ctx context.Context, in SearchExercisesInput) (*ExercisesOutput, error) {
			library, err := r.client.Strength.ListExercises(ctx)
			if err != nil {
				return nil, err
			}
			exercises, err := searchExercises(library, in.Query, in.MuscleGroup, in.Limit)
			if err != nil {
				return nil, err
			}
			return &ExercisesOutput{Exercises: exercises, Count: len(exercises)}, nil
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

func (r *registrar) registerPerformanceTools() {
	addTool(r, "get_performance_data",
		"Get TrainingPeaks performance data for a date range, including CTL, ATL, TSB, TSS, and IF when TrainingPeaks returns them. Requires athleteId, startDate (YYYY-MM-DD), endDate (YYYY-MM-DD). Optional atlConstant (default 7), ctlConstant (default 42)",
		func(ctx context.Context, in PerformanceDataInput) (*api.PerformanceDataResponse, error) {
			return r.client.Performance.GetData(ctx, in.AthleteID, in.StartDate, in.EndDate, &api.PerformanceDataOptions{
				ATLConstant: in.ATLConstant,
				CTLConstant: in.CTLConstant,
			})
		})

	addTool(r, "get_weekly_summary",
		"Get a combined Monday-Sunday weekly summary with workouts, actual and planned TSS and duration totals (each summed only from workouts that report that value; planned values never stand in for missing actual ones), and end-of-week CTL/ATL/TSB. Requires athleteId. Optional weekOf (YYYY-MM-DD, defaults to today).",
		func(ctx context.Context, in WeeklySummaryInput) (*WeeklySummaryOutput, error) {
			return weeklySummary(ctx, r.client, in, time.Now)
		})
}

func (r *registrar) registerMetricsTools() {
	addTool(r, "get_metrics",
		"Get health metrics from /metrics/v3/athletes/{athleteId}/consolidatedtimedmetrics/{startDate}/{endDate}. Requires athleteId, startDate (YYYY-MM-DD), endDate (YYYY-MM-DD)",
		func(ctx context.Context, in DateRangeInput) (*ConsolidatedTimedMetricsOutput, error) {
			metrics, err := r.client.Metrics.GetConsolidatedTimedMetrics(ctx, in.AthleteID, in.StartDate, in.EndDate)
			if err != nil {
				return nil, err
			}
			return &ConsolidatedTimedMetricsOutput{Metrics: metrics}, nil
		})

	addTool(r, "get_nutrition",
		"Get nutrition data from /fitness/v1/athletes/{athleteId}/nutrition/{startDate}/{endDate}. Requires athleteId, startDate (YYYY-MM-DD), endDate (YYYY-MM-DD)",
		func(ctx context.Context, in DateRangeInput) (*NutritionOutput, error) {
			nutrition, err := r.client.Metrics.GetNutrition(ctx, in.AthleteID, in.StartDate, in.EndDate)
			if err != nil {
				return nil, err
			}
			return &NutritionOutput{Nutrition: nutrition}, nil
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

func (r *registrar) registerPeaksTools() {
	addTool(r, "get_peaks",
		"Get peaks/personal records for a specific sport and type from /personalrecord/v2/athletes/{athleteId}/{sport}. Requires athleteId, sport (Bike/Run), type (prType, e.g. power5min, speed5K). Optional: startDate, endDate (default ~10 years), limit",
		func(ctx context.Context, in GetPeaksInput) (*PeaksOutput, error) {
			peaks, err := r.client.Peaks.Get(ctx, in.AthleteID, in.Sport, in.Type, &api.ListPeaksOptions{
				StartDate: in.StartDate,
				EndDate:   in.EndDate,
				Limit:     in.Limit,
			})
			if err != nil {
				return nil, err
			}
			return &PeaksOutput{Peaks: peaks}, nil
		})

	addTool(r, "get_all_peaks",
		"Get all peaks/personal records for a sport by querying every PR type. Requires athleteId, sport (Bike/Run). Optional: startDate, endDate, limit (keeps the first records of each PR type in TrainingPeaks' order, where rank 0 is the best; use 1 when only the best matters). Each record is tagged with its prType.",
		func(ctx context.Context, in GetAllPeaksInput) (*PeaksOutput, error) {
			peaks, err := r.client.Peaks.GetAll(ctx, in.AthleteID, in.Sport, &api.ListPeaksOptions{
				StartDate: in.StartDate,
				EndDate:   in.EndDate,
				Limit:     in.Limit,
			})
			if err != nil {
				return nil, err
			}
			return &PeaksOutput{Peaks: peaks}, nil
		})

	addTool(r, "get_workout_personal_records",
		"Get personal records for a workout from /personalrecord/v2/athletes/{athleteId}/workouts/{workoutId}. Requires athleteId and workoutId",
		func(ctx context.Context, in WorkoutIDInput) (*api.PersonalRecordWorkout, error) {
			return r.client.Peaks.GetPersonalRecordWorkout(ctx, in.AthleteID, in.WorkoutID)
		})
}

func (r *registrar) registerEquipmentTools() {
	addTool(r, "get_equipment",
		"Get all equipment (shoes, bikes, etc.) with distance tracking. Requires athleteId",
		func(ctx context.Context, in AthleteIDInput) (*EquipmentOutput, error) {
			equipment, err := r.client.Equipment.List(ctx, in.AthleteID)
			if err != nil {
				return nil, err
			}
			return &EquipmentOutput{Equipment: equipment}, nil
		})
}

func (r *registrar) registerEventsTools() {
	addTool(r, "get_events",
		"Get races and events for a date range. Requires athleteId, startDate (YYYY-MM-DD), endDate (YYYY-MM-DD)",
		func(ctx context.Context, in DateRangeInput) (*EventsOutput, error) {
			events, err := r.client.Events.List(ctx, in.AthleteID, in.StartDate, in.EndDate)
			if err != nil {
				return nil, err
			}
			return &EventsOutput{Events: events}, nil
		})

	addTool(r, "get_focus_event",
		"Get focus event from /fitness/v6/athletes/{athleteId}/events/focusevent. Requires athleteId",
		func(ctx context.Context, in AthleteIDInput) (*api.RaceEvent, error) {
			return r.client.Events.GetFocusEvent(ctx, in.AthleteID)
		})

	addTool(r, "get_next_planned_event",
		"Get next planned event from /fitness/v6/athletes/{athleteId}/events/nextplannedevent. Requires athleteId",
		func(ctx context.Context, in AthleteIDInput) (*api.RaceEvent, error) {
			return r.client.Events.GetNextPlannedEvent(ctx, in.AthleteID)
		})
}

func (r *registrar) registerSettingsTools() {
	addTool(r, "get_settings",
		"Get athlete settings including profile info and training zones. Requires athleteId",
		func(ctx context.Context, in AthleteIDInput) (*api.AthleteSettings, error) {
			return r.client.Settings.Get(ctx, in.AthleteID)
		})

	addTool(r, "get_pool_length_settings",
		"Get pool length settings from /fitness/v1/athletes/{athleteId}/poollengthsettings. Requires athleteId",
		func(ctx context.Context, in AthleteIDInput) (*RawObjectOutput, error) {
			settings, err := r.client.Settings.GetPoolLengthSettings(ctx, in.AthleteID)
			if err != nil {
				return nil, err
			}
			return &RawObjectOutput{Data: settings}, nil
		})
}

func (r *registrar) registerLibraryTools() {
	addTool(r, "get_libraries",
		"Get workout libraries from /exerciselibrary/v2/libraries",
		func(ctx context.Context, _ struct{}) (*LibrariesOutput, error) {
			libraries, err := r.client.Library.GetLibraries(ctx)
			if err != nil {
				return nil, err
			}
			return &LibrariesOutput{Libraries: libraries}, nil
		})

	addTool(r, "get_library_items",
		"Get workout library items from /exerciselibrary/v2/libraries/{libraryId}/items. Requires libraryId",
		func(ctx context.Context, in LibraryIDInput) (*LibraryItemsOutput, error) {
			items, err := r.client.Library.GetLibraryItems(ctx, in.LibraryID)
			if err != nil {
				return nil, err
			}
			return &LibraryItemsOutput{Items: items}, nil
		})

	addTool(r, "get_library_item",
		"Get one workout library item from /exerciselibrary/v2/libraries/{libraryId}/items by itemId. Requires libraryId and itemId",
		func(ctx context.Context, in LibraryItemIDInput) (*LibraryItemOutput, error) {
			item, err := r.client.Library.GetLibraryItem(ctx, in.LibraryID, in.ItemID)
			if err != nil {
				return nil, err
			}
			return &LibraryItemOutput{Item: item}, nil
		})
}

func (r *registrar) registerPlanTools() {
	addTool(r, "get_training_plans",
		"Get the training plans the user bought, was shared or wrote, from /plans/v1/plans: title, author, weeks, workout count and description. Training plans are separate from workout libraries and the ATP",
		func(ctx context.Context, _ struct{}) (*TrainingPlansOutput, error) {
			plans, err := r.client.Plans.List(ctx)
			if err != nil {
				return nil, err
			}
			return &TrainingPlansOutput{Plans: plans}, nil
		})

	addTool(r, "get_training_plan",
		"Get one training plan from /plans/v1/plans/{planId}, with its training duration (hours) and distance (meters) per week, planned time per sport and the user's applications of it. Requires planId from get_training_plans",
		func(ctx context.Context, in PlanIDInput) (*TrainingPlanOutput, error) {
			plan, err := r.client.Plans.Get(ctx, in.PlanID)
			if err != nil {
				return nil, err
			}
			return &TrainingPlanOutput{Plan: plan}, nil
		})
}

type GroupsOutput struct {
	Groups []api.AthleteGroup `json:"groups"`
}

type GroupIDInput struct {
	GroupID int `json:"groupId"`
}

func (r *registrar) registerGroupsTools() {
	addTool(r, "get_groups",
		"List the coach's athlete groups (TrainingPeaks tags) from /coaches/v2/coaches/{coachId}/tags. Coach accounts only; takes no athleteId. Returns each group's id, name, athleteCount and isDefault.",
		func(ctx context.Context, _ struct{}) (*GroupsOutput, error) {
			groups, err := r.client.Groups.ListGroups(ctx)
			if err != nil {
				return nil, err
			}
			return &GroupsOutput{Groups: groups}, nil
		})

	addTool(r, "get_group_athletes",
		"List the athletes in one athlete group, with names resolved from the coach's roster. Requires groupId (from get_groups). Coach accounts only.",
		func(ctx context.Context, in GroupIDInput) (*api.GroupMembers, error) {
			return r.client.Groups.GetGroupMembers(ctx, in.GroupID)
		})
}
