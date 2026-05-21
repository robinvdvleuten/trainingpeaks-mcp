package mcp

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/robinvdvleuten/trainingpeaks-mcp/api"
)

// registerTools registers all MCP tools with the server.
// Each tool maps 1:1 to an API service method.
func registerTools(server *mcp.Server, client *api.Client) {
	registerUserTools(server, client)
	registerCalendarTools(server, client)
	registerWorkoutTools(server, client)
	registerPerformanceTools(server, client)
	registerPeaksTools(server, client)
	registerEquipmentTools(server, client)
	registerEventsTools(server, client)
	registerSettingsTools(server, client)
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

type AthleteIDInput struct {
	AthleteID int `json:"athleteId"`
}

type DateRangeInput struct {
	AthleteID int    `json:"athleteId"`
	StartDate string `json:"startDate"`
	EndDate   string `json:"endDate"`
}

func registerUserTools(server *mcp.Server, client *api.Client) {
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

func registerCalendarTools(server *mcp.Server, client *api.Client) {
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

	mcp.AddTool(server, &mcp.Tool{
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

	mcp.AddTool(server, &mcp.Tool{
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
}

type GetWorkoutsInput struct {
	DateRangeInput
}

type WorkoutIDInput struct {
	AthleteID int `json:"athleteId"`
	WorkoutID int `json:"workoutId"`
}

func registerWorkoutTools(server *mcp.Server, client *api.Client) {
	mcp.AddTool(server, &mcp.Tool{
		Name:        "get_workouts",
		Description: "Get a list of workouts within a date range. Requires athleteId, startDate (YYYY-MM-DD), endDate (YYYY-MM-DD)",
	}, func(ctx context.Context, req *mcp.CallToolRequest, input GetWorkoutsInput) (
		*mcp.CallToolResult, *WorkoutsOutput, error,
	) {
		workouts, err := client.Workouts.List(ctx, input.AthleteID, input.StartDate, input.EndDate)
		if err != nil {
			return nil, nil, err
		}
		return nil, &WorkoutsOutput{Workouts: workouts}, nil
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "get_workout",
		Description: "Get a single workout summary by ID. Requires athleteId and workoutId",
	}, func(ctx context.Context, req *mcp.CallToolRequest, input WorkoutIDInput) (
		*mcp.CallToolResult, *api.WorkoutSummary, error,
	) {
		workout, err := client.Workouts.Get(ctx, input.AthleteID, input.WorkoutID)
		return nil, workout, err
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "get_workout_details",
		Description: "Get workout details from /fitness/v6/athletes/{athleteId}/workouts/{workoutId}/details. Requires athleteId and workoutId",
	}, func(ctx context.Context, req *mcp.CallToolRequest, input WorkoutIDInput) (
		*mcp.CallToolResult, *api.WorkoutDetails, error,
	) {
		details, err := client.Workouts.GetDetails(ctx, input.AthleteID, input.WorkoutID)
		return nil, details, err
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "get_workout_detail_data",
		Description: "Get workout detail data from /fitness/v6/athletes/{athleteId}/workouts/{workoutId}/detaildata. Requires athleteId and workoutId",
	}, func(ctx context.Context, req *mcp.CallToolRequest, input WorkoutIDInput) (
		*mcp.CallToolResult, *api.WorkoutDetailData, error,
	) {
		detailData, err := client.Workouts.GetDetailData(ctx, input.AthleteID, input.WorkoutID)
		return nil, detailData, err
	})
}

func registerPerformanceTools(server *mcp.Server, client *api.Client) {
	mcp.AddTool(server, &mcp.Tool{
		Name:        "get_performance_data",
		Description: "Get fitness metrics (CTL, ATL, TSB) for a date range. Requires athleteId, startDate (YYYY-MM-DD), endDate (YYYY-MM-DD)",
	}, func(ctx context.Context, req *mcp.CallToolRequest, input DateRangeInput) (
		*mcp.CallToolResult, *api.PerformanceDataResponse, error,
	) {
		metrics, err := client.Performance.GetData(ctx, input.AthleteID, input.StartDate, input.EndDate)
		return nil, metrics, err
	})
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
}

func registerPeaksTools(server *mcp.Server, client *api.Client) {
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
		peaks, err := client.Peaks.Get(ctx, input.AthleteID, input.Sport, input.Type, opts)
		return nil, peaks, err
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "get_all_peaks",
		Description: "Get all peaks/personal records for a sport. Requires athleteId, sport (Bike/Run). Optional: startDate, endDate",
	}, func(ctx context.Context, req *mcp.CallToolRequest, input GetAllPeaksInput) (
		*mcp.CallToolResult, *api.PeaksResponse, error,
	) {
		opts := &api.ListPeaksOptions{
			StartDate: input.StartDate,
			EndDate:   input.EndDate,
		}
		peaks, err := client.Peaks.GetAll(ctx, input.AthleteID, input.Sport, opts)
		return nil, peaks, err
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "get_personalrecord_workout",
		Description: "Get personal records for a workout from /personalrecord/v2/athletes/{athleteId}/workouts/{workoutId}. Requires athleteId and workoutId",
	}, func(ctx context.Context, req *mcp.CallToolRequest, input WorkoutIDInput) (
		*mcp.CallToolResult, *api.PersonalRecordWorkout, error,
	) {
		records, err := client.Peaks.GetPersonalRecordWorkout(ctx, input.AthleteID, input.WorkoutID)
		return nil, records, err
	})
}

func registerEquipmentTools(server *mcp.Server, client *api.Client) {
	mcp.AddTool(server, &mcp.Tool{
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

func registerEventsTools(server *mcp.Server, client *api.Client) {
	mcp.AddTool(server, &mcp.Tool{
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
}

func registerSettingsTools(server *mcp.Server, client *api.Client) {
	mcp.AddTool(server, &mcp.Tool{
		Name:        "get_settings",
		Description: "Get athlete settings including profile info and training zones. Requires athleteId",
	}, func(ctx context.Context, req *mcp.CallToolRequest, input AthleteIDInput) (
		*mcp.CallToolResult, *api.AthleteSettings, error,
	) {
		settings, err := client.Settings.Get(ctx, input.AthleteID)
		return nil, settings, err
	})
}
