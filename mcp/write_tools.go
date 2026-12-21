package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/robinvdvleuten/trainingpeaks-mcp/api"
)

// WriteOutput carries whatever TrainingPeaks returned for a write; many writes
// return nothing, so result is often empty.
type WriteOutput struct {
	OK     bool           `json:"ok"`
	Result map[string]any `json:"result,omitempty"`
}

func written(result map[string]any, err error) (*mcp.CallToolResult, *WriteOutput, error) {
	if err != nil {
		return nil, nil, err
	}
	return nil, &WriteOutput{OK: true, Result: result}, nil
}

type SetPrivateWorkoutNoteInput struct {
	WorkoutID int    `json:"workoutId"`
	Note      string `json:"note"`
}

type WorkoutCommentInput struct {
	AthleteID int    `json:"athleteId"`
	WorkoutID int    `json:"workoutId"`
	Comment   string `json:"comment"`
}

type PairWorkoutsInput struct {
	AthleteID          int `json:"athleteId"`
	CompletedWorkoutID int `json:"completedWorkoutId"`
	PlannedWorkoutID   int `json:"plannedWorkoutId"`
}

type CopyWorkoutInput struct {
	AthleteID int    `json:"athleteId"`
	WorkoutID int    `json:"workoutId"`
	Date      string `json:"date"`
	Title     string `json:"title,omitempty"`
}

type ScheduleLibraryItemInput struct {
	AthleteID int    `json:"athleteId"`
	LibraryID int    `json:"libraryId"`
	ItemID    int    `json:"itemId"`
	Date      string `json:"date"`
}

type ScheduleStrengthLibraryItemInput struct {
	AthleteID  int    `json:"athleteId"`
	ItemID     int    `json:"itemId"`
	Date       string `json:"date"`
	OrderOnDay int    `json:"orderOnDay,omitempty"`
}

type CreateCalendarNoteInput struct {
	AthleteID   int    `json:"athleteId"`
	Date        string `json:"date"`
	Title       string `json:"title"`
	Description string `json:"description,omitempty"`
}

type UpdateCalendarNoteInput struct {
	AthleteID   int     `json:"athleteId"`
	NoteID      int     `json:"noteId"`
	Title       *string `json:"title,omitempty"`
	Description *string `json:"description,omitempty"`
	Date        *string `json:"date,omitempty"`
	IsHidden    *bool   `json:"isHidden,omitempty"`
}

type CalendarNoteCommentInput struct {
	AthleteID int    `json:"athleteId"`
	NoteID    int    `json:"noteId"`
	Comment   string `json:"comment"`
}

type CreateAvailabilityInput struct {
	AthleteID    int    `json:"athleteId"`
	StartDate    string `json:"startDate"`
	EndDate      string `json:"endDate"`
	Limited      bool   `json:"limited,omitempty"`
	SportTypeIDs []int  `json:"sportTypeIds,omitempty"`
	Description  string `json:"description,omitempty"`
}

type DeleteAvailabilityInput struct {
	AthleteID      int `json:"athleteId"`
	AvailabilityID int `json:"availabilityId"`
}

type LogMetricsInput struct {
	AthleteID  int      `json:"athleteId"`
	Date       string   `json:"date"`
	WeightKg   *float64 `json:"weightKg,omitempty"`
	Pulse      *float64 `json:"pulse,omitempty"`
	HRV        *float64 `json:"hrv,omitempty"`
	SleepHours *float64 `json:"sleepHours,omitempty"`
	SpO2       *float64 `json:"spo2,omitempty"`
	Steps      *float64 `json:"steps,omitempty"`
	RMR        *float64 `json:"rmr,omitempty"`
	Injury     *float64 `json:"injury,omitempty"`
}

type UpdateNutritionSettingsInput struct {
	AthleteID       int `json:"athleteId"`
	PlannedCalories int `json:"plannedCalories"`
}

// registerWriteTools registers the tools that change TrainingPeaks data.
func registerWriteTools(server *mcp.Server, client *api.Client, logger *slog.Logger) {
	addWriteTool(server, logger, &mcp.Tool{
		Name:        "set_workout_private_note",
		Description: "Set the private note on a workout, replacing any existing note. An empty note clears it. Only the athlete sees it; for a comment the coach sees, use add_workout_comment. Requires workoutId and note",
	}, true, true, func(ctx context.Context, req *mcp.CallToolRequest, input SetPrivateWorkoutNoteInput) (
		*mcp.CallToolResult, *WriteOutput, error,
	) {
		return written(client.Workouts.SetPrivateWorkoutNote(ctx, input.WorkoutID, input.Note))
	})

	addWriteTool(server, logger, &mcp.Tool{
		Name:        "add_workout_comment",
		Description: "Add a comment to a workout's comment thread, visible to athlete and coach. Each call posts a new comment, so repeating it posts a duplicate. Requires athleteId, workoutId and comment",
	}, false, false, func(ctx context.Context, req *mcp.CallToolRequest, input WorkoutCommentInput) (
		*mcp.CallToolResult, *WriteOutput, error,
	) {
		return written(client.Workouts.AddComment(ctx, input.AthleteID, input.WorkoutID, input.Comment))
	})

	addWriteTool(server, logger, &mcp.Tool{
		Name:        "pair_workouts",
		Description: "Pair a completed workout with a planned workout on the calendar, merging them into one workout. This changes which workout IDs exist; re-read workouts afterwards. Requires athleteId, completedWorkoutId and plannedWorkoutId",
	}, true, false, func(ctx context.Context, req *mcp.CallToolRequest, input PairWorkoutsInput) (
		*mcp.CallToolResult, *WriteOutput, error,
	) {
		return written(client.Workouts.Pair(ctx, input.AthleteID, input.CompletedWorkoutID, input.PlannedWorkoutID))
	})

	addWriteTool(server, logger, &mcp.Tool{
		Name:        "unpair_workout",
		Description: "Split a paired workout back into a separate planned and completed workout. This changes which workout IDs exist; re-read workouts afterwards. Requires athleteId and workoutId",
	}, true, false, func(ctx context.Context, req *mcp.CallToolRequest, input WorkoutIDInput) (
		*mcp.CallToolResult, *WriteOutput, error,
	) {
		return written(client.Workouts.Unpair(ctx, input.AthleteID, input.WorkoutID))
	})

	addWriteTool(server, logger, &mcp.Tool{
		Name:        "copy_workout",
		Description: "Copy a workout's planned fields (sport, title, planned duration/distance/TSS/IF, description, coach comments, tags, interval structure) to a new planned workout on another date. Completed data is not copied. Each call creates a new workout. Requires athleteId, workoutId and date (YYYY-MM-DD). Optional title replaces the copied title",
	}, false, false, func(ctx context.Context, req *mcp.CallToolRequest, input CopyWorkoutInput) (
		*mcp.CallToolResult, *WriteOutput, error,
	) {
		source, err := client.Workouts.Get(ctx, input.AthleteID, input.WorkoutID)
		if err != nil {
			return nil, nil, err
		}
		payload, err := copyWorkoutPayload(source, input.AthleteID, input.Date, input.Title)
		if err != nil {
			return nil, nil, err
		}
		return written(client.Workouts.Create(ctx, input.AthleteID, payload))
	})

	addWriteTool(server, logger, &mcp.Tool{
		Name:        "schedule_library_item",
		Description: "Put a workout library template on the calendar as a planned workout on a date, including its interval structure. Each call creates a new workout. Requires athleteId, libraryId and itemId (from get_libraries / get_library_items) and date (YYYY-MM-DD)",
	}, false, false, func(ctx context.Context, req *mcp.CallToolRequest, input ScheduleLibraryItemInput) (
		*mcp.CallToolResult, *WriteOutput, error,
	) {
		item, err := client.Library.GetLibraryItem(ctx, input.LibraryID, input.ItemID)
		if err != nil {
			return nil, nil, err
		}
		payload, err := libraryItemPayload(item, input.AthleteID, input.Date)
		if err != nil {
			return nil, nil, err
		}
		return written(client.Workouts.Create(ctx, input.AthleteID, payload))
	})

	addWriteTool(server, logger, &mcp.Tool{
		Name:        "schedule_strength_library_item",
		Description: "Put a strength workout template on the calendar as a planned strength workout on a date, and return the created workout. Each call creates a new workout. Requires athleteId, itemId (an id from get_strength_library_items) and date (YYYY-MM-DD). Optional orderOnDay (position among the day's workouts, default 1)",
	}, false, false, func(ctx context.Context, req *mcp.CallToolRequest, input ScheduleStrengthLibraryItemInput) (
		*mcp.CallToolResult, *api.StrengthWorkoutDetail, error,
	) {
		workout, err := client.Strength.ScheduleLibraryItem(ctx, input.AthleteID, input.ItemID, input.Date, input.OrderOnDay)
		return nil, workout, err
	})

	addWriteTool(server, logger, &mcp.Tool{
		Name:        "create_calendar_note",
		Description: "Create a calendar note on a date. Each call creates a new note. Requires athleteId, date (YYYY-MM-DD) and title. Optional description",
	}, false, false, func(ctx context.Context, req *mcp.CallToolRequest, input CreateCalendarNoteInput) (
		*mcp.CallToolResult, *WriteOutput, error,
	) {
		return written(client.Calendar.CreateNote(ctx, input.AthleteID, input.Date, input.Title, input.Description))
	})

	addWriteTool(server, logger, &mcp.Tool{
		Name:        "update_calendar_note",
		Description: "Change a calendar note's title, description, date (YYYY-MM-DD) or isHidden; fields left out keep their value. Requires athleteId, noteId and at least one field to change",
	}, true, true, func(ctx context.Context, req *mcp.CallToolRequest, input UpdateCalendarNoteInput) (
		*mcp.CallToolResult, *WriteOutput, error,
	) {
		return written(client.Calendar.UpdateNote(ctx, input.AthleteID, input.NoteID, api.NoteChanges{
			Title:       input.Title,
			Description: input.Description,
			Date:        input.Date,
			IsHidden:    input.IsHidden,
		}))
	})

	addWriteTool(server, logger, &mcp.Tool{
		Name:        "add_calendar_note_comment",
		Description: "Add a comment to a calendar note. Each call posts a new comment, so repeating it posts a duplicate. Requires athleteId, noteId and comment",
	}, false, false, func(ctx context.Context, req *mcp.CallToolRequest, input CalendarNoteCommentInput) (
		*mcp.CallToolResult, *WriteOutput, error,
	) {
		return written(client.Calendar.AddNoteComment(ctx, input.AthleteID, input.NoteID, input.Comment))
	})

	addWriteTool(server, logger, &mcp.Tool{
		Name:        "create_availability",
		Description: "Mark the athlete unavailable from startDate to endDate (YYYY-MM-DD, inclusive). Set limited to true for limited availability, with sportTypeIds (workout type IDs from get_workout_types) listing the sports still possible. Optional description. Each call creates a new entry. Requires athleteId, startDate and endDate",
	}, false, false, func(ctx context.Context, req *mcp.CallToolRequest, input CreateAvailabilityInput) (
		*mcp.CallToolResult, *WriteOutput, error,
	) {
		return written(client.Calendar.CreateAvailability(ctx, input.AthleteID, api.NewAvailability{
			StartDate:    input.StartDate,
			EndDate:      input.EndDate,
			Limited:      input.Limited,
			SportTypeIDs: input.SportTypeIDs,
			Description:  input.Description,
		}))
	})

	addWriteTool(server, logger, &mcp.Tool{
		Name:        "delete_availability",
		Description: "Delete an availability entry. Cannot be undone. Requires athleteId and availabilityId (the id from get_availability)",
	}, true, true, func(ctx context.Context, req *mcp.CallToolRequest, input DeleteAvailabilityInput) (
		*mcp.CallToolResult, *WriteOutput, error,
	) {
		return written(nil, client.Calendar.DeleteAvailability(ctx, input.AthleteID, input.AvailabilityID))
	})

	addWriteTool(server, logger, &mcp.Tool{
		Name:        "log_metrics",
		Description: "Log health metrics for a date: weightKg, pulse (bpm), hrv, sleepHours, spo2 (%), steps, rmr (kcal), injury (1-10). Give at least one. Each call adds entries, so repeating it logs duplicates. Requires athleteId and date (YYYY-MM-DD)",
	}, false, false, func(ctx context.Context, req *mcp.CallToolRequest, input LogMetricsInput) (
		*mcp.CallToolResult, *WriteOutput, error,
	) {
		return written(client.Metrics.LogMetrics(ctx, input.AthleteID, input.Date, api.HealthMetrics{
			WeightKg:   input.WeightKg,
			Pulse:      input.Pulse,
			HRV:        input.HRV,
			SleepHours: input.SleepHours,
			SpO2:       input.SpO2,
			Steps:      input.Steps,
			RMR:        input.RMR,
			Injury:     input.Injury,
		}))
	})

	addWriteTool(server, logger, &mcp.Tool{
		Name:        "update_nutrition_settings",
		Description: "Set the athlete's planned daily calories (0-20000), replacing the current value. Requires athleteId and plannedCalories",
	}, true, true, func(ctx context.Context, req *mcp.CallToolRequest, input UpdateNutritionSettingsInput) (
		*mcp.CallToolResult, *WriteOutput, error,
	) {
		return written(client.Settings.UpdateNutritionSettings(ctx, input.AthleteID, input.PlannedCalories))
	})
}

// copyWorkoutPayload builds a planned-workout payload from an existing
// workout's planned fields; completed data is never copied.
func copyWorkoutPayload(w *api.WorkoutSummary, athleteID int, date, title string) (map[string]any, error) {
	if _, err := time.Parse(time.DateOnly, date); err != nil {
		return nil, fmt.Errorf("invalid date %q: must be YYYY-MM-DD", date)
	}
	payload := map[string]any{
		"athleteId":  athleteID,
		"workoutDay": date + "T00:00:00",
	}
	if w.WorkoutTypeValueID != nil {
		// v6 workouts omit workoutTypeFamilyId, but for every base sport in
		// /fitness/v6/workouttypes the family ID equals the value ID (Swim 1/1,
		// Bike 2/2, Run 3/3, … Other 100/100); subtypes live in workoutSubTypeId.
		payload["workoutTypeValueId"] = *w.WorkoutTypeValueID
		payload["workoutTypeFamilyId"] = *w.WorkoutTypeValueID
	}
	if title == "" && w.Title != nil {
		title = *w.Title
	}
	payload["title"] = title
	setIfPresent(payload, "workoutSubTypeId", w.WorkoutSubTypeID)
	setIfPresent(payload, "totalTimePlanned", w.TotalTimePlanned)
	setIfPresent(payload, "distancePlanned", w.DistancePlanned)
	setIfPresent(payload, "tssPlanned", w.TSSPlanned)
	setIfPresent(payload, "ifPlanned", w.IFPlanned)
	setIfPresent(payload, "elevationGainPlanned", w.ElevationGainPlanned)
	setIfPresent(payload, "caloriesPlanned", w.CaloriesPlanned)
	setIfPresent(payload, "description", w.Description)
	setIfPresent(payload, "coachComments", w.CoachComments)
	setIfPresent(payload, "userTags", w.UserTags)
	// Keep the planned time of day, moved to the new date.
	if w.StartTimePlanned != nil && len(*w.StartTimePlanned) >= len(time.DateOnly) {
		payload["startTimePlanned"] = date + (*w.StartTimePlanned)[len(time.DateOnly):]
	}
	if len(w.Structure) > 0 {
		structure, err := json.Marshal(w.Structure)
		if err != nil {
			return nil, fmt.Errorf("encode structure: %w", err)
		}
		// Calendar workouts carry structure as a JSON string.
		payload["structure"] = string(structure)
	}
	return payload, nil
}

// libraryItemPayload builds a planned-workout payload from a library template.
func libraryItemPayload(item map[string]any, athleteID int, date string) (map[string]any, error) {
	if _, err := time.Parse(time.DateOnly, date); err != nil {
		return nil, fmt.Errorf("invalid date %q: must be YYYY-MM-DD", date)
	}
	payload := map[string]any{
		"athleteId":           athleteID,
		"workoutDay":          date + "T00:00:00",
		"workoutTypeFamilyId": item["workoutTypeId"],
		"workoutTypeValueId":  item["workoutTypeId"],
		"title":               item["itemName"],
	}
	for _, key := range []string{"workoutSubTypeId", "totalTimePlanned", "tssPlanned", "ifPlanned", "distancePlanned", "elevationGainPlanned", "caloriesPlanned", "description", "coachComments"} {
		if v, ok := item[key]; ok && v != nil {
			payload[key] = v
		}
	}
	if structure, ok := item["structure"]; ok && structure != nil {
		encoded, err := json.Marshal(structure)
		if err != nil {
			return nil, fmt.Errorf("encode structure: %w", err)
		}
		payload["structure"] = string(encoded)
	}
	return payload, nil
}

func setIfPresent[T any](payload map[string]any, key string, v *T) {
	if v != nil {
		payload[key] = *v
	}
}
