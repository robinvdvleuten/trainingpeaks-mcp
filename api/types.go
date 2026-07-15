package api

// User represents a TrainingPeaks user.
type User struct {
	ID          int     `json:"id"`
	AthleteID   int     `json:"athleteId"`
	Email       string  `json:"email"`
	FirstName   string  `json:"firstName"`
	LastName    string  `json:"lastName"`
	DateOfBirth *string `json:"dateOfBirth,omitempty"`
	Gender      *string `json:"gender,omitempty"`
	CountryCode *string `json:"countryCode,omitempty"`
	Timezone    *string `json:"timezone,omitempty"`
	IsPremium   *bool   `json:"isPremium,omitempty"`
}

// WorkoutSummary represents the /fitness/v6 workout summary payload.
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

// WorkoutTargets contains normalized planned workout targets derived from structure.
type WorkoutTargets struct {
	PrimaryIntensityMetric        *string             `json:"primaryIntensityMetric,omitempty"`
	PrimaryLengthMetric           *string             `json:"primaryLengthMetric,omitempty"`
	PrimaryIntensityTargetOrRange *string             `json:"primaryIntensityTargetOrRange,omitempty"`
	TotalDurationSeconds          *int                `json:"totalDurationSeconds,omitempty"`
	Steps                         []WorkoutTargetStep `json:"steps,omitempty"`
}

// WorkoutTargetStep is a normalized planned workout step or repetition block.
type WorkoutTargetStep struct {
	Type            string               `json:"type"`
	Name            *string              `json:"name,omitempty"`
	Reps            *int                 `json:"reps,omitempty"`
	DurationSeconds *int                 `json:"durationSeconds,omitempty"`
	IntensityMin    *float64             `json:"intensityMin,omitempty"`
	IntensityMax    *float64             `json:"intensityMax,omitempty"`
	CadenceMin      *float64             `json:"cadenceMin,omitempty"`
	CadenceMax      *float64             `json:"cadenceMax,omitempty"`
	IntensityClass  *string              `json:"intensityClass,omitempty"`
	OpenDuration    *bool                `json:"openDuration,omitempty"`
	Targets         []WorkoutTargetRange `json:"targets,omitempty"`
	Steps           []WorkoutTargetChild `json:"steps,omitempty"`
}

// WorkoutTargetChild is a non-recursive child step inside a repetition block.
type WorkoutTargetChild struct {
	Type            string               `json:"type"`
	Name            *string              `json:"name,omitempty"`
	DurationSeconds *int                 `json:"durationSeconds,omitempty"`
	IntensityMin    *float64             `json:"intensityMin,omitempty"`
	IntensityMax    *float64             `json:"intensityMax,omitempty"`
	CadenceMin      *float64             `json:"cadenceMin,omitempty"`
	CadenceMax      *float64             `json:"cadenceMax,omitempty"`
	IntensityClass  *string              `json:"intensityClass,omitempty"`
	OpenDuration    *bool                `json:"openDuration,omitempty"`
	Targets         []WorkoutTargetRange `json:"targets,omitempty"`
}

// WorkoutTargetRange is one target range from a planned workout step.
type WorkoutTargetRange struct {
	Unit     *string  `json:"unit,omitempty"`
	MinValue *float64 `json:"minValue,omitempty"`
	MaxValue *float64 `json:"maxValue,omitempty"`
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

// WorkoutSampleList holds the workout's raw time-series samples. Samples can be
// large (thousands of points); get_workout_detail_data omits Samples unless
// includeSamples is set, but always returns IsEventBased and ChannelSet.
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
	IF                   *float64 `json:"if,omitempty"`
	NormalizedPower      *float64 `json:"normalizedPower,omitempty"`
	NormalizedSpeed      *float64 `json:"normalizedSpeed,omitempty"`
	PowerPulseDecoupling *float64 `json:"powerPulseDecoupling,omitempty"`
	SpeedPulseDecoupling *float64 `json:"speedPulseDecoupling,omitempty"`
	TSS                  *float64 `json:"tss,omitempty"`
	VI                   *float64 `json:"vi,omitempty"`
	WattsPerKg           *float64 `json:"wattsPerKg,omitempty"`
}

// MinMaxAvg contains a metric's minimum, maximum, and average.
type MinMaxAvg struct {
	Min *float64 `json:"min,omitempty"`
	Max *float64 `json:"max,omitempty"`
	Avg *float64 `json:"avg,omitempty"`
}

// WorkoutAnalysis contains summarized workout analysis data from Peaksware.
type WorkoutAnalysis struct {
	WorkoutID        int               `json:"workoutId"`
	StartTimestamp   *string           `json:"startTimestamp,omitempty"`
	StopTimestamp    *string           `json:"stopTimestamp,omitempty"`
	Totals           []AnalysisTotal   `json:"totals,omitempty"`
	DataChannels     []AnalysisChannel `json:"dataChannels,omitempty"`
	Data             []map[string]any  `json:"data,omitempty"`
	LapData          []map[string]any  `json:"lapData,omitempty"`
	LapColumns       []map[string]any  `json:"lapColumns,omitempty"`
	TimeSeriesPoints int               `json:"timeSeriesPoints"`
}

// AnalysisTotal is a single total metric from workout analysis.
type AnalysisTotal struct {
	Name  string `json:"name"`
	Value any    `json:"value,omitempty"`
	Unit  string `json:"unit,omitempty"`
}

// AnalysisChannel describes one analysis data channel and its optional zone data.
type AnalysisChannel struct {
	Identifier *string          `json:"identifier,omitempty"`
	Name       *string          `json:"name,omitempty"`
	Unit       *string          `json:"unit,omitempty"`
	Min        *float64         `json:"min,omitempty"`
	Max        *float64         `json:"max,omitempty"`
	Average    *float64         `json:"average,omitempty"`
	Zones      []map[string]any `json:"zones,omitempty"`
}

// PerformanceDataResponse represents the performance data endpoint payload.
type PerformanceDataResponse struct {
	Data []PerformanceDataPoint `json:"data"`
}

// PerformanceDataPoint contains one day of TrainingPeaks performance metrics.
// Missing, null, or NaN values are represented as nil; values are never estimated.
type PerformanceDataPoint struct {
	WorkoutDay string   `json:"workoutDay"`
	CTL        *float64 `json:"ctl"`
	ATL        *float64 `json:"atl"`
	TSB        *float64 `json:"tsb"`
	TSSActual  *float64 `json:"tssActual"`
	TSSPlanned *float64 `json:"tssPlanned"`
	IFActual   *float64 `json:"ifActual"`
	IFPlanned  *float64 `json:"ifPlanned"`
}

// PersonalRecordWorkout contains personal records for a workout.
type PersonalRecordWorkout struct {
	CalcsPending        bool             `json:"calcsPending"`
	WorkoutID           int              `json:"workoutId"`
	PersonalRecordCount int              `json:"personalRecordCount"`
	PersonalRecords     []PersonalRecord `json:"personalRecords"`
}

// PersonalRecord represents one personal record from TrainingPeaks.
type PersonalRecord struct {
	ID            int                     `json:"id"`
	AthleteID     int                     `json:"athleteId"`
	WorkoutID     int                     `json:"workoutId"`
	WorkoutDate   string                  `json:"workoutDate"`
	WorkoutTypeID int                     `json:"workoutTypeId"`
	WorkoutTitle  string                  `json:"workoutTitle"`
	Class         string                  `json:"class"`
	Type          string                  `json:"type"`
	TimeFrame     PersonalRecordTimeFrame `json:"timeFrame"`
	Value         float64                 `json:"value"`
	Invalid       bool                    `json:"invalid"`
	Rank          int                     `json:"rank"`
	EventName     *string                 `json:"eventName,omitempty"`
}

// PersonalRecordTimeFrame describes the ranking window for a record.
type PersonalRecordTimeFrame struct {
	ID        int    `json:"id"`
	AthleteID int    `json:"athleteId"`
	Name      string `json:"name"`
	StartDate string `json:"startDate"`
	EndDate   string `json:"endDate"`
	IsSystem  bool   `json:"isSystem"`
}

// Equipment represents gear (bike, shoes, etc.).
type Equipment struct {
	EquipmentID            int      `json:"equipmentId"`
	AthleteID              int      `json:"athleteId"`
	Type                   int      `json:"equipmentType"` // 1=bike, 2=shoes
	Name                   string   `json:"name"`
	Brand                  *string  `json:"brand,omitempty"`
	Model                  *string  `json:"model,omitempty"`
	Notes                  *string  `json:"notes,omitempty"`
	DateOfPurchase         *string  `json:"dateOfPurchase,omitempty"`
	Retired                bool     `json:"retired"`
	RetiredDate            *string  `json:"retiredDate,omitempty"`
	IsDefault              bool     `json:"isDefault"`
	StartingDistance       float64  `json:"startingDistance"`
	ActualDistance         float64  `json:"distance"`
	MaxDistance            float64  `json:"maxDistance"`
	Wheels                 *string  `json:"wheels,omitempty"`
	CrankLengthMillimeters *float64 `json:"crankLengthMillimeters,omitempty"`
}

// RaceEvent represents a race or goal event.
type RaceEvent struct {
	ID               int             `json:"id"`
	PersonID         int             `json:"personId"`
	EventDate        string          `json:"eventDate"`
	Name             string          `json:"name"`
	EventType        string          `json:"eventType"`
	Description      *string         `json:"description,omitempty"`
	Comment          *string         `json:"comment,omitempty"`
	ATPPriority      *string         `json:"atpPriority,omitempty"` // A, B, or C
	Distance         *float64        `json:"distance,omitempty"`
	DistanceUnits    *string         `json:"distanceUnits,omitempty"`
	DistanceKm       *float64        `json:"distanceKm,omitempty"`
	RaceTypeDuration *string         `json:"raceTypeDuration,omitempty"`
	IsHidden         bool            `json:"isHidden"`
	IsLocked         bool            `json:"isLocked"`
	CTLTarget        *float64        `json:"ctlTarget,omitempty"`
	Goals            *RaceEventGoals `json:"goals,omitempty"`
}

// RaceEventGoals contains goal targets for a race event. Each metric is
// returned as a structured EventGoal object rather than a bare value.
type RaceEventGoals struct {
	AthleteEventID int        `json:"athleteEventId,omitempty"`
	AthleteID      int        `json:"athleteId,omitempty"`
	Distance       *EventGoal `json:"distance,omitempty"`
	Time           *EventGoal `json:"time,omitempty"`
	Place          *EventGoal `json:"place,omitempty"`
	Finish         *EventGoal `json:"finish,omitempty"`
	PR             *EventGoal `json:"pr,omitempty"`
	Written        []any      `json:"written,omitempty"`
}

// EventGoal is a single goal target on a race event. Value holds a number for
// distance, time, and place goals and a boolean for finish and pr goals.
type EventGoal struct {
	EventGoalID   int     `json:"eventGoalId,omitempty"`
	SetByPersonID int     `json:"setByPersonId,omitempty"`
	DisplayUnits  *string `json:"displayUnits,omitempty"`
	Complete      bool    `json:"complete"`
	SortOrder     int     `json:"sortOrder"`
	Value         any     `json:"value,omitempty"`
}

// Zone represents a training zone.
type Zone struct {
	Label   string  `json:"label"`
	Minimum float64 `json:"minimum"`
	Maximum float64 `json:"maximum"`
}

// HeartRateZone contains HR zone config.
type HeartRateZone struct {
	Threshold         float64 `json:"threshold"`
	MaximumHeartRate  float64 `json:"maximumHeartRate"`
	RestingHeartRate  float64 `json:"restingHeartRate"`
	CalculationMethod int     `json:"calculationMethod"`
	WorkoutTypeID     int     `json:"workoutTypeId"`
	Zones             []Zone  `json:"zones"`
}

// PowerZone contains power zone config.
type PowerZone struct {
	Threshold         float64 `json:"threshold"`
	CalculationMethod int     `json:"calculationMethod"`
	WorkoutTypeID     int     `json:"workoutTypeId"`
	Zones             []Zone  `json:"zones"`
}

// SpeedZone contains speed/pace zone config.
type SpeedZone struct {
	Threshold         float64 `json:"threshold"`
	CalculationMethod int     `json:"calculationMethod"`
	WorkoutTypeID     int     `json:"workoutTypeId"`
	Distance          float64 `json:"distance"`
	Zones             []Zone  `json:"zones"`
}

// AthleteSettings contains athlete settings.
type AthleteSettings struct {
	AthleteID      int             `json:"athleteId"`
	UserName       string          `json:"userName"`
	Email          string          `json:"email"`
	FirstName      string          `json:"firstName"`
	LastName       string          `json:"lastName"`
	Gender         *string         `json:"gender,omitempty"`
	Birthday       *string         `json:"birthday,omitempty"`
	Age            *int            `json:"age,omitempty"`
	Units          int             `json:"units"`
	TimeZone       string          `json:"timeZone"`
	HeartRateZones []HeartRateZone `json:"heartRateZones"`
	PowerZones     []PowerZone     `json:"powerZones"`
	SpeedZones     []SpeedZone     `json:"speedZones"`
}

// Availability represents an availability period.
type Availability struct {
	ID                  int     `json:"id"`
	PersonID            int     `json:"personId"`
	StartDate           string  `json:"startDate"`
	EndDate             string  `json:"endDate"`
	Type                int     `json:"type"`
	Description         *string `json:"description,omitempty"`
	Reason              *string `json:"reason,omitempty"`
	LimitedAvailability bool    `json:"limitedAvailability"`
	AvailableSportTypes []int   `json:"availableSportTypes,omitempty"`
}

// CalendarNote represents a calendar note.
type CalendarNote struct {
	ID           int     `json:"id"`
	AthleteID    int     `json:"athleteId"`
	NoteDate     string  `json:"noteDate"`
	Title        string  `json:"title"`
	Description  *string `json:"description,omitempty"`
	IsHidden     bool    `json:"isHidden"`
	CreatedDate  string  `json:"createdDate"`
	ModifiedDate string  `json:"modifiedDate"`
}

// WorkoutSubType represents a workout subtype.
type WorkoutSubType struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

// WorkoutType represents a workout type.
type WorkoutType struct {
	ID       int              `json:"id"`
	Name     string           `json:"name"`
	SubTypes []WorkoutSubType `json:"subTypes"`
}

// ListPeaksOptions configures peaks listing.
type ListPeaksOptions struct {
	StartDate string
	EndDate   string
	Limit     int
}
