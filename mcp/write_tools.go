package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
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

type CreateWorkoutInput struct {
	AthleteID       int            `json:"athleteId,omitempty" jsonschema:"Athlete ID. Optional — defaults to the signed-in athlete."`
	Date            string         `json:"date" jsonschema:"Workout date in YYYY-MM-DD or YYYY-MM-DDTHH:MM:SS format."`
	Sport           string         `json:"sport" jsonschema:"Sport name: Swim, Bike, Run, Brick, Crosstrain, Race, DayOff, MtnBike, Strength, Custom, XCSki, Rowing, Walk, or Other."`
	Title           string         `json:"title" jsonschema:"Workout title."`
	DurationMinutes *float64       `json:"durationMinutes,omitempty" jsonschema:"Optional planned duration in minutes."`
	Description     string         `json:"description,omitempty" jsonschema:"Optional workout description."`
	DistanceKm      *float64       `json:"distanceKm,omitempty" jsonschema:"Optional planned distance in kilometers."`
	TSSPlanned      *float64       `json:"tssPlanned,omitempty" jsonschema:"Optional planned Training Stress Score."`
	SubTypeID       *int           `json:"subTypeId,omitempty" jsonschema:"Optional workout subtype ID from get_workout_types (e.g. Road Bike=3)."`
	Tags            string         `json:"tags,omitempty" jsonschema:"Optional comma-separated user tags."`
	Feeling         *int           `json:"feeling,omitempty" jsonschema:"Optional feeling score (0-10)."`
	RPE             *int           `json:"rpe,omitempty" jsonschema:"Optional RPE score (0-10)."`
	IsHidden        *bool          `json:"isHidden,omitempty" jsonschema:"Optional flag to hide the workout from the athlete."`
	Structure       map[string]any `json:"structure,omitempty" jsonschema:"Optional native TrainingPeaks structured workout object."`
}

type UpdateWorkoutInput struct {
	AthleteID       int            `json:"athleteId,omitempty" jsonschema:"Athlete ID. Optional — defaults to the signed-in athlete."`
	WorkoutID       int            `json:"workoutId" jsonschema:"Workout ID to update."`
	Sport           *string        `json:"sport,omitempty" jsonschema:"Optional replacement sport name."`
	SubTypeID       *int           `json:"subTypeId,omitempty" jsonschema:"Optional workout subtype ID."`
	Title           *string        `json:"title,omitempty" jsonschema:"Optional new title."`
	Description     *string        `json:"description,omitempty" jsonschema:"Optional new description."`
	Date            *string        `json:"date,omitempty" jsonschema:"Optional new date (YYYY-MM-DD or YYYY-MM-DDTHH:MM:SS)."`
	DurationMinutes *float64       `json:"durationMinutes,omitempty" jsonschema:"Optional planned duration in minutes."`
	DistanceKm      *float64       `json:"distanceKm,omitempty" jsonschema:"Optional planned distance in kilometers."`
	TSSPlanned      *float64       `json:"tssPlanned,omitempty" jsonschema:"Optional planned TSS."`
	Tags            *string        `json:"tags,omitempty" jsonschema:"Optional comma-separated user tags."`
	AthleteComment  *string        `json:"athleteComment,omitempty" jsonschema:"Optional athlete comment field on the workout."`
	CoachComment    *string        `json:"coachComment,omitempty" jsonschema:"Optional coach comment field on the workout."`
	Feeling         *int           `json:"feeling,omitempty" jsonschema:"Optional feeling score (0-10)."`
	RPE             *int           `json:"rpe,omitempty" jsonschema:"Optional RPE score (0-10)."`
	IsHidden        *bool          `json:"isHidden,omitempty" jsonschema:"Optional flag to hide or show the workout."`
	Structure       map[string]any `json:"structure,omitempty" jsonschema:"Optional replacement native TrainingPeaks structured workout object."`
}

type DeleteWorkoutInput struct {
	AthleteID int `json:"athleteId,omitempty" jsonschema:"Athlete ID. Optional — defaults to the signed-in athlete."`
	WorkoutID int `json:"workoutId" jsonschema:"Workout ID to permanently delete."`
}

type ReorderWorkoutsInput struct {
	AthleteID  int   `json:"athleteId,omitempty" jsonschema:"Athlete ID. Optional — defaults to the signed-in athlete."`
	WorkoutIDs []int `json:"workoutIds" jsonschema:"Ordered list of workout IDs in desired display order on the day."`
}

type CreateStrengthWorkoutInput struct {
	AthleteID    int                      `json:"athleteId,omitempty" jsonschema:"Athlete ID. Optional — defaults to the signed-in athlete."`
	Date         string                   `json:"date" jsonschema:"Planned date in YYYY-MM-DD format."`
	Title        string                   `json:"title" jsonschema:"Strength workout title."`
	Blocks       []api.StrengthBlockInput `json:"blocks" jsonschema:"Ordered exercise blocks with sets and parameters."`
	Instructions string                   `json:"instructions,omitempty" jsonschema:"Optional free-text instructions for the session."`
}

type UpdateStrengthWorkoutInput struct {
	WorkoutID    int                      `json:"workoutId" jsonschema:"Strength workout ID from get_calendar."`
	Blocks       []api.StrengthBlockInput `json:"blocks,omitempty" jsonschema:"Optional replacement or appended blocks."`
	Title        *string                  `json:"title,omitempty" jsonschema:"Optional new title."`
	Instructions *string                  `json:"instructions,omitempty" jsonschema:"Optional new instructions."`
	Mode         string                   `json:"mode,omitempty" jsonschema:"How to apply blocks: replace (default) or append."`
	MarkComplete bool                     `json:"markComplete,omitempty" jsonschema:"Mark all blocks and sets complete, copying prescribed values into blank executed values."`
}

type DeleteStrengthWorkoutInput struct {
	WorkoutID int `json:"workoutId" jsonschema:"Strength workout ID to permanently delete."`
}

type UpdateFTPInput struct {
	AthleteID   int    `json:"athleteId,omitempty" jsonschema:"Athlete ID. Optional — defaults to the signed-in athlete."`
	FTP         int    `json:"ftp" jsonschema:"Functional Threshold Power in watts (1-2000)."`
	WorkoutType string `json:"workoutType,omitempty" jsonschema:"Power zone set to update: bike (default), run, or default."`
}

type UpdateHRZonesInput struct {
	AthleteID   int    `json:"athleteId,omitempty" jsonschema:"Athlete ID. Optional — defaults to the signed-in athlete."`
	ThresholdHR *int   `json:"thresholdHr,omitempty" jsonschema:"Lactate threshold heart rate in bpm (51-250)."`
	MaxHR       *int   `json:"maxHr,omitempty" jsonschema:"Maximum heart rate in bpm (51-250)."`
	RestingHR   *int   `json:"restingHr,omitempty" jsonschema:"Resting heart rate in bpm (21-120)."`
	WorkoutType string `json:"workoutType,omitempty" jsonschema:"HR zone set to update: general (default), bike, run, or swim."`
}

type UpdateSpeedZonesInput struct {
	AthleteID         int    `json:"athleteId,omitempty" jsonschema:"Athlete ID. Optional — defaults to the signed-in athlete."`
	RunThresholdPace  string `json:"runThresholdPace,omitempty" jsonschema:"Run threshold pace, e.g. '4:30/km' or '7:15/mi'."`
	SwimThresholdPace string `json:"swimThresholdPace,omitempty" jsonschema:"Swim threshold pace, e.g. '1:45/100m' or '1:35/100yd'."`
}

type CreateZonesInput struct {
	AthleteID         int      `json:"athleteId,omitempty" jsonschema:"Athlete ID. Optional — defaults to the signed-in athlete."`
	Metric            string   `json:"metric" jsonschema:"Zone metric: power, heartrate, or speed."`
	WorkoutType       string   `json:"workoutType" jsonschema:"Sport for the zone set (e.g. bike, run, swim, xcski)."`
	CalculationMethod int      `json:"calculationMethod" jsonschema:"Calculation method integer from get_zone_methods."`
	Threshold         *float64 `json:"threshold,omitempty" jsonschema:"Threshold in watts (power) or bpm (heartrate)."`
	Pace              string   `json:"pace,omitempty" jsonschema:"Threshold pace for speed zones (e.g. '4:30/km' or '1:45/100m')."`
	MaxHR             *int     `json:"maxHr,omitempty" jsonschema:"Optional max HR anchor for heartrate zones."`
	RestingHR         *int     `json:"restingHr,omitempty" jsonschema:"Optional resting HR anchor for heartrate zones."`
	Distance          int      `json:"distance,omitempty" jsonschema:"Optional distance in meters for speed zones."`
}

type CreateEventInput struct {
	AthleteID   int      `json:"athleteId,omitempty" jsonschema:"Athlete ID. Optional — defaults to the signed-in athlete."`
	Name        string   `json:"name" jsonschema:"Event or race name."`
	Date        string   `json:"date" jsonschema:"Event date in YYYY-MM-DD format."`
	EventType   string   `json:"eventType,omitempty" jsonschema:"Optional event type (e.g. RunningRoad, CyclingRoad, MultisportTriathlon); defaults to OtherOther."`
	Priority    string   `json:"priority,omitempty" jsonschema:"Priority level: A, B, or C (default C)."`
	DistanceKm  *float64 `json:"distanceKm,omitempty" jsonschema:"Optional race distance in kilometers."`
	CTLTarget   *float64 `json:"ctlTarget,omitempty" jsonschema:"Optional target CTL for the event."`
	Description string   `json:"description,omitempty" jsonschema:"Optional event description."`
}

type UpdateEventInput struct {
	AthleteID   int      `json:"athleteId,omitempty" jsonschema:"Athlete ID. Optional — defaults to the signed-in athlete."`
	EventID     int      `json:"eventId" jsonschema:"Event ID from get_events."`
	Name        *string  `json:"name,omitempty" jsonschema:"Optional new name."`
	Date        *string  `json:"date,omitempty" jsonschema:"Optional new date (YYYY-MM-DD)."`
	EventType   *string  `json:"eventType,omitempty" jsonschema:"Optional new event type."`
	Priority    *string  `json:"priority,omitempty" jsonschema:"Optional priority: A, B, or C."`
	DistanceKm  *float64 `json:"distanceKm,omitempty" jsonschema:"Optional distance in kilometers."`
	CTLTarget   *float64 `json:"ctlTarget,omitempty" jsonschema:"Optional CTL target."`
	Description *string  `json:"description,omitempty" jsonschema:"Optional description."`
	WorkoutIDs  []int    `json:"workoutIds,omitempty" jsonschema:"Optional ordered workout IDs to link as event legs (replaces existing list)."`
}

type DeleteEventInput struct {
	AthleteID int `json:"athleteId,omitempty" jsonschema:"Athlete ID. Optional — defaults to the signed-in athlete."`
	EventID   int `json:"eventId" jsonschema:"Event ID to permanently delete."`
}

type DeleteCalendarNoteInput struct {
	AthleteID int `json:"athleteId,omitempty" jsonschema:"Athlete ID. Optional — defaults to the signed-in athlete."`
	NoteID    int `json:"noteId" jsonschema:"Calendar note ID to permanently delete."`
}

type CreateEquipmentInput struct {
	AthleteID          int      `json:"athleteId,omitempty" jsonschema:"Athlete ID. Optional — defaults to the signed-in athlete."`
	Name               string   `json:"name" jsonschema:"Equipment name."`
	Type               string   `json:"type" jsonschema:"Equipment type: bike or shoe."`
	Brand              string   `json:"brand,omitempty" jsonschema:"Optional brand name."`
	Model              string   `json:"model,omitempty" jsonschema:"Optional model name."`
	Notes              string   `json:"notes,omitempty" jsonschema:"Optional notes."`
	DateOfPurchase     string   `json:"dateOfPurchase,omitempty" jsonschema:"Optional purchase date (YYYY-MM-DD)."`
	StartingDistanceKm float64  `json:"startingDistanceKm,omitempty" jsonschema:"Optional starting distance in kilometers."`
	MaxDistanceKm      *float64 `json:"maxDistanceKm,omitempty" jsonschema:"Optional maximum distance in kilometers."`
	IsDefault          bool     `json:"isDefault,omitempty" jsonschema:"Set as default equipment for its type."`
	Wheels             string   `json:"wheels,omitempty" jsonschema:"Optional wheel description (bike only)."`
	CrankLengthMm      *float64 `json:"crankLengthMm,omitempty" jsonschema:"Optional crank length in millimeters (bike only)."`
}

type UpdateEquipmentInput struct {
	AthleteID     int      `json:"athleteId,omitempty" jsonschema:"Athlete ID. Optional — defaults to the signed-in athlete."`
	EquipmentID   int      `json:"equipmentId" jsonschema:"Equipment ID from get_equipment."`
	Name          *string  `json:"name,omitempty" jsonschema:"Optional new name."`
	Brand         *string  `json:"brand,omitempty" jsonschema:"Optional new brand."`
	Model         *string  `json:"model,omitempty" jsonschema:"Optional new model."`
	Notes         *string  `json:"notes,omitempty" jsonschema:"Optional new notes."`
	Retired       *bool    `json:"retired,omitempty" jsonschema:"Optional retirement flag."`
	IsDefault     *bool    `json:"isDefault,omitempty" jsonschema:"Optional default flag."`
	MaxDistanceKm *float64 `json:"maxDistanceKm,omitempty" jsonschema:"Optional max distance in kilometers."`
	Wheels        *string  `json:"wheels,omitempty" jsonschema:"Optional wheel description (bike only)."`
	CrankLengthMm *float64 `json:"crankLengthMm,omitempty" jsonschema:"Optional crank length in millimeters (bike only)."`
}

type DeleteEquipmentInput struct {
	AthleteID   int `json:"athleteId,omitempty" jsonschema:"Athlete ID. Optional — defaults to the signed-in athlete."`
	EquipmentID int `json:"equipmentId" jsonschema:"Equipment ID to permanently delete."`
}

type CreateCoachGroupInput struct {
	Name string `json:"name" jsonschema:"Name for the new athlete group."`
}

type RenameCoachGroupInput struct {
	GroupID int    `json:"groupId" jsonschema:"Coach group ID from get_coach_groups."`
	Name    string `json:"name" jsonschema:"New group name."`
}

type DeleteCoachGroupInput struct {
	GroupID int `json:"groupId" jsonschema:"Coach group ID to permanently delete (athletes are not deleted)."`
}

type MutateGroupAthletesInput struct {
	GroupID    int   `json:"groupId" jsonschema:"Coach group ID from get_coach_groups."`
	AthleteIDs []int `json:"athleteIds" jsonschema:"Athlete IDs to add or remove."`
}

type CreateLibraryInput struct {
	Name string `json:"name" jsonschema:"Name for the new workout library folder."`
}

type DeleteLibraryInput struct {
	LibraryID int `json:"libraryId" jsonschema:"Library ID to permanently delete along with all its templates."`
}

type CreateLibraryItemInput struct {
	LibraryID     int            `json:"libraryId" jsonschema:"Library ID from get_libraries."`
	Name          string         `json:"name" jsonschema:"Template name."`
	WorkoutTypeID int            `json:"workoutTypeId" jsonschema:"Sport ID (e.g. 1=Swim, 2=Bike, 3=Run; see get_workout_types)."`
	SubTypeID     int            `json:"subTypeId,omitempty" jsonschema:"Optional workout subtype ID."`
	DurationHours *float64       `json:"durationHours,omitempty" jsonschema:"Optional planned duration in decimal hours."`
	TSS           *float64       `json:"tss,omitempty" jsonschema:"Optional planned TSS."`
	Description   string         `json:"description,omitempty" jsonschema:"Optional description."`
	Structure     map[string]any `json:"structure,omitempty" jsonschema:"Optional native TrainingPeaks structured workout object."`
}

type UpdateLibraryItemInput struct {
	LibraryID     int            `json:"libraryId" jsonschema:"Library ID from get_libraries."`
	ItemID        int            `json:"itemId" jsonschema:"Library item ID."`
	Name          *string        `json:"name,omitempty" jsonschema:"Optional new template name."`
	DurationHours *float64       `json:"durationHours,omitempty" jsonschema:"Optional planned duration in decimal hours."`
	TSS           *float64       `json:"tss,omitempty" jsonschema:"Optional planned TSS."`
	Description   *string        `json:"description,omitempty" jsonschema:"Optional new description."`
	Structure     map[string]any `json:"structure,omitempty" jsonschema:"Optional replacement native structured workout object."`
	WorkoutTypeID *int           `json:"workoutTypeId,omitempty" jsonschema:"Optional sport ID (1=Swim, 2=Bike, 3=Run, etc.)."`
	SubTypeID     *int           `json:"subTypeId,omitempty" jsonschema:"Optional workout subtype ID."`
}

type ApplyTrainingPlanInput struct {
	AthleteID int    `json:"athleteId,omitempty" jsonschema:"Athlete ID. Optional — defaults to the signed-in athlete."`
	PlanID    int    `json:"planId" jsonschema:"Training plan ID from get_training_plans."`
	StartDate string `json:"startDate" jsonschema:"Start date on the athlete's calendar in YYYY-MM-DD format."`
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

	addWriteTool(r, "create_workout",
		"Create a new planned endurance workout on the calendar (sport, title, date, optional planned duration/distance/TSS, description, tags, feeling, RPE, and native structure). Repeating creates a duplicate.",
		false, false, func(ctx context.Context, in CreateWorkoutInput) (*WriteOutput, error) {
			athleteID, err := r.resolveAthleteID(ctx, in.AthleteID)
			if err != nil {
				return nil, err
			}
			payload, err := createWorkoutPayload(athleteID, in)
			if err != nil {
				return nil, err
			}
			return written(r.client.Workouts.Create(ctx, athleteID, payload))
		})

	addWriteTool(r, "update_workout",
		"Update fields of an existing workout (title, sport, date, planned duration/distance/TSS, description, tags, comments, feeling, RPE, visibility, or structure); omitted fields keep their existing values.",
		true, true, func(ctx context.Context, in UpdateWorkoutInput) (*WriteOutput, error) {
			athleteID, err := r.resolveAthleteID(ctx, in.AthleteID)
			if err != nil {
				return nil, err
			}
			return written(r.client.Workouts.Update(ctx, athleteID, in.WorkoutID, api.WorkoutChanges{
				Sport:           in.Sport,
				SubTypeID:       in.SubTypeID,
				Title:           in.Title,
				Description:     in.Description,
				Date:            in.Date,
				DurationMinutes: in.DurationMinutes,
				DistanceKm:      in.DistanceKm,
				TSSPlanned:      in.TSSPlanned,
				Tags:            in.Tags,
				AthleteComment:  in.AthleteComment,
				CoachComment:    in.CoachComment,
				Feeling:         in.Feeling,
				RPE:             in.RPE,
				IsHidden:        in.IsHidden,
				Structure:       in.Structure,
			}))
		})

	addWriteTool(r, "delete_workout",
		"Delete a workout from the calendar permanently. Cannot be undone.",
		true, true, func(ctx context.Context, in DeleteWorkoutInput) (*WriteOutput, error) {
			athleteID, err := r.resolveAthleteID(ctx, in.AthleteID)
			if err != nil {
				return nil, err
			}
			return written(nil, r.client.Workouts.Delete(ctx, athleteID, in.WorkoutID))
		})

	addWriteTool(r, "reorder_workouts",
		"Reorder workouts on a day by setting orderOnDay (0..N-1) in the given workoutIds order.",
		true, true, func(ctx context.Context, in ReorderWorkoutsInput) (*WriteOutput, error) {
			athleteID, err := r.resolveAthleteID(ctx, in.AthleteID)
			if err != nil {
				return nil, err
			}
			return written(nil, r.client.Workouts.Reorder(ctx, athleteID, in.WorkoutIDs))
		})

	addWriteTool(r, "create_strength_workout",
		"Create a structured strength (gym) workout on the athlete's calendar with blocks, exercises (IDs from search_strength_exercises), and sets. Repeating creates a duplicate.",
		false, false, func(ctx context.Context, in CreateStrengthWorkoutInput) (*api.StrengthWorkoutDetail, error) {
			athleteID, err := r.resolveAthleteID(ctx, in.AthleteID)
			if err != nil {
				return nil, err
			}
			return r.client.Strength.Create(ctx, athleteID, api.NewStrengthWorkout{
				Date:         in.Date,
				Title:        in.Title,
				Blocks:       in.Blocks,
				Instructions: in.Instructions,
			})
		})

	addWriteTool(r, "update_strength_workout",
		"Update an existing strength workout in place (replace or append blocks, change title/instructions, or mark sets complete) while preserving device-synced training load and FIT files.",
		true, true, func(ctx context.Context, in UpdateStrengthWorkoutInput) (*api.StrengthWorkoutDetail, error) {
			return r.client.Strength.Update(ctx, in.WorkoutID, api.StrengthWorkoutChanges{
				Blocks:       in.Blocks,
				Title:        in.Title,
				Instructions: in.Instructions,
				Mode:         in.Mode,
				MarkComplete: in.MarkComplete,
			})
		})

	addWriteTool(r, "delete_strength_workout",
		"Delete a strength workout permanently. Cannot be undone.",
		true, true, func(ctx context.Context, in DeleteStrengthWorkoutInput) (*WriteOutput, error) {
			return written(nil, r.client.Strength.Delete(ctx, in.WorkoutID))
		})

	addWriteTool(r, "update_ftp",
		"Update the athlete's Functional Threshold Power (FTP) and recalculate or rescale the matching power-zone set.",
		true, true, func(ctx context.Context, in UpdateFTPInput) (*api.ZoneUpdateResult, error) {
			athleteID, err := r.resolveAthleteID(ctx, in.AthleteID)
			if err != nil {
				return nil, err
			}
			return r.client.Settings.UpdateFTP(ctx, athleteID, in.FTP, in.WorkoutType)
		})

	addWriteTool(r, "update_hr_zones",
		"Update heart-rate threshold (LTHR), max HR, or resting HR anchors for a sport and recalculate or rescale the matching HR zone set.",
		true, true, func(ctx context.Context, in UpdateHRZonesInput) (*api.ZoneUpdateResult, error) {
			athleteID, err := r.resolveAthleteID(ctx, in.AthleteID)
			if err != nil {
				return nil, err
			}
			return r.client.Settings.UpdateHRZones(ctx, athleteID, api.HRZoneChanges{
				ThresholdHR: in.ThresholdHR,
				MaxHR:       in.MaxHR,
				RestingHR:   in.RestingHR,
				WorkoutType: in.WorkoutType,
			})
		})

	addWriteTool(r, "update_speed_zones",
		"Update run and/or swim threshold pace and recalculate or rescale the matching speed/pace zone sets.",
		true, true, func(ctx context.Context, in UpdateSpeedZonesInput) (*api.SpeedZonesUpdateResult, error) {
			athleteID, err := r.resolveAthleteID(ctx, in.AthleteID)
			if err != nil {
				return nil, err
			}
			return r.client.Settings.UpdateSpeedZones(ctx, athleteID, in.RunThresholdPace, in.SwimThresholdPace)
		})

	addWriteTool(r, "create_zones",
		"Create a new per-sport zone set (power, heartrate, or speed) using TrainingPeaks' zone calculator for a calculationMethod from get_zone_methods.",
		false, false, func(ctx context.Context, in CreateZonesInput) (*api.ZoneUpdateResult, error) {
			athleteID, err := r.resolveAthleteID(ctx, in.AthleteID)
			if err != nil {
				return nil, err
			}
			return r.client.Settings.CreateZones(ctx, athleteID, api.NewZoneSet{
				Metric:            in.Metric,
				WorkoutType:       in.WorkoutType,
				CalculationMethod: in.CalculationMethod,
				Threshold:         in.Threshold,
				Pace:              in.Pace,
				MaxHR:             in.MaxHR,
				RestingHR:         in.RestingHR,
				Distance:          in.Distance,
			})
		})

	addWriteTool(r, "create_event",
		"Create a race or goal event on the calendar. Repeating creates a duplicate.",
		false, false, func(ctx context.Context, in CreateEventInput) (*WriteOutput, error) {
			athleteID, err := r.resolveAthleteID(ctx, in.AthleteID)
			if err != nil {
				return nil, err
			}
			return written(r.client.Events.Create(ctx, athleteID, api.NewEvent{
				Name:        in.Name,
				Date:        in.Date,
				EventType:   in.EventType,
				Priority:    in.Priority,
				DistanceKm:  in.DistanceKm,
				CTLTarget:   in.CTLTarget,
				Description: in.Description,
			}))
		})

	addWriteTool(r, "update_event",
		"Update an existing race or goal event (name, date, type, priority, distance, CTL target, description, or linked workout IDs); omitted fields keep their existing values.",
		true, true, func(ctx context.Context, in UpdateEventInput) (*WriteOutput, error) {
			athleteID, err := r.resolveAthleteID(ctx, in.AthleteID)
			if err != nil {
				return nil, err
			}
			return written(r.client.Events.Update(ctx, athleteID, in.EventID, api.EventChanges{
				Name:        in.Name,
				Date:        in.Date,
				EventType:   in.EventType,
				Priority:    in.Priority,
				DistanceKm:  in.DistanceKm,
				CTLTarget:   in.CTLTarget,
				Description: in.Description,
				WorkoutIDs:  in.WorkoutIDs,
			}))
		})

	addWriteTool(r, "delete_event",
		"Delete a race or goal event permanently. Cannot be undone.",
		true, true, func(ctx context.Context, in DeleteEventInput) (*WriteOutput, error) {
			athleteID, err := r.resolveAthleteID(ctx, in.AthleteID)
			if err != nil {
				return nil, err
			}
			return written(nil, r.client.Events.Delete(ctx, athleteID, in.EventID))
		})

	addWriteTool(r, "delete_calendar_note",
		"Delete a calendar note permanently. Cannot be undone.",
		true, true, func(ctx context.Context, in DeleteCalendarNoteInput) (*WriteOutput, error) {
			athleteID, err := r.resolveAthleteID(ctx, in.AthleteID)
			if err != nil {
				return nil, err
			}
			return written(nil, r.client.Calendar.DeleteNote(ctx, athleteID, in.NoteID))
		})

	addWriteTool(r, "create_equipment",
		"Add a bike or running shoe to the athlete's equipment list. Repeating creates a duplicate.",
		false, false, func(ctx context.Context, in CreateEquipmentInput) (*WriteOutput, error) {
			athleteID, err := r.resolveAthleteID(ctx, in.AthleteID)
			if err != nil {
				return nil, err
			}
			return written(r.client.Equipment.Create(ctx, athleteID, api.NewEquipment{
				Name:               in.Name,
				Type:               in.Type,
				Brand:              in.Brand,
				Model:              in.Model,
				Notes:              in.Notes,
				DateOfPurchase:     in.DateOfPurchase,
				StartingDistanceKm: in.StartingDistanceKm,
				MaxDistanceKm:      in.MaxDistanceKm,
				IsDefault:          in.IsDefault,
				Wheels:             in.Wheels,
				CrankLengthMm:      in.CrankLengthMm,
			}))
		})

	addWriteTool(r, "update_equipment",
		"Update or retire an existing bike or shoe; omitted fields keep their existing values.",
		true, true, func(ctx context.Context, in UpdateEquipmentInput) (*WriteOutput, error) {
			athleteID, err := r.resolveAthleteID(ctx, in.AthleteID)
			if err != nil {
				return nil, err
			}
			return written(r.client.Equipment.Update(ctx, athleteID, in.EquipmentID, api.EquipmentChanges{
				Name:          in.Name,
				Brand:         in.Brand,
				Model:         in.Model,
				Notes:         in.Notes,
				Retired:       in.Retired,
				IsDefault:     in.IsDefault,
				MaxDistanceKm: in.MaxDistanceKm,
				Wheels:        in.Wheels,
				CrankLengthMm: in.CrankLengthMm,
			}))
		})

	addWriteTool(r, "delete_equipment",
		"Delete an equipment item permanently. Cannot be undone.",
		true, true, func(ctx context.Context, in DeleteEquipmentInput) (*WriteOutput, error) {
			athleteID, err := r.resolveAthleteID(ctx, in.AthleteID)
			if err != nil {
				return nil, err
			}
			return written(nil, r.client.Equipment.Delete(ctx, athleteID, in.EquipmentID))
		})

	addWriteTool(r, "create_coach_group",
		"Coach accounts only. Create a new athlete group (tag). Repeating creates a duplicate.",
		false, false, func(ctx context.Context, in CreateCoachGroupInput) (*WriteOutput, error) {
			return written(r.client.Groups.CreateGroup(ctx, in.Name))
		})

	addWriteTool(r, "rename_coach_group",
		"Coach accounts only. Rename a non-default athlete group.",
		true, true, func(ctx context.Context, in RenameCoachGroupInput) (*WriteOutput, error) {
			return written(r.client.Groups.RenameGroup(ctx, in.GroupID, in.Name))
		})

	addWriteTool(r, "delete_coach_group",
		"Coach accounts only. Delete a non-default athlete group permanently (athletes themselves are not deleted).",
		true, true, func(ctx context.Context, in DeleteCoachGroupInput) (*WriteOutput, error) {
			return written(nil, r.client.Groups.DeleteGroup(ctx, in.GroupID))
		})

	addWriteTool(r, "add_athletes_to_group",
		"Coach accounts only. Add one or more athletes to a non-default athlete group.",
		false, true, func(ctx context.Context, in MutateGroupAthletesInput) (*api.GroupMembershipResult, error) {
			return r.client.Groups.AddAthletesToGroup(ctx, in.GroupID, in.AthleteIDs)
		})

	addWriteTool(r, "remove_athletes_from_group",
		"Coach accounts only. Remove one or more athletes from a non-default athlete group.",
		true, true, func(ctx context.Context, in MutateGroupAthletesInput) (*api.GroupMembershipResult, error) {
			return r.client.Groups.RemoveAthletesFromGroup(ctx, in.GroupID, in.AthleteIDs)
		})

	addWriteTool(r, "create_library",
		"Create a new workout library folder. Repeating creates a duplicate.",
		false, false, func(ctx context.Context, in CreateLibraryInput) (*WriteOutput, error) {
			return written(r.client.Library.CreateLibrary(ctx, in.Name))
		})

	addWriteTool(r, "delete_library",
		"Delete a workout library folder and all its templates permanently. Cannot be undone.",
		true, true, func(ctx context.Context, in DeleteLibraryInput) (*WriteOutput, error) {
			return written(nil, r.client.Library.DeleteLibrary(ctx, in.LibraryID))
		})

	addWriteTool(r, "create_library_item",
		"Save a workout template to a workout library folder. Repeating creates a duplicate.",
		false, false, func(ctx context.Context, in CreateLibraryItemInput) (*WriteOutput, error) {
			return written(r.client.Library.CreateLibraryItem(ctx, in.LibraryID, api.NewLibraryItem{
				Name:          in.Name,
				WorkoutTypeID: in.WorkoutTypeID,
				SubTypeID:     in.SubTypeID,
				DurationHours: in.DurationHours,
				TSS:           in.TSS,
				Description:   in.Description,
				Structure:     in.Structure,
			}))
		})

	addWriteTool(r, "update_library_item",
		"Update an existing workout template in a library; omitted fields keep their existing values.",
		true, true, func(ctx context.Context, in UpdateLibraryItemInput) (*WriteOutput, error) {
			return written(r.client.Library.UpdateLibraryItem(ctx, in.LibraryID, in.ItemID, api.LibraryItemChanges{
				Name:          in.Name,
				DurationHours: in.DurationHours,
				TSS:           in.TSS,
				Description:   in.Description,
				Structure:     in.Structure,
				WorkoutTypeID: in.WorkoutTypeID,
				SubTypeID:     in.SubTypeID,
			}))
		})

	addWriteTool(r, "apply_training_plan",
		"Apply a training plan to the athlete's calendar starting on startDate by copying each plan workout (preserving structure, description, and planned targets; period markers are skipped). Repeating creates duplicate workouts.",
		false, false, func(ctx context.Context, in ApplyTrainingPlanInput) (*api.ApplyPlanResult, error) {
			athleteID, err := r.resolveAthleteID(ctx, in.AthleteID)
			if err != nil {
				return nil, err
			}
			return r.client.Plans.Apply(ctx, athleteID, in.PlanID, in.StartDate)
		})
}

// createWorkoutPayload builds a planned-workout payload from CreateWorkoutInput.
func createWorkoutPayload(athleteID int, in CreateWorkoutInput) (map[string]any, error) {
	title := strings.TrimSpace(in.Title)
	if title == "" {
		return nil, fmt.Errorf("title must not be empty")
	}
	sportID, ok := api.SportTypeID(in.Sport)
	if !ok {
		return nil, fmt.Errorf("unknown sport %q", in.Sport)
	}
	rawDate := strings.TrimSpace(in.Date)
	var workoutDay, startTimePlanned string
	if _, err := time.Parse(time.DateOnly, rawDate); err == nil {
		workoutDay = rawDate + "T00:00:00"
	} else if t, err := time.Parse("2006-01-02T15:04:05", rawDate); err == nil {
		workoutDay = t.Format(time.DateOnly) + "T00:00:00"
		startTimePlanned = t.Format("2006-01-02T15:04:05")
	} else {
		return nil, fmt.Errorf("invalid date %q: must be YYYY-MM-DD or YYYY-MM-DDTHH:MM:SS", in.Date)
	}

	isHidden := false
	if in.IsHidden != nil {
		isHidden = *in.IsHidden
	}
	payload := map[string]any{
		"athleteId":           athleteID,
		"workoutDay":          workoutDay,
		"workoutTypeFamilyId": sportID,
		"workoutTypeValueId":  sportID,
		"title":               title,
		"isHidden":            isHidden,
	}
	if startTimePlanned != "" {
		payload["startTimePlanned"] = startTimePlanned
	}
	setIfPresent(payload, "workoutSubTypeId", in.SubTypeID)
	if in.DurationMinutes != nil {
		payload["totalTimePlanned"] = *in.DurationMinutes / 60.0
	}
	if in.Description != "" {
		payload["description"] = in.Description
	}
	if in.DistanceKm != nil {
		payload["distancePlanned"] = *in.DistanceKm * 1000.0
	}
	setIfPresent(payload, "tssPlanned", in.TSSPlanned)
	if in.Tags != "" {
		payload["userTags"] = in.Tags
	}
	setIfPresent(payload, "feeling", in.Feeling)
	setIfPresent(payload, "rpe", in.RPE)
	if len(in.Structure) > 0 {
		encoded, err := json.Marshal(in.Structure)
		if err != nil {
			return nil, fmt.Errorf("encode structure: %w", err)
		}
		payload["structure"] = string(encoded)
	}
	return payload, nil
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
