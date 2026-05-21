package mcp

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/robinvdvleuten/trainingpeaks-mcp/api"
)

// registerTools registers all MCP tools with the server.
// Each tool maps 1:1 to an API service method.
func registerTools(server *mcp.Server, client *api.Client) {
	// User tools (no athleteId required)
	registerUserTools(server, client)

	// Calendar tools (mixed - some require athleteId, some don't)
	registerCalendarTools(server, client)

	// Workout tools (require athleteId)
	registerWorkoutTools(server, client)

	// Performance tools (require athleteId)
	registerPerformanceTools(server, client)

	// Peaks tools (require athleteId)
	registerPeaksTools(server, client)

	// Equipment tools (require athleteId)
	registerEquipmentTools(server, client)

	// Events tools (require athleteId)
	registerEventsTools(server, client)

	// Settings tools (require athleteId)
	registerSettingsTools(server, client)
}

// =============================================================================
// Output Wrappers (MCP requires object type outputs for slices)
// =============================================================================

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

// =============================================================================
// User Tools (no athleteId required)
// =============================================================================

func registerUserTools(server *mcp.Server, client *api.Client) {
	// get_user - Get the current user profile
	mcp.AddTool(server, &mcp.Tool{
		Name:        "get_user",
		Description: "Get the current user profile including athlete ID",
	}, func(ctx context.Context, req *mcp.CallToolRequest, input struct{}) (
		*mcp.CallToolResult, *api.User, error,
	) {
		user, err := client.User.Get(ctx)
		return nil, user, err
	})
}

// =============================================================================
// Calendar Tools
// =============================================================================

type GetAvailabilityInput struct {
	AthleteID int    `json:"athleteId"`
	StartDate string `json:"startDate"`
	EndDate   string `json:"endDate"`
}

type GetCalendarNotesInput struct {
	AthleteID int    `json:"athleteId"`
	StartDate string `json:"startDate"`
	EndDate   string `json:"endDate"`
}

func registerCalendarTools(server *mcp.Server, client *api.Client) {
	// get_workout_types - Get master list of workout types (no athleteId)
	mcp.AddTool(server, &mcp.Tool{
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

	// get_availability - Get availability periods
	mcp.AddTool(server, &mcp.Tool{
		Name:        "get_availability",
		Description: "Get athlete availability periods for a date range. Requires athleteId, startDate (YYYY-MM-DD), endDate (YYYY-MM-DD)",
	}, func(ctx context.Context, req *mcp.CallToolRequest, input GetAvailabilityInput) (
		*mcp.CallToolResult, *AvailabilityOutput, error,
	) {
		availability, err := client.Calendar.GetAvailability(ctx, input.AthleteID, input.StartDate, input.EndDate)
		if err != nil {
			return nil, nil, err
		}
		return nil, &AvailabilityOutput{Availability: availability}, nil
	})

	// get_calendar_notes - Get calendar notes
	mcp.AddTool(server, &mcp.Tool{
		Name:        "get_calendar_notes",
		Description: "Get calendar notes and announcements for a date range. Requires athleteId, startDate (YYYY-MM-DD), endDate (YYYY-MM-DD)",
	}, func(ctx context.Context, req *mcp.CallToolRequest, input GetCalendarNotesInput) (
		*mcp.CallToolResult, *CalendarNotesOutput, error,
	) {
		notes, err := client.Calendar.GetNotes(ctx, input.AthleteID, input.StartDate, input.EndDate)
		if err != nil {
			return nil, nil, err
		}
		return nil, &CalendarNotesOutput{Notes: notes}, nil
	})
}

// =============================================================================
// Workout Tools
// =============================================================================

type GetWorkoutsInput struct {
	AthleteID      int    `json:"athleteId"`
	StartDate      string `json:"startDate"`
	EndDate        string `json:"endDate"`
	IncludeDeleted bool   `json:"includeDeleted,omitempty"`
}

type GetWorkoutInput struct {
	AthleteID int `json:"athleteId"`
	WorkoutID int `json:"workoutId"`
}

type GetWorkoutDetailsInput struct {
	AthleteID int `json:"athleteId"`
	WorkoutID int `json:"workoutId"`
}

type GetWorkoutDetailDataInput struct {
	AthleteID int `json:"athleteId"`
	WorkoutID int `json:"workoutId"`
}

func registerWorkoutTools(server *mcp.Server, client *api.Client) {
	// get_workouts - List workouts in date range
	mcp.AddTool(server, &mcp.Tool{
		Name:        "get_workouts",
		Description: "Get a list of workouts within a date range. Requires athleteId, startDate (YYYY-MM-DD), endDate (YYYY-MM-DD). Optional: includeDeleted",
	}, func(ctx context.Context, req *mcp.CallToolRequest, input GetWorkoutsInput) (
		*mcp.CallToolResult, *WorkoutsOutput, error,
	) {
		opts := &api.ListWorkoutsOptions{IncludeDeleted: input.IncludeDeleted}
		workouts, err := client.Workouts.List(ctx, input.AthleteID, input.StartDate, input.EndDate, opts)
		if err != nil {
			return nil, nil, err
		}
		return nil, &WorkoutsOutput{Workouts: workouts}, nil
	})

	// get_workout - Get a single workout summary
	mcp.AddTool(server, &mcp.Tool{
		Name:        "get_workout",
		Description: "Get a single workout summary by ID. Requires athleteId and workoutId",
	}, func(ctx context.Context, req *mcp.CallToolRequest, input GetWorkoutInput) (
		*mcp.CallToolResult, *api.WorkoutSummary, error,
	) {
		workout, err := client.Workouts.Get(ctx, input.AthleteID, input.WorkoutID)
		return nil, workout, err
	})

	// get_workout_details - Get detailed workout information
	mcp.AddTool(server, &mcp.Tool{
		Name:        "get_workout_details",
		Description: "Get workout details from /fitness/v6/athletes/{athleteId}/workouts/{workoutId}/details. Requires athleteId and workoutId",
	}, func(ctx context.Context, req *mcp.CallToolRequest, input GetWorkoutDetailsInput) (
		*mcp.CallToolResult, *api.WorkoutDetails, error,
	) {
		details, err := client.Workouts.GetDetails(ctx, input.AthleteID, input.WorkoutID)
		return nil, details, err
	})

	// get_workout_detail_data - Get detailed workout data
	mcp.AddTool(server, &mcp.Tool{
		Name:        "get_workout_detail_data",
		Description: "Get workout detail data from /fitness/v6/athletes/{athleteId}/workouts/{workoutId}/detaildata. Requires athleteId and workoutId",
	}, func(ctx context.Context, req *mcp.CallToolRequest, input GetWorkoutDetailDataInput) (
		*mcp.CallToolResult, *api.WorkoutDetailData, error,
	) {
		detailData, err := client.Workouts.GetDetailData(ctx, input.AthleteID, input.WorkoutID)
		return nil, detailData, err
	})
}

// =============================================================================
// Performance Tools
// =============================================================================

type GetPerformanceDataInput struct {
	AthleteID int    `json:"athleteId"`
	StartDate string `json:"startDate"`
	EndDate   string `json:"endDate"`
}

func registerPerformanceTools(server *mcp.Server, client *api.Client) {
	// get_performance_data - Get CTL/ATL/TSB metrics
	mcp.AddTool(server, &mcp.Tool{
		Name:        "get_performance_data",
		Description: "Get fitness metrics (CTL, ATL, TSB) for a date range. Requires athleteId, startDate (YYYY-MM-DD), endDate (YYYY-MM-DD)",
	}, func(ctx context.Context, req *mcp.CallToolRequest, input GetPerformanceDataInput) (
		*mcp.CallToolResult, *api.PerformanceDataResponse, error,
	) {
		metrics, err := client.Performance.GetData(ctx, input.AthleteID, input.StartDate, input.EndDate)
		return nil, metrics, err
	})
}

// =============================================================================
// Peaks Tools
// =============================================================================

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

type GetPersonalRecordWorkoutInput struct {
	AthleteID int `json:"athleteId"`
	WorkoutID int `json:"workoutId"`
}

func registerPeaksTools(server *mcp.Server, client *api.Client) {
	// get_peaks - Get peaks for a sport and type
	mcp.AddTool(server, &mcp.Tool{
		Name:        "get_peaks",
		Description: "Get peaks/personal records for a specific sport and type. Requires athleteId, sport (Bike/Run), type (e.g. power5min, speed5K). Optional: startDate, endDate, limit",
	}, func(ctx context.Context, req *mcp.CallToolRequest, input GetPeaksInput) (
		*mcp.CallToolResult, *api.PeaksResponse, error,
	) {
		opts := &api.ListPeaksOptions{
			StartDate: input.StartDate,
			EndDate:   input.EndDate,
			Limit:     input.Limit,
		}
		peaks, err := client.Peaks.Get(ctx, input.AthleteID, api.PeakSport(input.Sport), api.PeakType(input.Type), opts)
		return nil, peaks, err
	})

	// get_all_peaks - Get all peaks for a sport
	mcp.AddTool(server, &mcp.Tool{
		Name:        "get_all_peaks",
		Description: "Get all peaks/personal records for a sport. Requires athleteId, sport (Bike/Run). Optional: startDate, endDate, limit",
	}, func(ctx context.Context, req *mcp.CallToolRequest, input GetAllPeaksInput) (
		*mcp.CallToolResult, *api.PeaksResponse, error,
	) {
		opts := &api.ListPeaksOptions{
			StartDate: input.StartDate,
			EndDate:   input.EndDate,
			Limit:     input.Limit,
		}
		peaks, err := client.Peaks.GetAll(ctx, input.AthleteID, api.PeakSport(input.Sport), opts)
		return nil, peaks, err
	})

	// get_personalrecord_workout - Get personal records from a workout
	mcp.AddTool(server, &mcp.Tool{
		Name:        "get_personalrecord_workout",
		Description: "Get personal records for a workout from /personalrecord/v2/athletes/{athleteId}/workouts/{workoutId}. Requires athleteId and workoutId",
	}, func(ctx context.Context, req *mcp.CallToolRequest, input GetPersonalRecordWorkoutInput) (
		*mcp.CallToolResult, *api.PersonalRecordWorkout, error,
	) {
		records, err := client.Peaks.GetPersonalRecordWorkout(ctx, input.AthleteID, input.WorkoutID)
		return nil, records, err
	})
}

// =============================================================================
// Equipment Tools
// =============================================================================

type GetEquipmentInput struct {
	AthleteID int `json:"athleteId"`
}

func registerEquipmentTools(server *mcp.Server, client *api.Client) {
	// get_equipment - Get all equipment
	mcp.AddTool(server, &mcp.Tool{
		Name:        "get_equipment",
		Description: "Get all equipment (shoes, bikes, etc.) with distance tracking. Requires athleteId",
	}, func(ctx context.Context, req *mcp.CallToolRequest, input GetEquipmentInput) (
		*mcp.CallToolResult, *EquipmentOutput, error,
	) {
		equipment, err := client.Equipment.List(ctx, input.AthleteID)
		if err != nil {
			return nil, nil, err
		}
		return nil, &EquipmentOutput{Equipment: equipment}, nil
	})
}

// =============================================================================
// Events Tools
// =============================================================================

type GetEventsInput struct {
	AthleteID int    `json:"athleteId"`
	StartDate string `json:"startDate"`
	EndDate   string `json:"endDate"`
}

func registerEventsTools(server *mcp.Server, client *api.Client) {
	// get_events - Get races and events
	mcp.AddTool(server, &mcp.Tool{
		Name:        "get_events",
		Description: "Get races and events for a date range. Requires athleteId, startDate (YYYY-MM-DD), endDate (YYYY-MM-DD)",
	}, func(ctx context.Context, req *mcp.CallToolRequest, input GetEventsInput) (
		*mcp.CallToolResult, *EventsOutput, error,
	) {
		events, err := client.Events.List(ctx, input.AthleteID, input.StartDate, input.EndDate)
		if err != nil {
			return nil, nil, err
		}
		return nil, &EventsOutput{Events: events}, nil
	})
}

// =============================================================================
// Settings Tools
// =============================================================================

type GetSettingsInput struct {
	AthleteID int `json:"athleteId"`
}

func registerSettingsTools(server *mcp.Server, client *api.Client) {
	// get_settings - Get athlete settings
	mcp.AddTool(server, &mcp.Tool{
		Name:        "get_settings",
		Description: "Get athlete settings including profile info and training zones. Requires athleteId",
	}, func(ctx context.Context, req *mcp.CallToolRequest, input GetSettingsInput) (
		*mcp.CallToolResult, *api.AthleteSettings, error,
	) {
		settings, err := client.Settings.Get(ctx, input.AthleteID)
		return nil, settings, err
	})
}
