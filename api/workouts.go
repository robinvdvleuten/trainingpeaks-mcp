package api

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"golang.org/x/sync/errgroup"
)

// WorkoutsService handles workout operations.
type WorkoutsService struct {
	client *httpClient
}

// List retrieves workouts within a date range.
// GET /fitness/v6/athletes/{athleteId}/workouts/{startDate}/{endDate}
func (s *WorkoutsService) List(ctx context.Context, athleteID int, startDate, endDate string) ([]WorkoutSummary, error) {
	if err := validateAthleteID(athleteID); err != nil {
		return nil, err
	}
	if err := validateDateRange(startDate, endDate); err != nil {
		return nil, err
	}
	var workouts []WorkoutSummary
	endpoint := fmt.Sprintf("/fitness/v6/athletes/%d/workouts/%s/%s", athleteID, startDate, endDate)
	if err := s.client.do(ctx, "GET", endpoint, nil, &workouts); err != nil {
		return nil, err
	}

	return workouts, nil
}

// Get retrieves a single workout.
// GET /fitness/v6/athletes/{athleteId}/workouts/{workoutId}
func (s *WorkoutsService) Get(ctx context.Context, athleteID, workoutID int) (*WorkoutSummary, error) {
	if err := validateAthleteID(athleteID); err != nil {
		return nil, err
	}
	var workout WorkoutSummary
	endpoint := fmt.Sprintf("/fitness/v6/athletes/%d/workouts/%d", athleteID, workoutID)
	if err := s.client.do(ctx, "GET", endpoint, nil, &workout); err != nil {
		return nil, err
	}

	return &workout, nil
}

// GetDetails retrieves detailed workout information.
// GET /fitness/v6/athletes/{athleteId}/workouts/{workoutId}/details
func (s *WorkoutsService) GetDetails(ctx context.Context, athleteID, workoutID int) (*WorkoutDetails, error) {
	if err := validateAthleteID(athleteID); err != nil {
		return nil, err
	}
	var details WorkoutDetails
	endpoint := fmt.Sprintf("/fitness/v6/athletes/%d/workouts/%d/details", athleteID, workoutID)
	if err := s.client.do(ctx, "GET", endpoint, nil, &details); err != nil {
		return nil, err
	}

	return &details, nil
}

// GetDetailData retrieves detailed workout data: total and per-lap stats,
// mean-max peak curves, geo bounds, and the raw time-series sample list.
// GET /fitness/v6/athletes/{athleteId}/workouts/{workoutId}/detaildata
//
// The time series can be thousands of points, so its samples are dropped unless
// includeSamples is set; the sample list's channel set and event flag are
// always retained so callers know the series exists and how to read it.
func (s *WorkoutsService) GetDetailData(ctx context.Context, athleteID, workoutID int, includeSamples bool) (*WorkoutDetailData, error) {
	if err := validateAthleteID(athleteID); err != nil {
		return nil, err
	}

	var data WorkoutDetailData
	endpoint := fmt.Sprintf("/fitness/v6/athletes/%d/workouts/%d/detaildata", athleteID, workoutID)
	if err := s.client.do(ctx, "GET", endpoint, nil, &data); err != nil {
		return nil, err
	}

	if !includeSamples && data.SampleList != nil {
		data.SampleList.Samples = nil
	}

	return &data, nil
}

// GetPrivateWorkoutNote retrieves a workout's private note.
// GET /fitness/v6/workouts/{workoutId}/privateWorkoutNote
func (s *WorkoutsService) GetPrivateWorkoutNote(ctx context.Context, workoutID int) (map[string]any, error) {
	var note map[string]any
	endpoint := fmt.Sprintf("/fitness/v6/workouts/%d/privateWorkoutNote", workoutID)
	if err := s.client.do(ctx, "GET", endpoint, nil, &note); err != nil {
		return nil, err
	}

	return note, nil
}

// SetPrivateWorkoutNote replaces a workout's private note; an empty note clears it.
// PUT /fitness/v6/workouts/{workoutId}/privateWorkoutNote
func (s *WorkoutsService) SetPrivateWorkoutNote(ctx context.Context, workoutID int, note string) (map[string]any, error) {
	var resp map[string]any
	endpoint := fmt.Sprintf("/fitness/v6/workouts/%d/privateWorkoutNote", workoutID)
	err := s.client.do(ctx, "PUT", endpoint, map[string]string{"note": note}, &resp)
	return resp, err
}

// AddComment appends a comment to a workout's thread, visible to athlete and coach.
// POST /fitness/v2/athletes/{athleteId}/workouts/{workoutId}/comments
func (s *WorkoutsService) AddComment(ctx context.Context, athleteID, workoutID int, comment string) (map[string]any, error) {
	if err := validateAthleteID(athleteID); err != nil {
		return nil, err
	}
	comment = strings.TrimSpace(comment)
	if comment == "" {
		return nil, fmt.Errorf("api: comment must not be empty")
	}
	var resp map[string]any
	endpoint := fmt.Sprintf("/fitness/v2/athletes/%d/workouts/%d/comments", athleteID, workoutID)
	err := s.client.do(ctx, "POST", endpoint, map[string]string{"value": comment}, &resp)
	return resp, err
}

// Pair merges a completed workout into a planned one.
// POST /fitness/v6/athletes/{athleteId}/commands/workouts/combine
func (s *WorkoutsService) Pair(ctx context.Context, athleteID, completedWorkoutID, plannedWorkoutID int) (map[string]any, error) {
	if err := validateAthleteID(athleteID); err != nil {
		return nil, err
	}
	body := map[string]int{
		"athleteId":          athleteID,
		"completedWorkoutId": completedWorkoutID,
		"plannedWorkoutId":   plannedWorkoutID,
	}
	var resp map[string]any
	endpoint := fmt.Sprintf("/fitness/v6/athletes/%d/commands/workouts/combine", athleteID)
	err := s.client.do(ctx, "POST", endpoint, body, &resp)
	return resp, err
}

// Unpair splits a paired workout back into a planned and a completed workout.
// POST /fitness/v6/athletes/{athleteId}/commands/workouts/{workoutId}/split
func (s *WorkoutsService) Unpair(ctx context.Context, athleteID, workoutID int) (map[string]any, error) {
	if err := validateAthleteID(athleteID); err != nil {
		return nil, err
	}
	var resp map[string]any
	endpoint := fmt.Sprintf("/fitness/v6/athletes/%d/commands/workouts/%d/split", athleteID, workoutID)
	err := s.client.do(ctx, "POST", endpoint, nil, &resp)
	return resp, err
}

// Create creates a workout from a raw TrainingPeaks workout payload.
// POST /fitness/v6/athletes/{athleteId}/workouts
func (s *WorkoutsService) Create(ctx context.Context, athleteID int, payload map[string]any) (map[string]any, error) {
	if err := validateAthleteID(athleteID); err != nil {
		return nil, err
	}
	var resp map[string]any
	endpoint := fmt.Sprintf("/fitness/v6/athletes/%d/workouts", athleteID)
	err := s.client.do(ctx, "POST", endpoint, payload, &resp)
	return resp, err
}

// WorkoutChanges holds fields to modify on an existing workout; nil fields are kept.
type WorkoutChanges struct {
	Sport           *string
	SubTypeID       *int
	Title           *string
	Description     *string
	Date            *string // YYYY-MM-DD or YYYY-MM-DDTHH:MM:SS
	DurationMinutes *float64
	DistanceKm      *float64
	TSSPlanned      *float64
	Tags            *string
	AthleteComment  *string
	CoachComment    *string
	Feeling         *int
	RPE             *int
	IsHidden        *bool
	Structure       map[string]any // native TP structured workout; serialized to JSON string
}

// Update changes fields of an existing workout. TrainingPeaks replaces the
// full workout object on PUT, so the workout is fetched as a raw map, merged,
// and PUT back.
// GET + PUT /fitness/v6/athletes/{athleteId}/workouts/{workoutId}
func (s *WorkoutsService) Update(ctx context.Context, athleteID, workoutID int, changes WorkoutChanges) (map[string]any, error) {
	if err := validateAthleteID(athleteID); err != nil {
		return nil, err
	}
	if workoutID <= 0 {
		return nil, fmt.Errorf("api: workoutId must be positive")
	}

	var sportID int
	if changes.Sport != nil {
		id, ok := SportTypeID(*changes.Sport)
		if !ok {
			return nil, fmt.Errorf("api: unknown sport %q", *changes.Sport)
		}
		sportID = id
	}

	var workoutDay, startTimePlanned string
	var hasDateTime bool
	if changes.Date != nil {
		d, st, dt, err := parseWorkoutDate(*changes.Date)
		if err != nil {
			return nil, err
		}
		workoutDay, startTimePlanned, hasDateTime = d, st, dt
	}

	var encodedStructure string
	if changes.Structure != nil {
		b, err := json.Marshal(changes.Structure)
		if err != nil {
			return nil, fmt.Errorf("api: encode structure: %w", err)
		}
		encodedStructure = string(b)
	}

	endpoint := fmt.Sprintf("/fitness/v6/athletes/%d/workouts/%d", athleteID, workoutID)
	var existing map[string]any
	if err := s.client.do(ctx, "GET", endpoint, nil, &existing); err != nil {
		return nil, err
	}
	if existing == nil {
		return nil, &Error{StatusCode: 404, Message: fmt.Sprintf("workout %d not found", workoutID)}
	}

	if changes.Sport != nil {
		existing["workoutTypeFamilyId"] = sportID
		existing["workoutTypeValueId"] = sportID
	}
	if changes.SubTypeID != nil {
		existing["workoutSubTypeId"] = *changes.SubTypeID
	}
	if changes.Title != nil {
		existing["title"] = *changes.Title
	}
	if changes.Description != nil {
		existing["description"] = *changes.Description
	}
	if changes.Date != nil {
		existing["workoutDay"] = workoutDay
		if hasDateTime {
			existing["startTimePlanned"] = startTimePlanned
		} else if prev, ok := existing["startTimePlanned"].(string); ok && len(prev) >= len(time.DateOnly) {
			existing["startTimePlanned"] = workoutDay[:len(time.DateOnly)] + prev[len(time.DateOnly):]
		}
	}
	if changes.DurationMinutes != nil {
		existing["totalTimePlanned"] = *changes.DurationMinutes / 60.0
	}
	if changes.DistanceKm != nil {
		existing["distancePlanned"] = *changes.DistanceKm * 1000.0
	}
	if changes.TSSPlanned != nil {
		existing["tssPlanned"] = *changes.TSSPlanned
	}
	if changes.Tags != nil {
		existing["userTags"] = *changes.Tags
	}
	if changes.AthleteComment != nil {
		existing["athleteComments"] = *changes.AthleteComment
	}
	if changes.CoachComment != nil {
		existing["coachComments"] = *changes.CoachComment
	}
	if changes.Feeling != nil {
		existing["feeling"] = *changes.Feeling
	}
	if changes.RPE != nil {
		existing["rpe"] = *changes.RPE
	}
	if changes.IsHidden != nil {
		existing["isHidden"] = *changes.IsHidden
	}
	if changes.Structure != nil {
		existing["structure"] = encodedStructure
	}

	var resp map[string]any
	if err := s.client.do(ctx, "PUT", endpoint, existing, &resp); err != nil {
		return nil, err
	}
	if resp == nil {
		resp = existing
	}
	return resp, nil
}

// Delete permanently deletes a workout.
// DELETE /fitness/v6/athletes/{athleteId}/workouts/{workoutId}
func (s *WorkoutsService) Delete(ctx context.Context, athleteID, workoutID int) error {
	if err := validateAthleteID(athleteID); err != nil {
		return err
	}
	if workoutID <= 0 {
		return fmt.Errorf("api: workoutId must be positive")
	}
	endpoint := fmt.Sprintf("/fitness/v6/athletes/%d/workouts/%d", athleteID, workoutID)
	return s.client.do(ctx, "DELETE", endpoint, nil, nil)
}

// Reorder updates orderOnDay (0..N-1) for the given workouts in parallel.
// GET + PUT /fitness/v6/athletes/{athleteId}/workouts/{workoutId}
func (s *WorkoutsService) Reorder(ctx context.Context, athleteID int, workoutIDs []int) error {
	if err := validateAthleteID(athleteID); err != nil {
		return err
	}
	if len(workoutIDs) == 0 {
		return fmt.Errorf("api: workoutIds must not be empty")
	}
	g, gctx := errgroup.WithContext(ctx)
	for idx, wid := range workoutIDs {
		g.Go(func() error {
			if wid <= 0 {
				return fmt.Errorf("api: workoutId %d must be positive", wid)
			}
			endpoint := fmt.Sprintf("/fitness/v6/athletes/%d/workouts/%d", athleteID, wid)
			var existing map[string]any
			if err := s.client.do(gctx, "GET", endpoint, nil, &existing); err != nil {
				return err
			}
			if existing == nil {
				return &Error{StatusCode: 404, Message: fmt.Sprintf("workout %d not found", wid)}
			}
			existing["orderOnDay"] = idx
			return s.client.do(gctx, "PUT", endpoint, existing, nil)
		})
	}
	return g.Wait()
}

// parseWorkoutDate accepts YYYY-MM-DD or YYYY-MM-DDTHH:MM:SS and returns
// (workoutDay, startTimePlanned, hasDateTime, err).
func parseWorkoutDate(raw string) (string, string, bool, error) {
	raw = strings.TrimSpace(raw)
	if _, err := time.Parse(time.DateOnly, raw); err == nil {
		return raw + "T00:00:00", "", false, nil
	}
	if t, err := time.Parse("2006-01-02T15:04:05", raw); err == nil {
		return t.Format(time.DateOnly) + "T00:00:00", t.Format("2006-01-02T15:04:05"), true, nil
	}
	return "", "", false, fmt.Errorf("api: invalid date %q: must be YYYY-MM-DD or YYYY-MM-DDTHH:MM:SS", raw)
}

// WorkoutSummary represents the /fitness/v6 workout summary payload.
// TotalTime and TotalTimePlanned are decimal hours, not seconds.
type WorkoutSummary struct {
	WorkoutID                         int                  `json:"workoutId"`
	AthleteID                         int                  `json:"athleteId"`
	Title                             *string              `json:"title,omitempty"`
	WorkoutTypeValueID                *int                 `json:"workoutTypeValueId,omitempty"`
	Sport                             *string              `json:"sport,omitempty"`
	Code                              *string              `json:"code,omitempty"`
	WorkoutDay                        string               `json:"workoutDay"`
	StartTime                         *string              `json:"startTime,omitempty"`
	StartTimePlanned                  *string              `json:"startTimePlanned,omitempty"`
	IsItAnOr                          bool                 `json:"isItAnOr"`
	IsHidden                          *bool                `json:"isHidden,omitempty"`
	Completed                         *bool                `json:"completed,omitempty"`
	Description                       *string              `json:"description,omitempty"`
	UserTags                          *string              `json:"userTags,omitempty"`
	CoachComments                     *string              `json:"coachComments,omitempty"`
	WorkoutComments                   []map[string]any     `json:"workoutComments,omitempty"`
	NewComment                        map[string]any       `json:"newComment,omitempty"`
	HasPrivateWorkoutNoteForCaller    bool                 `json:"hasPrivateWorkoutNoteForCaller"`
	UnreadCommentCount                int                  `json:"unreadCommentCount"`
	PublicSettingValue                *int                 `json:"publicSettingValue,omitempty"`
	SharedWorkoutInformationKey       *string              `json:"sharedWorkoutInformationKey,omitempty"`
	SharedWorkoutInformationExpireKey *string              `json:"sharedWorkoutInformationExpireKey,omitempty"`
	Distance                          *float64             `json:"distance,omitempty"`
	DistancePlanned                   *float64             `json:"distancePlanned,omitempty"`
	DistanceCustomized                *float64             `json:"distanceCustomized,omitempty"`
	DistanceUnitsCustomized           *string              `json:"distanceUnitsCustomized,omitempty"`
	TotalTime                         *float64             `json:"totalTime,omitempty"`
	TotalTimePlanned                  *float64             `json:"totalTimePlanned,omitempty"`
	HeartRateMinimum                  *float64             `json:"heartRateMinimum,omitempty"`
	HeartRateMaximum                  *float64             `json:"heartRateMaximum,omitempty"`
	HeartRateAverage                  *float64             `json:"heartRateAverage,omitempty"`
	Calories                          *float64             `json:"calories,omitempty"`
	CaloriesPlanned                   *float64             `json:"caloriesPlanned,omitempty"`
	TSSActual                         *float64             `json:"tssActual,omitempty"`
	TSSPlanned                        *float64             `json:"tssPlanned,omitempty"`
	TSSSource                         *int                 `json:"tssSource,omitempty"`
	IF                                *float64             `json:"if,omitempty"`
	IFPlanned                         *float64             `json:"ifPlanned,omitempty"`
	VelocityAverage                   *float64             `json:"velocityAverage,omitempty"`
	VelocityPlanned                   *float64             `json:"velocityPlanned,omitempty"`
	VelocityMaximum                   *float64             `json:"velocityMaximum,omitempty"`
	NormalizedSpeedActual             *float64             `json:"normalizedSpeedActual,omitempty"`
	NormalizedPowerActual             *float64             `json:"normalizedPowerActual,omitempty"`
	PowerAverage                      *float64             `json:"powerAverage,omitempty"`
	PowerMaximum                      *float64             `json:"powerMaximum,omitempty"`
	Energy                            *float64             `json:"energy,omitempty"`
	EnergyPlanned                     *float64             `json:"energyPlanned,omitempty"`
	ElevationGain                     *float64             `json:"elevationGain,omitempty"`
	ElevationGainPlanned              *float64             `json:"elevationGainPlanned,omitempty"`
	ElevationLoss                     *float64             `json:"elevationLoss,omitempty"`
	ElevationMinimum                  *float64             `json:"elevationMinimum,omitempty"`
	ElevationAverage                  *float64             `json:"elevationAverage,omitempty"`
	ElevationMaximum                  *float64             `json:"elevationMaximum,omitempty"`
	TorqueAverage                     *float64             `json:"torqueAverage,omitempty"`
	TorqueMaximum                     *float64             `json:"torqueMaximum,omitempty"`
	TempMin                           *float64             `json:"tempMin,omitempty"`
	TempAvg                           *float64             `json:"tempAvg,omitempty"`
	TempMax                           *float64             `json:"tempMax,omitempty"`
	CadenceAverage                    *float64             `json:"cadenceAverage,omitempty"`
	CadenceMaximum                    *float64             `json:"cadenceMaximum,omitempty"`
	LastModifiedDate                  *string              `json:"lastModifiedDate,omitempty"`
	EquipmentBikeID                   *int                 `json:"equipmentBikeId,omitempty"`
	EquipmentShoeID                   *int                 `json:"equipmentShoeId,omitempty"`
	IsLocked                          *bool                `json:"isLocked,omitempty"`
	ComplianceDurationPercent         *float64             `json:"complianceDurationPercent,omitempty"`
	ComplianceDistancePercent         *float64             `json:"complianceDistancePercent,omitempty"`
	ComplianceTSSPercent              *float64             `json:"complianceTssPercent,omitempty"`
	RPE                               *float64             `json:"rpe,omitempty"`
	Feeling                           *float64             `json:"feeling,omitempty"`
	Structure                         map[string]any       `json:"structure,omitempty"`
	Targets                           *WorkoutTargets      `json:"targets,omitempty"`
	OrderOnDay                        *int                 `json:"orderOnDay,omitempty"`
	PersonalRecordCount               *int                 `json:"personalRecordCount,omitempty"`
	SyncedTo                          any                  `json:"syncedTo,omitempty"`
	PoolLengthOptionID                *int                 `json:"poolLengthOptionId,omitempty"`
	WorkoutSubTypeID                  *int                 `json:"workoutSubTypeId,omitempty"`
	WorkoutDeviceSource               *WorkoutDeviceSource `json:"workoutDeviceSource,omitempty"`
	IsDeleted                         *bool                `json:"isDeleted,omitempty"`
}

// UnmarshalJSON decodes a workout and derives Sport and Targets from the raw
// fields, so every endpoint returning a workout exposes them.
func (w *WorkoutSummary) UnmarshalJSON(data []byte) error {
	type raw WorkoutSummary
	if err := json.Unmarshal(data, (*raw)(w)); err != nil {
		return err
	}
	w.Sport = sportFromTypeValue(w.WorkoutTypeValueID)
	if len(w.Structure) > 0 {
		w.Targets = parseWorkoutTargets(w.Structure)
	}
	return nil
}

// WorkoutDeviceSource identifies the device that uploaded a workout.
type WorkoutDeviceSource struct {
	DeviceMake             *string `json:"deviceMake,omitempty"`
	DeviceModel            *string `json:"deviceModel,omitempty"`
	NormalizedUploadClient *string `json:"normalizedUploadClient,omitempty"`
}

// WorkoutDetails represents /fitness/v6 workout detail metadata.
type WorkoutDetails struct {
	WorkoutID               int               `json:"workoutId"`
	TimeInHeartRateZones    *TimeInZones      `json:"timeInHeartRateZones,omitempty"`
	TimeInPowerZones        *TimeInZones      `json:"timeInPowerZones,omitempty"`
	TimeInSpeedZones        *TimeInZones      `json:"timeInSpeedZones,omitempty"`
	MeanMaxHeartRates       *MeanMaxSeries    `json:"meanMaxHeartRates,omitempty"`
	MeanMaxPowers           *MeanMaxSeries    `json:"meanMaxPowers,omitempty"`
	MeanMaxCadences         *MeanMaxSeries    `json:"meanMaxCadences,omitempty"`
	MeanMaxSpeeds           *MeanMaxSeries    `json:"meanMaxSpeeds,omitempty"`
	MeanMaxSpeedsByDistance *MeanMaxSeries    `json:"meanMaxSpeedsByDistance,omitempty"`
	WorkoutDeviceFileInfos  []WorkoutFileInfo `json:"workoutDeviceFileInfos,omitempty"`
	AttachmentFileInfos     []WorkoutFileInfo `json:"attachmentFileInfos,omitempty"`
}

// TimeInZones contains time spent in athlete zones for one metric.
type TimeInZones struct {
	TimeInZones []TimeInZone `json:"timeInZones"`
	Maximum     float64      `json:"maximum"`
	Threshold   float64      `json:"threshold"`
	Resting     float64      `json:"resting"`
}

// TimeInZone is a single zone bucket.
type TimeInZone struct {
	Seconds float64 `json:"seconds"`
	Minimum float64 `json:"minimum"`
	Maximum float64 `json:"maximum"`
	Label   string  `json:"label"`
}

// MeanMaxSeries contains TrainingPeaks mean-max values.
type MeanMaxSeries struct {
	MeanMaxes []MeanMaxValue `json:"meanMaxes"`
}

// MeanMaxValue is one labeled mean-max value.
type MeanMaxValue struct {
	Label string   `json:"label"`
	Value *float64 `json:"value,omitempty"`
}

// WorkoutFileInfo describes a workout device or attachment file.
type WorkoutFileInfo struct {
	FileID       *int    `json:"fileId,omitempty"`
	FileSystemID *string `json:"fileSystemId,omitempty"`
	FileName     *string `json:"fileName,omitempty"`
	DateUploaded *string `json:"dateUploaded,omitempty"`
}

// WorkoutDetailData represents /fitness/v6 workout detaildata.
type WorkoutDetailData struct {
	WorkoutID            int                  `json:"workoutId"`
	TotalStats           *WorkoutDetailStats  `json:"totalStats,omitempty"`
	LapStats             []WorkoutDetailStats `json:"lapsStats,omitempty"`
	PeakCadences         []PeakInterval       `json:"peakCadences,omitempty"`
	PeakHeartRates       []PeakInterval       `json:"peakHeartRates,omitempty"`
	PeakPowers           []PeakInterval       `json:"peakPowers,omitempty"`
	PeakSpeeds           []PeakInterval       `json:"peakSpeeds,omitempty"`
	PeakSpeedsByDistance []PeakInterval       `json:"peakSpeedsByDistance,omitempty"`
	SampleRate           *int                 `json:"sampleRate,omitempty"`
	BoundingBox          [][]float64          `json:"boundingBox,omitempty"`
	FivePointSignature   [][]float64          `json:"fivePointSignature,omitempty"`
	SwimLengthList       any                  `json:"swimLengthList,omitempty"`
	SampleList           *WorkoutSampleList   `json:"workoutSampleList,omitempty"`
	Details              map[string]any       `json:"details,omitempty"`
}

// PeakInterval is one mean-max peak: the best value sustained over interval
// seconds, plus where in the workout it occurred (begin/end are ms offsets).
type PeakInterval struct {
	Begin    *float64 `json:"begin,omitempty"`
	End      *float64 `json:"end,omitempty"`
	Interval *int     `json:"interval,omitempty"`
	Value    *float64 `json:"value,omitempty"`
}

// WorkoutSampleList holds the workout's raw time-series samples. GetDetailData
// omits Samples unless includeSamples is set, but always returns IsEventBased
// and ChannelSet.
type WorkoutSampleList struct {
	IsEventBased bool            `json:"isEventBased"`
	ChannelSet   []string        `json:"channelSet,omitempty"`
	Samples      []WorkoutSample `json:"samples,omitempty"`
}

// WorkoutSample is one point in the time series. Values are positional and
// align with WorkoutSampleList.ChannelSet; a null marks a channel with no
// reading at that moment. Evt marks segment boundaries ("start"/"stop").
type WorkoutSample struct {
	Evt    string     `json:"evt,omitempty"`
	MS     int        `json:"ms"`
	Values []*float64 `json:"values,omitempty"`
}

// WorkoutDetailStats contains detailed TrainingPeaks stats for a workout or lap.
type WorkoutDetailStats struct {
	MinMaxAvgs map[string]MinMaxAvg `json:"minMaxAvgs,omitempty"`
	// Time fields are seconds; TrainingPeaks may return them with a decimal
	// (e.g. 3600.0), so they decode as floats to avoid unmarshal failures.
	Begin                *float64 `json:"begin,omitempty"`
	End                  *float64 `json:"end,omitempty"`
	StoppedTime          *float64 `json:"stoppedTime,omitempty"`
	ElapsedTime          *float64 `json:"elapsedTime,omitempty"`
	Name                 *string  `json:"name,omitempty"`
	RangeLabel           *string  `json:"rangeLabel,omitempty"`
	AverageCadence       *float64 `json:"averageCadence,omitempty"`
	AverageElevation     *float64 `json:"averageElevation,omitempty"`
	AverageHeartRate     *float64 `json:"averageHeartRate,omitempty"`
	AveragePower         *float64 `json:"averagePower,omitempty"`
	AverageSpeed         *float64 `json:"averageSpeed,omitempty"`
	AverageTemp          *float64 `json:"averageTemp,omitempty"`
	AverageTorque        *float64 `json:"averageTorque,omitempty"`
	Calories             *float64 `json:"calories,omitempty"`
	Distance             *float64 `json:"distance,omitempty"`
	Energy               *float64 `json:"energy,omitempty"`
	ElevationGain        *float64 `json:"elevationGain,omitempty"`
	ElevationLoss        *float64 `json:"elevationLoss,omitempty"`
	IF                   *float64 `json:"intensityFactorActual,omitempty"`
	NormalizedPower      *float64 `json:"normalizedPowerActual,omitempty"`
	NormalizedSpeed      *float64 `json:"normalizedSpeedActual,omitempty"`
	PowerPulseDecoupling *float64 `json:"powerPulseDecoupling,omitempty"`
	SpeedPulseDecoupling *float64 `json:"speedPulseDecoupling,omitempty"`
	TSS                  *float64 `json:"trainingStressScoreActual,omitempty"`
	VI                   *float64 `json:"vi,omitempty"`
	WattsPerKg           *float64 `json:"wattsPerKg,omitempty"`
	EfficiencyFactor     *float64 `json:"efficiencyFactor,omitempty"`
	Grade                *float64 `json:"grade,omitempty"`
	VAM                  *float64 `json:"vam,omitempty"`
	VAMWattsPerKg        *float64 `json:"vamWattsPerKg,omitempty"`
	TSSSource            *string  `json:"trainingStressScoreActualSource,omitempty"`
}

// MinMaxAvg contains a metric's minimum, maximum, and average.
type MinMaxAvg struct {
	Min *float64 `json:"min,omitempty"`
	Max *float64 `json:"max,omitempty"`
	Avg *float64 `json:"avg,omitempty"`
}
