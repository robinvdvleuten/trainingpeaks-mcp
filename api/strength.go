package api

import (
	"context"
	"crypto/rand"
	"fmt"
	"maps"
	"slices"
	"strings"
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

// StrengthBlockInput describes a block when creating or updating a strength workout.
type StrengthBlockInput struct {
	Type      string                  `json:"type,omitempty" jsonschema:"Block type: WarmUp, SingleExercise (default), Superset, Circuit, or CoolDown."`
	Title     string                  `json:"title,omitempty" jsonschema:"Optional block title."`
	Notes     string                  `json:"notes,omitempty" jsonschema:"Optional coach notes for the block."`
	Exercises []StrengthExerciseInput `json:"exercises" jsonschema:"Ordered exercises in this block."`
}

// StrengthExerciseInput describes one exercise and its sets in a strength block.
type StrengthExerciseInput struct {
	ID    string           `json:"id" jsonschema:"Exercise ID from search_strength_exercises."`
	Notes string           `json:"notes,omitempty" jsonschema:"Optional coach notes for this exercise."`
	Sets  []map[string]any `json:"sets" jsonschema:"Ordered sets; each set maps parameter name (e.g. Reps, WeightKg, WeightLb, Duration, RPE) to value."`
}

// NewStrengthWorkout holds fields for creating a structured strength workout.
type NewStrengthWorkout struct {
	Date         string
	Title        string
	Blocks       []StrengthBlockInput
	Instructions string
}

// StrengthWorkoutChanges holds fields for updating an existing strength workout.
type StrengthWorkoutChanges struct {
	Blocks       []StrengthBlockInput
	Title        *string
	Instructions *string
	Mode         string // "replace" (default) or "append"
	MarkComplete bool
}

var (
	strengthIntegerParams = map[string]bool{
		"Reps": true, "RepsPerSide": true, "Cals": true,
	}
	strengthKnownParams = map[string]bool{
		"Reps": true, "RepsPerSide": true, "Cals": true,
		"WeightKg": true, "WeightLb": true, "WeightPerSideKg": true, "WeightPerSideLb": true,
		"WeightPercentage": true, "Duration": true, "DistanceMeters": true, "DistanceKm": true,
		"DistanceFt": true, "DistanceYd": true, "DistanceMiles": true, "HeightCm": true,
		"HeightM": true, "HeightIn": true, "HeightFt": true, "RPE": true, "Watts": true,
		"VelocityMetersPerSec": true,
	}
	strengthBlockTypes = map[string]bool{
		"WarmUp": true, "SingleExercise": true, "Superset": true, "Circuit": true, "CoolDown": true,
	}
	strengthEqualSetBlocks = map[string]bool{
		"Superset": true, "Circuit": true,
	}
)

func strengthInputFormat(param string) string {
	if strengthIntegerParams[param] {
		return "Integer"
	}
	return "Decimal"
}

func newUUID() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

func (s *StrengthService) exerciseIndex(ctx context.Context) (map[string]string, error) {
	exercises, err := s.ListExercises(ctx)
	if err != nil {
		return nil, err
	}
	index := make(map[string]string, len(exercises))
	for _, ex := range exercises {
		index[ex.ID] = ex.Title
	}
	return index, nil
}

func validateStrengthBlocks(blocks []StrengthBlockInput, catalogue map[string]string) error {
	if len(blocks) == 0 {
		return fmt.Errorf("api: at least one block with one exercise is required")
	}
	for bi, b := range blocks {
		btype := b.Type
		if btype == "" {
			btype = "SingleExercise"
		}
		if !strengthBlockTypes[btype] {
			return fmt.Errorf("api: block[%d].type %q is invalid", bi, btype)
		}
		if len(b.Exercises) == 0 {
			return fmt.Errorf("api: block[%d] (%s) has no exercises", bi, btype)
		}
		expectedSets := -1
		for ei, ex := range b.Exercises {
			eid := strings.TrimSpace(ex.ID)
			if _, ok := catalogue[eid]; !ok {
				return fmt.Errorf("api: block[%d].exercises[%d] id %q not in exercise library", bi, ei, eid)
			}
			if len(ex.Sets) == 0 {
				return fmt.Errorf("api: block[%d].exercises[%d] has no sets", bi, ei)
			}
			if strengthEqualSetBlocks[btype] {
				if expectedSets == -1 {
					expectedSets = len(ex.Sets)
				} else if len(ex.Sets) != expectedSets {
					return fmt.Errorf("api: block[%d] (%s) requires equal set counts across exercises", bi, btype)
				}
			}
			for si, set := range ex.Sets {
				if len(set) == 0 {
					return fmt.Errorf("api: block[%d].exercises[%d].sets[%d] must not be empty", bi, ei, si)
				}
				for p := range set {
					if !strengthKnownParams[p] {
						return fmt.Errorf("api: block[%d].exercises[%d].sets[%d] unknown parameter %q", bi, ei, si, p)
					}
				}
			}
		}
	}
	return nil
}

func buildStrengthBlocks(blocks []StrengthBlockInput, catalogue map[string]string) ([]any, int) {
	out := make([]any, 0, len(blocks))
	totalSets := 0
	for _, b := range blocks {
		btype := b.Type
		if btype == "" {
			btype = "SingleExercise"
		}
		prescs := make([]any, 0, len(b.Exercises))
		for _, ex := range b.Exercises {
			eid := strings.TrimSpace(ex.ID)
			title := catalogue[eid]
			seen := make(map[string]bool)
			var cols []string
			setsOut := make([]any, 0, len(ex.Sets))
			for _, set := range ex.Sets {
				keys := slices.Sorted(maps.Keys(set))
				vals := make([]any, 0, len(keys))
				for _, p := range keys {
					if !seen[p] {
						seen[p] = true
						cols = append(cols, p)
					}
					vals = append(vals, map[string]any{
						"id":              newUUID(),
						"parameter":       p,
						"prescribedValue": fmt.Sprint(set[p]),
						"executedValue":   nil,
						"inputFormat":     strengthInputFormat(p),
					})
				}
				setsOut = append(setsOut, map[string]any{
					"id":              newUUID(),
					"parameterValues": vals,
				})
			}
			totalSets += len(setsOut)
			paramsOut := make([]any, 0, len(cols))
			for _, p := range cols {
				paramsOut = append(paramsOut, map[string]any{
					"parameter":   p,
					"inputFormat": strengthInputFormat(p),
				})
			}
			var notes any
			if ex.Notes != "" {
				notes = ex.Notes
			}
			prescs = append(prescs, map[string]any{
				"id":                 newUUID(),
				"exercise":           map[string]any{"id": eid, "title": title, "parameters": []any{}},
				"parameters":         paramsOut,
				"sets":               setsOut,
				"coachNotes":         notes,
				"setSummaryTemplate": nil,
			})
		}
		var bTitle, bNotes any
		if b.Title != "" {
			bTitle = b.Title
		}
		if b.Notes != "" {
			bNotes = b.Notes
		}
		out = append(out, map[string]any{
			"id":            newUUID(),
			"blockType":     btype,
			"title":         bTitle,
			"coachNotes":    bNotes,
			"prescriptions": prescs,
		})
	}
	return out, totalSets
}

func recountStrengthSnapshot(blocks []any) map[string]int {
	var totalSets, completedSets, totalPres, completedPres, completedBlocks int
	for _, rawB := range blocks {
		b, ok := rawB.(map[string]any)
		if !ok {
			continue
		}
		prescs, _ := b["prescriptions"].([]any)
		totalPres += len(prescs)
		var blockSets, blockDone int
		for _, rawP := range prescs {
			p, ok := rawP.(map[string]any)
			if !ok {
				continue
			}
			sets, _ := p["sets"].([]any)
			done := 0
			for _, rawS := range sets {
				s, ok := rawS.(map[string]any)
				if ok {
					if c, _ := s["isComplete"].(bool); c {
						done++
					}
				}
			}
			totalSets += len(sets)
			completedSets += done
			blockSets += len(sets)
			blockDone += done
			if len(sets) > 0 && done == len(sets) {
				completedPres++
			}
		}
		if blockSets > 0 && blockDone == blockSets {
			completedBlocks++
		}
	}
	return map[string]int{
		"totalBlocks":            len(blocks),
		"completedBlocks":        completedBlocks,
		"totalSets":              totalSets,
		"completedSets":          completedSets,
		"totalPrescriptions":     totalPres,
		"completedPrescriptions": completedPres,
	}
}

func markStrengthBlocksComplete(blocks []any) {
	for _, rawB := range blocks {
		b, ok := rawB.(map[string]any)
		if !ok {
			continue
		}
		b["isComplete"] = true
		prescs, _ := b["prescriptions"].([]any)
		for _, rawP := range prescs {
			p, ok := rawP.(map[string]any)
			if !ok {
				continue
			}
			sets, _ := p["sets"].([]any)
			for _, rawS := range sets {
				s, ok := rawS.(map[string]any)
				if !ok {
					continue
				}
				s["isComplete"] = true
				pvs, _ := s["parameterValues"].([]any)
				for _, rawPV := range pvs {
					pv, ok := rawPV.(map[string]any)
					if !ok {
						continue
					}
					if pv["executedValue"] == nil {
						pv["executedValue"] = pv["prescribedValue"]
					}
				}
			}
		}
	}
}

// Create creates a structured strength workout on the athlete's calendar.
// POST /rx/activity/v1/workouts/save
func (s *StrengthService) Create(ctx context.Context, athleteID int, w NewStrengthWorkout) (*StrengthWorkoutDetail, error) {
	if err := validateAthleteID(athleteID); err != nil {
		return nil, err
	}
	if err := validateDateRange(w.Date, w.Date); err != nil {
		return nil, err
	}
	title := strings.TrimSpace(w.Title)
	if title == "" {
		return nil, fmt.Errorf("api: title must not be empty")
	}
	catalogue, err := s.exerciseIndex(ctx)
	if err != nil {
		return nil, err
	}
	if err := validateStrengthBlocks(w.Blocks, catalogue); err != nil {
		return nil, err
	}
	blocksOut, totalSets := buildStrengthBlocks(w.Blocks, catalogue)
	var instructions any
	if w.Instructions != "" {
		instructions = w.Instructions
	}
	body := map[string]any{
		"id":             newUUID(),
		"workoutType":    "StructuredStrength",
		"calendarId":     athleteID,
		"title":          title,
		"prescribedDate": w.Date,
		"instructions":   instructions,
		"blocks":         blocksOut,
		"snapshot": map[string]int{
			"totalBlocks":     len(blocksOut),
			"completedBlocks": 0,
			"totalSets":       totalSets,
			"completedSets":   0,
		},
	}
	var envelope struct {
		Data StrengthWorkoutDetail `json:"data"`
	}
	if err := s.client.doPeaksware(ctx, "POST", "/rx/activity/v1/workouts/save", body, &envelope); err != nil {
		return nil, err
	}
	return &envelope.Data, nil
}

// Update modifies an existing strength workout in place via full-document
// round-trip to preserve device-synced load/FIT data.
// GET /rx/activity/v1/workouts/{workoutId} + POST /rx/activity/v1/workouts/save
func (s *StrengthService) Update(ctx context.Context, workoutID int, changes StrengthWorkoutChanges) (*StrengthWorkoutDetail, error) {
	if workoutID <= 0 {
		return nil, fmt.Errorf("api: workoutId must be positive")
	}
	mode := changes.Mode
	if mode == "" {
		mode = "replace"
	}
	if mode != "replace" && mode != "append" {
		return nil, fmt.Errorf("api: mode must be 'replace' or 'append', got %q", mode)
	}
	if len(changes.Blocks) == 0 && changes.Title == nil && changes.Instructions == nil && !changes.MarkComplete {
		return nil, fmt.Errorf("api: provide at least one of blocks, title, instructions, or markComplete")
	}

	var newBlocks []any
	if len(changes.Blocks) > 0 {
		catalogue, err := s.exerciseIndex(ctx)
		if err != nil {
			return nil, err
		}
		if err := validateStrengthBlocks(changes.Blocks, catalogue); err != nil {
			return nil, err
		}
		built, _ := buildStrengthBlocks(changes.Blocks, catalogue)
		newBlocks = built
	}

	var getEnv struct {
		Data map[string]any `json:"data"`
	}
	endpoint := fmt.Sprintf("/rx/activity/v1/workouts/%d", workoutID)
	if err := s.client.doPeaksware(ctx, "GET", endpoint, nil, &getEnv); err != nil {
		return nil, err
	}
	if getEnv.Data == nil {
		return nil, &Error{StatusCode: 404, Message: fmt.Sprintf("strength workout %d not found", workoutID)}
	}
	doc := getEnv.Data

	if len(newBlocks) > 0 {
		if mode == "append" {
			existing, _ := doc["blocks"].([]any)
			doc["blocks"] = append(existing, newBlocks...)
		} else {
			doc["blocks"] = newBlocks
		}
	}
	if changes.Title != nil {
		doc["title"] = strings.TrimSpace(*changes.Title)
	}
	if changes.Instructions != nil {
		doc["instructions"] = *changes.Instructions
	}
	blocksSlice, _ := doc["blocks"].([]any)
	if changes.MarkComplete {
		markStrengthBlocksComplete(blocksSlice)
	}
	doc["snapshot"] = recountStrengthSnapshot(blocksSlice)

	var saveEnv struct {
		Data StrengthWorkoutDetail `json:"data"`
	}
	if err := s.client.doPeaksware(ctx, "POST", "/rx/activity/v1/workouts/save", doc, &saveEnv); err != nil {
		return nil, err
	}
	return &saveEnv.Data, nil
}

// Delete permanently deletes a strength workout.
// DELETE /rx/activity/v1/workouts/{workoutId}
func (s *StrengthService) Delete(ctx context.Context, workoutID int) error {
	if workoutID <= 0 {
		return fmt.Errorf("api: workoutId must be positive")
	}
	endpoint := fmt.Sprintf("/rx/activity/v1/workouts/%d", workoutID)
	return s.client.doPeaksware(ctx, "DELETE", endpoint, nil, nil)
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
