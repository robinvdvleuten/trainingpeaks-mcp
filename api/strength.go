package api

import (
	"context"
	"fmt"
	"time"
)

const strengthExercisesCacheTTL = 30 * time.Minute

// StrengthService handles TrainingPeaks Strength feature operations.
// Strength workouts (blocks, prescriptions, sets) live on the rx/activity
// API at api.peakswaresb.com, separate from the /fitness/v6 workout API.
type StrengthService struct {
	client *httpClient
}

// List retrieves strength workouts within a date range. The strength
// calendar is keyed by the athlete's own user ID, so athleteID doubles
// as the calendar ID.
// GET /rx/activity/v1/workouts/calendar/{athleteId}/{startDate}/{endDate}
func (s *StrengthService) List(ctx context.Context, athleteID int, startDate, endDate string) ([]StrengthWorkoutSummary, error) {
	if err := validateAthleteID(athleteID); err != nil {
		return nil, err
	}
	if err := validateDateRange(startDate, endDate); err != nil {
		return nil, err
	}
	var workouts []StrengthWorkoutSummary
	endpoint := fmt.Sprintf("/rx/activity/v1/workouts/calendar/%d/%s/%s", athleteID, startDate, endDate)
	if err := s.client.doPeaksware(ctx, "GET", endpoint, nil, &workouts); err != nil {
		return nil, err
	}

	return workouts, nil
}

// Get retrieves a single strength workout with its full structure of
// blocks, prescriptions, and sets.
// GET /rx/activity/v1/workouts/{workoutId}
func (s *StrengthService) Get(ctx context.Context, workoutID int) (*StrengthWorkoutDetail, error) {
	var envelope struct {
		Data StrengthWorkoutDetail `json:"data"`
	}
	endpoint := fmt.Sprintf("/rx/activity/v1/workouts/%d", workoutID)
	if err := s.client.doPeaksware(ctx, "GET", endpoint, nil, &envelope); err != nil {
		return nil, err
	}

	return &envelope.Data, nil
}

// GetSummary retrieves a strength workout's completion summary: block,
// prescription and set totals, compliance, RPE and feel.
// GET /rx/activity/v1/workouts/{workoutId}/summary
func (s *StrengthService) GetSummary(ctx context.Context, workoutID int) (*StrengthWorkoutSummary, error) {
	var envelope struct {
		Data StrengthWorkoutSummary `json:"data"`
	}
	endpoint := fmt.Sprintf("/rx/activity/v1/workouts/%d/summary", workoutID)
	if err := s.client.doPeaksware(ctx, "GET", endpoint, nil, &envelope); err != nil {
		return nil, err
	}

	return &envelope.Data, nil
}

// ListLibraryItems retrieves the strength workout templates in a workout
// library. Libraries come from LibraryService.GetLibraries; one without
// strength templates returns an empty list.
// GET /rx/activity/v1/libraryContent/workoutLibrary/{libraryId}
func (s *StrengthService) ListLibraryItems(ctx context.Context, libraryID int) ([]StrengthLibraryItem, error) {
	var items []StrengthLibraryItem
	endpoint := fmt.Sprintf("/rx/activity/v1/libraryContent/workoutLibrary/%d", libraryID)
	if err := s.client.doPeaksware(ctx, "GET", endpoint, nil, &items); err != nil {
		return nil, err
	}
	return items, nil
}

// ListExercises retrieves the exercise library of the strength workout
// builder: TrainingPeaks' own exercises plus any the user created. Cached for
// 30 minutes.
// GET /rx/activity/v1/libraryContent
func (s *StrengthService) ListExercises(ctx context.Context) ([]StrengthLibraryExercise, error) {
	var envelope struct {
		Data struct {
			Exercises []StrengthLibraryExercise `json:"exercises"`
		} `json:"data"`
	}
	if err := s.client.getPeakswareCached(ctx, "/rx/activity/v1/libraryContent", strengthExercisesCacheTTL, &envelope); err != nil {
		return nil, err
	}
	return envelope.Data.Exercises, nil
}

// ScheduleLibraryItem puts a strength workout template on the athlete's
// calendar and returns the created workout. Each call creates a new workout.
// POST /rx/activity/v1/libraryContent/workoutLibrary/applyToCalendar
func (s *StrengthService) ScheduleLibraryItem(ctx context.Context, athleteID, itemID int, date string, orderOnDay int) (*StrengthWorkoutDetail, error) {
	if err := validateAthleteID(athleteID); err != nil {
		return nil, err
	}
	if err := validateDateRange(date, date); err != nil {
		return nil, err
	}
	if orderOnDay < 1 {
		orderOnDay = 1
	}
	body := map[string]any{
		// The strength calendar is keyed by the athlete's own ID.
		"calendarId":           athleteID,
		"workoutLibraryItemId": itemID,
		"prescribedDate":       date,
		"prescribedStartTime":  nil,
		"orderOnDay":           orderOnDay,
	}
	var envelope struct {
		Data StrengthWorkoutDetail `json:"data"`
	}
	endpoint := "/rx/activity/v1/libraryContent/workoutLibrary/applyToCalendar"
	if err := s.client.doPeaksware(ctx, "POST", endpoint, body, &envelope); err != nil {
		return nil, err
	}
	return &envelope.Data, nil
}

// StrengthLibraryExercise is one entry in the strength builder's exercise library.
// It has no video or parameters; those come with the exercise inside a
// strength workout.
type StrengthLibraryExercise struct {
	ID                string                     `json:"exerciseId"`
	Title             string                     `json:"title"`
	SearchText        string                     `json:"searchText"`
	SearchAttributes  StrengthExerciseAttributes `json:"searchAttributes"`
	IsGarminSupported bool                       `json:"isGarminSupported"`
	CanEdit           bool                       `json:"canEdit"`
}

// StrengthExerciseAttributes holds an exercise's alternate titles and the
// muscle groups it works.
type StrengthExerciseAttributes struct {
	AlternateTitles       []string `json:"alternateTitles"`
	PrimaryMuscleGroups   []string `json:"primaryMuscleGroups"`
	SecondaryMuscleGroups []string `json:"secondaryMuscleGroups"`
}

// StrengthLibraryItem is a strength workout template in a workout library.
// Workout holds the template's blocks, prescriptions and sets; its date and
// calendar fields are empty until the template is scheduled.
type StrengthLibraryItem struct {
	ID                     string                `json:"id"`
	LibraryID              int                   `json:"libraryId"`
	Title                  string                `json:"title"`
	WorkoutLibraryItemType string                `json:"workoutLibraryItemType"`
	Workout                StrengthWorkoutDetail `json:"workout"`
}

// StrengthWorkoutSummary represents a strength workout as returned by the
// rx/activity calendar listing and the per-workout summary endpoint. IDs in
// the rx API are strings.
type StrengthWorkoutSummary struct {
	ID                             string                    `json:"id"`
	CalendarID                     int                       `json:"calendarId"`
	Title                          *string                   `json:"title,omitempty"`
	Instructions                   *string                   `json:"instructions,omitempty"`
	WorkoutType                    string                    `json:"workoutType"`
	WorkoutSubTypeID               *int                      `json:"workoutSubTypeId,omitempty"`
	PrescribedDate                 string                    `json:"prescribedDate"`
	PrescribedStartTime            *string                   `json:"prescribedStartTime,omitempty"`
	StartDateTime                  *string                   `json:"startDateTime,omitempty"`
	CompletedDateTime              *string                   `json:"completedDateTime,omitempty"`
	PrescribedDurationInSeconds    *float64                  `json:"prescribedDurationInSeconds,omitempty"`
	ExecutedDurationInSeconds      *float64                  `json:"executedDurationInSeconds,omitempty"`
	CompliancePercent              *float64                  `json:"compliancePercent,omitempty"`
	ComplianceState                string                    `json:"complianceState"`
	StructureCompliancePercent     *float64                  `json:"structureCompliancePercent,omitempty"`
	DurationCompliancePercent      *float64                  `json:"durationCompliancePercent,omitempty"`
	TSSCompliancePercent           *float64                  `json:"tssCompliancePercent,omitempty"`
	RPE                            *float64                  `json:"rpe,omitempty"`
	Feel                           *float64                  `json:"feel,omitempty"`
	TotalBlocks                    int                       `json:"totalBlocks"`
	CompletedBlocks                int                       `json:"completedBlocks"`
	TotalPrescriptions             int                       `json:"totalPrescriptions"`
	CompletedPrescriptions         int                       `json:"completedPrescriptions"`
	TotalSets                      int                       `json:"totalSets"`
	CompletedSets                  int                       `json:"completedSets"`
	SequenceSummary                []StrengthSequenceSummary `json:"sequenceSummary,omitempty"`
	PrescribedTSS                  *float64                  `json:"prescribedTss,omitempty"`
	PrescribedIntensityFactor      *float64                  `json:"prescribedIntensityFactor,omitempty"`
	CompletedTSS                   *float64                  `json:"completedTss,omitempty"`
	CompletedTSSSource             *string                   `json:"completedTssSource,omitempty"`
	CompletedIntensityFactor       *float64                  `json:"completedIntensityFactor,omitempty"`
	OrderOnDay                     *int                      `json:"orderOnDay,omitempty"`
	IsLocked                       bool                      `json:"isLocked"`
	IsHidden                       bool                      `json:"isHidden"`
	TotalComments                  int                       `json:"totalComments"`
	UnreadCommentCount             int                       `json:"unreadCommentCount"`
	HasPrivateWorkoutNoteForCaller bool                      `json:"hasPrivateWorkoutNoteForCaller"`
	LastUpdatedAt                  *string                   `json:"lastUpdatedAt,omitempty"`
	// Only the summary endpoint returns these; nil in calendar listings.
	EligibleForUnpair *bool `json:"eligibleForUnpair,omitempty"`
	HasFileData       *bool `json:"hasFileData,omitempty"`
	HasPrescribedData *bool `json:"hasPrescribedData,omitempty"`
}

// StrengthSequenceSummary summarizes compliance per exercise sequence
// (e.g. "B1" Deadlift) in a strength workout listing.
type StrengthSequenceSummary struct {
	SequenceOrder     string   `json:"sequenceOrder"`
	Title             string   `json:"title"`
	CompliancePercent *float64 `json:"compliancePercent,omitempty"`
	ComplianceState   string   `json:"complianceState"`
}

// StrengthWorkoutDetail represents a single strength workout with its full
// structure of blocks, prescriptions, and sets.
type StrengthWorkoutDetail struct {
	ID                          string           `json:"id"`
	CalendarID                  int              `json:"calendarId"`
	Title                       *string          `json:"title,omitempty"`
	Instructions                *string          `json:"instructions,omitempty"`
	WorkoutType                 string           `json:"workoutType"`
	WorkoutSubTypeID            *int             `json:"workoutSubTypeId,omitempty"`
	PrescribedDate              string           `json:"prescribedDate"`
	PrescribedStartTime         *string          `json:"prescribedStartTime,omitempty"`
	StartDateTime               *string          `json:"startDateTime,omitempty"`
	CompletedDateTime           *string          `json:"completedDateTime,omitempty"`
	PrescribedDurationInSeconds *float64         `json:"prescribedDurationInSeconds,omitempty"`
	ExecutedDurationInSeconds   *float64         `json:"executedDurationInSeconds,omitempty"`
	CompliancePercent           *float64         `json:"compliancePercent,omitempty"`
	ComplianceState             string           `json:"complianceState"`
	StructureCompliancePercent  *float64         `json:"structureCompliancePercent,omitempty"`
	DurationCompliancePercent   *float64         `json:"durationCompliancePercent,omitempty"`
	TSSCompliancePercent        *float64         `json:"tssCompliancePercent,omitempty"`
	RPE                         *float64         `json:"rpe,omitempty"`
	Feel                        *float64         `json:"feel,omitempty"`
	Blocks                      []StrengthBlock  `json:"blocks,omitempty"`
	Snapshot                    StrengthSnapshot `json:"snapshot"`
	CompletionSource            *string          `json:"completionSource,omitempty"`
	OrderOnDay                  *int             `json:"orderOnDay,omitempty"`
	IsLocked                    bool             `json:"isLocked"`
	IsHidden                    bool             `json:"isHidden"`
	LastUpdatedAt               *string          `json:"lastUpdatedAt,omitempty"`
}

// StrengthSnapshot totals block/prescription/set completion for a workout.
type StrengthSnapshot struct {
	TotalBlocks            int `json:"totalBlocks"`
	CompletedBlocks        int `json:"completedBlocks"`
	TotalPrescriptions     int `json:"totalPrescriptions"`
	CompletedPrescriptions int `json:"completedPrescriptions"`
	TotalSets              int `json:"totalSets"`
	CompletedSets          int `json:"completedSets"`
}

// StrengthBlock is a section of a strength workout (e.g. warm up, main set).
type StrengthBlock struct {
	ID                string                 `json:"id"`
	Title             string                 `json:"title"`
	BlockType         string                 `json:"blockType"`
	CoachNotes        *string                `json:"coachNotes,omitempty"`
	IsComplete        bool                   `json:"isComplete"`
	CompliancePercent *float64               `json:"compliancePercent,omitempty"`
	ComplianceState   string                 `json:"complianceState"`
	Prescriptions     []StrengthPrescription `json:"prescriptions,omitempty"`
}

// StrengthPrescription is one exercise within a block, with its sets.
type StrengthPrescription struct {
	ID                 string              `json:"id"`
	Exercise           StrengthExercise    `json:"exercise"`
	Parameters         []StrengthParameter `json:"parameters,omitempty"`
	Sets               []StrengthSet       `json:"sets,omitempty"`
	SetSummaryTemplate *string             `json:"setSummaryTemplate,omitempty"`
	CoachNotes         *string             `json:"coachNotes,omitempty"`
	CompliancePercent  *float64            `json:"compliancePercent,omitempty"`
	ComplianceState    string              `json:"complianceState"`
}

// StrengthExercise describes the exercise being prescribed. The exercise's
// own parameter definitions duplicate the prescription-level ones, so they
// are omitted here.
type StrengthExercise struct {
	ID           string  `json:"id"`
	Title        string  `json:"title"`
	VideoURL     *string `json:"videoUrl,omitempty"`
	Instructions *string `json:"instructions,omitempty"`
}

// StrengthParameter defines a tracked parameter (e.g. Reps, WeightLb) and
// its unit, used to interpret set parameter values.
type StrengthParameter struct {
	ID        string       `json:"id"`
	Parameter string       `json:"parameter"`
	Title     string       `json:"title"`
	Category  string       `json:"category"`
	Unit      StrengthUnit `json:"unit"`
}

// StrengthUnit is the unit of a strength parameter.
type StrengthUnit struct {
	Title        string `json:"title"`
	Abbreviation string `json:"abbreviation"`
	Unit         string `json:"unit"`
}

// StrengthSet is a single set with prescribed and executed values per
// parameter (e.g. Reps 12 prescribed / 12 executed, WeightLb 70 executed).
type StrengthSet struct {
	ID              string                   `json:"id"`
	IsComplete      bool                     `json:"isComplete"`
	SetOrigin       string                   `json:"setOrigin"`
	ParameterValues []StrengthParameterValue `json:"parameterValues,omitempty"`
}

// StrengthParameterValue holds one parameter's prescribed and executed
// values for a set. Values are strings in the rx API.
type StrengthParameterValue struct {
	ID              string  `json:"id"`
	Parameter       string  `json:"parameter"`
	InputFormat     string  `json:"inputFormat"`
	PrescribedValue *string `json:"prescribedValue,omitempty"`
	ExecutedValue   *string `json:"executedValue,omitempty"`
}
