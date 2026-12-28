package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/robinvdvleuten/trainingpeaks-mcp/api"
)

// WriteOutput carries whatever TrainingPeaks returned for a write; many writes
// return nothing, so result is often empty.
type WriteOutput struct {
	OK     bool           `json:"ok"`
	Result map[string]any `json:"result,omitempty"`
}

func written(result map[string]any, err error) (*WriteOutput, error) {
	if err != nil {
		return nil, err
	}
	return &WriteOutput{OK: true, Result: result}, nil
}

type SetPrivateWorkoutNoteInput struct {
	WorkoutID int    `json:"workoutId" jsonschema:"Workout ID."`
	Note      string `json:"note" jsonschema:"Private note text. Pass an empty string to clear the existing note."`
}

type WorkoutCommentInput struct {
	AthleteID int    `json:"athleteId,omitempty" jsonschema:"Athlete ID. Optional — defaults to the signed-in athlete."`
	WorkoutID int    `json:"workoutId" jsonschema:"Workout ID."`
	Comment   string `json:"comment" jsonschema:"Comment text visible to both athlete and coach."`
}

type PairWorkoutsInput struct {
	AthleteID          int `json:"athleteId,omitempty" jsonschema:"Athlete ID. Optional — defaults to the signed-in athlete."`
	CompletedWorkoutID int `json:"completedWorkoutId" jsonschema:"ID of the completed workout."`
	PlannedWorkoutID   int `json:"plannedWorkoutId" jsonschema:"ID of the planned workout."`
}

type UnpairWorkoutInput struct {
	AthleteID int `json:"athleteId,omitempty" jsonschema:"Athlete ID. Optional — defaults to the signed-in athlete."`
	WorkoutID int `json:"workoutId" jsonschema:"ID of the paired workout to split."`
}

type CopyWorkoutInput struct {
	AthleteID int    `json:"athleteId,omitempty" jsonschema:"Athlete ID. Optional — defaults to the signed-in athlete."`
	WorkoutID int    `json:"workoutId" jsonschema:"Source workout ID."`
	Date      string `json:"date" jsonschema:"Target date in YYYY-MM-DD format."`
	Title     string `json:"title,omitempty" jsonschema:"Optional replacement title for the copied workout."`
}

type ScheduleLibraryItemInput struct {
	AthleteID int    `json:"athleteId,omitempty" jsonschema:"Athlete ID. Optional — defaults to the signed-in athlete."`
	LibraryID int    `json:"libraryId" jsonschema:"Workout library ID from get_libraries."`
	ItemID    int    `json:"itemId" jsonschema:"Library item ID from get_libraries."`
	Date      string `json:"date" jsonschema:"Target date in YYYY-MM-DD format."`
}

type ScheduleStrengthLibraryItemInput struct {
	AthleteID  int    `json:"athleteId,omitempty" jsonschema:"Athlete ID. Optional — defaults to the signed-in athlete."`
	ItemID     int    `json:"itemId" jsonschema:"Strength library item ID from get_libraries (with includeStrength=true)."`
	Date       string `json:"date" jsonschema:"Target date in YYYY-MM-DD format."`
	OrderOnDay int    `json:"orderOnDay,omitempty" jsonschema:"Position among the day's workouts (default 1)."`
}

type CreateCalendarNoteInput struct {
	AthleteID   int    `json:"athleteId,omitempty" jsonschema:"Athlete ID. Optional — defaults to the signed-in athlete."`
	Date        string `json:"date" jsonschema:"Note date in YYYY-MM-DD format."`
	Title       string `json:"title" jsonschema:"Note title."`
	Description string `json:"description,omitempty" jsonschema:"Optional note body."`
}

type UpdateCalendarNoteInput struct {
	AthleteID   int     `json:"athleteId,omitempty" jsonschema:"Athlete ID. Optional — defaults to the signed-in athlete."`
	NoteID      int     `json:"noteId" jsonschema:"Calendar note ID."`
	Title       *string `json:"title,omitempty" jsonschema:"New title (omit to keep existing)."`
	Description *string `json:"description,omitempty" jsonschema:"New description (omit to keep existing)."`
	Date        *string `json:"date,omitempty" jsonschema:"New date in YYYY-MM-DD format (omit to keep existing)."`
	IsHidden    *bool   `json:"isHidden,omitempty" jsonschema:"Hide or show the note (omit to keep existing)."`
}

type CalendarNoteCommentInput struct {
	AthleteID int    `json:"athleteId,omitempty" jsonschema:"Athlete ID. Optional — defaults to the signed-in athlete."`
	NoteID    int    `json:"noteId" jsonschema:"Calendar note ID."`
	Comment   string `json:"comment" jsonschema:"Comment text to append."`
}

type CreateAvailabilityInput struct {
	AthleteID    int    `json:"athleteId,omitempty" jsonschema:"Athlete ID. Optional — defaults to the signed-in athlete."`
	StartDate    string `json:"startDate" jsonschema:"Start date inclusive in YYYY-MM-DD format."`
	EndDate      string `json:"endDate" jsonschema:"End date inclusive in YYYY-MM-DD format."`
	Limited      bool   `json:"limited,omitempty" jsonschema:"True for limited availability (some sports still possible); false for fully unavailable."`
	SportTypeIDs []int  `json:"sportTypeIds,omitempty" jsonschema:"When limited=true, workout type IDs from get_workout_types that remain possible."`
	Description  string `json:"description,omitempty" jsonschema:"Optional note describing the unavailability."`
}

type DeleteAvailabilityInput struct {
	AthleteID      int `json:"athleteId,omitempty" jsonschema:"Athlete ID. Optional — defaults to the signed-in athlete."`
	AvailabilityID int `json:"availabilityId" jsonschema:"Availability entry ID from get_calendar (with include: [availability])."`
}

type LogHealthMetricsInput struct {
	AthleteID  int      `json:"athleteId,omitempty" jsonschema:"Athlete ID. Optional — defaults to the signed-in athlete."`
	Date       string   `json:"date" jsonschema:"Date in YYYY-MM-DD format."`
	WeightKg   *float64 `json:"weightKg,omitempty" jsonschema:"Body weight in kilograms."`
	Pulse      *float64 `json:"pulse,omitempty" jsonschema:"Resting heart rate in bpm."`
	HRV        *float64 `json:"hrv,omitempty" jsonschema:"Heart rate variability."`
	SleepHours *float64 `json:"sleepHours,omitempty" jsonschema:"Sleep duration in hours."`
	SpO2       *float64 `json:"spo2,omitempty" jsonschema:"Blood oxygen saturation percentage."`
	Steps      *float64 `json:"steps,omitempty" jsonschema:"Daily step count."`
	RMR        *float64 `json:"rmr,omitempty" jsonschema:"Resting metabolic rate in kcal."`
	Injury     *float64 `json:"injury,omitempty" jsonschema:"Injury score (1-10)."`
}

type UpdateNutritionSettingsInput struct {
	AthleteID       int `json:"athleteId,omitempty" jsonschema:"Athlete ID. Optional — defaults to the signed-in athlete."`
	PlannedCalories int `json:"plannedCalories" jsonschema:"Planned daily calories (0-20000)."`
}

// registerWriteTools registers the tools that change TrainingPeaks data.
func (r *registrar) registerWriteTools() {
	addWriteTool(r, "set_workout_private_note",
		"Set or clear the private note on a workout, replacing any existing note. Only the athlete sees it; use add_workout_comment for comments visible to the coach.",
		true, true, func(ctx context.Context, in SetPrivateWorkoutNoteInput) (*WriteOutput, error) {
			return written(r.client.Workouts.SetPrivateWorkoutNote(ctx, in.WorkoutID, in.Note))
		})

	addWriteTool(r, "add_workout_comment",
		"Append a comment to a workout's comment thread (visible to athlete and coach). Repeating this call posts a duplicate comment.",
		false, false, func(ctx context.Context, in WorkoutCommentInput) (*WriteOutput, error) {
			athleteID, err := r.resolveAthleteID(ctx, in.AthleteID)
			if err != nil {
				return nil, err
			}
			return written(r.client.Workouts.AddComment(ctx, athleteID, in.WorkoutID, in.Comment))
		})

	addWriteTool(r, "pair_workouts",
		"Pair a completed workout with a planned workout on the calendar, merging them into one workout. Workout IDs change; re-read the calendar afterwards.",
		true, false, func(ctx context.Context, in PairWorkoutsInput) (*WriteOutput, error) {
			athleteID, err := r.resolveAthleteID(ctx, in.AthleteID)
			if err != nil {
				return nil, err
			}
			return written(r.client.Workouts.Pair(ctx, athleteID, in.CompletedWorkoutID, in.PlannedWorkoutID))
		})

	addWriteTool(r, "unpair_workout",
		"Split a paired workout back into separate planned and completed workouts. Workout IDs change; re-read the calendar afterwards.",
		true, false, func(ctx context.Context, in UnpairWorkoutInput) (*WriteOutput, error) {
			athleteID, err := r.resolveAthleteID(ctx, in.AthleteID)
			if err != nil {
				return nil, err
			}
			return written(r.client.Workouts.Unpair(ctx, athleteID, in.WorkoutID))
		})

	addWriteTool(r, "copy_workout",
		"Copy a workout's planned fields (sport, title, planned duration/distance/TSS/IF, description, coach comments, tags, interval structure) to a new planned workout on another date. Completed data is never copied. Repeating creates another copy.",
		false, false, func(ctx context.Context, in CopyWorkoutInput) (*WriteOutput, error) {
			athleteID, err := r.resolveAthleteID(ctx, in.AthleteID)
			if err != nil {
				return nil, err
			}
			source, err := r.client.Workouts.Get(ctx, athleteID, in.WorkoutID)
			if err != nil {
				return nil, err
			}
			payload, err := copyWorkoutPayload(source, athleteID, in.Date, in.Title)
			if err != nil {
				return nil, err
			}
			return written(r.client.Workouts.Create(ctx, athleteID, payload))
		})

	addWriteTool(r, "schedule_library_item",
		"Schedule a workout library template on the calendar as a planned workout on a date, including its interval structure. Repeating creates a duplicate.",
		false, false, func(ctx context.Context, in ScheduleLibraryItemInput) (*WriteOutput, error) {
			athleteID, err := r.resolveAthleteID(ctx, in.AthleteID)
			if err != nil {
				return nil, err
			}
			item, err := r.client.Library.GetLibraryItem(ctx, in.LibraryID, in.ItemID)
			if err != nil {
				return nil, err
			}
			payload, err := libraryItemPayload(item, athleteID, in.Date)
			if err != nil {
				return nil, err
			}
			return written(r.client.Workouts.Create(ctx, athleteID, payload))
		})

	addWriteTool(r, "schedule_strength_library_item",
		"Schedule a strength workout template on the calendar on a date and return the created strength workout. Repeating creates a duplicate.",
		false, false, func(ctx context.Context, in ScheduleStrengthLibraryItemInput) (*api.StrengthWorkoutDetail, error) {
			athleteID, err := r.resolveAthleteID(ctx, in.AthleteID)
			if err != nil {
				return nil, err
			}
			return r.client.Strength.ScheduleLibraryItem(ctx, athleteID, in.ItemID, in.Date, in.OrderOnDay)
		})

	addWriteTool(r, "create_calendar_note",
		"Create a new calendar note on a date. Repeating creates a duplicate.",
		false, false, func(ctx context.Context, in CreateCalendarNoteInput) (*WriteOutput, error) {
			athleteID, err := r.resolveAthleteID(ctx, in.AthleteID)
			if err != nil {
				return nil, err
			}
			return written(r.client.Calendar.CreateNote(ctx, athleteID, in.Date, in.Title, in.Description))
		})

	addWriteTool(r, "update_calendar_note",
		"Update a calendar note's title, description, date, or visibility; omitted fields keep their existing values.",
		true, true, func(ctx context.Context, in UpdateCalendarNoteInput) (*WriteOutput, error) {
			athleteID, err := r.resolveAthleteID(ctx, in.AthleteID)
			if err != nil {
				return nil, err
			}
			return written(r.client.Calendar.UpdateNote(ctx, athleteID, in.NoteID, api.NoteChanges{
				Title:       in.Title,
				Description: in.Description,
				Date:        in.Date,
				IsHidden:    in.IsHidden,
			}))
		})

	addWriteTool(r, "add_calendar_note_comment",
		"Append a comment to a calendar note. Repeating posts a duplicate comment.",
		false, false, func(ctx context.Context, in CalendarNoteCommentInput) (*WriteOutput, error) {
			athleteID, err := r.resolveAthleteID(ctx, in.AthleteID)
			if err != nil {
				return nil, err
			}
			return written(r.client.Calendar.AddNoteComment(ctx, athleteID, in.NoteID, in.Comment))
		})

	addWriteTool(r, "create_availability",
		"Mark the athlete unavailable (or limited availability) across an inclusive date range. Repeating creates a duplicate entry.",
		false, false, func(ctx context.Context, in CreateAvailabilityInput) (*WriteOutput, error) {
			athleteID, err := r.resolveAthleteID(ctx, in.AthleteID)
			if err != nil {
				return nil, err
			}
			return written(r.client.Calendar.CreateAvailability(ctx, athleteID, api.NewAvailability{
				StartDate:    in.StartDate,
				EndDate:      in.EndDate,
				Limited:      in.Limited,
				SportTypeIDs: in.SportTypeIDs,
				Description:  in.Description,
			}))
		})

	addWriteTool(r, "delete_availability",
		"Delete an availability entry permanently. Cannot be undone.",
		true, true, func(ctx context.Context, in DeleteAvailabilityInput) (*WriteOutput, error) {
			athleteID, err := r.resolveAthleteID(ctx, in.AthleteID)
			if err != nil {
				return nil, err
			}
			return written(nil, r.client.Calendar.DeleteAvailability(ctx, athleteID, in.AvailabilityID))
		})

	addWriteTool(r, "log_health_metrics",
		"Log daily health metrics (provide at least one metric). Repeating appends duplicate entries.",
		false, false, func(ctx context.Context, in LogHealthMetricsInput) (*WriteOutput, error) {
			athleteID, err := r.resolveAthleteID(ctx, in.AthleteID)
			if err != nil {
				return nil, err
			}
			return written(r.client.Metrics.LogMetrics(ctx, athleteID, in.Date, api.HealthMetrics{
				WeightKg:   in.WeightKg,
				Pulse:      in.Pulse,
				HRV:        in.HRV,
				SleepHours: in.SleepHours,
				SpO2:       in.SpO2,
				Steps:      in.Steps,
				RMR:        in.RMR,
				Injury:     in.Injury,
			}))
		})

	addWriteTool(r, "update_nutrition_settings",
		"Set the athlete's planned daily calories (0-20000), replacing the current value.",
		true, true, func(ctx context.Context, in UpdateNutritionSettingsInput) (*WriteOutput, error) {
			athleteID, err := r.resolveAthleteID(ctx, in.AthleteID)
			if err != nil {
				return nil, err
			}
			return written(r.client.Settings.UpdateNutritionSettings(ctx, athleteID, in.PlannedCalories))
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
