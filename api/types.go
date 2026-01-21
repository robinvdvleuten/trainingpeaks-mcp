// Package api provides a Go client for the TrainingPeaks API.
package api

import "time"

// Token represents an authentication token for the TrainingPeaks API.
type Token struct {
	AccessToken string    `json:"accessToken"`
	AthleteID   int       `json:"athleteId"`
	ExpiresAt   time.Time `json:"expiresAt,omitempty"`
}

// TokenSource is an interface for obtaining authentication tokens.
type TokenSource interface {
	// Token returns a valid token or an error.
	Token() (*Token, error)
}

// User represents a TrainingPeaks user profile.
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

// WorkoutSummary represents a workout summary from TrainingPeaks.
type WorkoutSummary struct {
	WorkoutID            int      `json:"workoutId"`
	AthleteID            int      `json:"athleteId"`
	Title                *string  `json:"title,omitempty"`
	WorkoutDay           string   `json:"workoutDay"`
	WorkoutType          string   `json:"workoutType"`
	CompletedDate        *string  `json:"completedDate,omitempty"`
	Description          *string  `json:"description,omitempty"`
	TotalTimePlanned     *float64 `json:"totalTimePlanned,omitempty"`
	TotalTime            *float64 `json:"totalTime,omitempty"`
	TotalDistancePlanned *float64 `json:"totalDistancePlanned,omitempty"`
	TotalDistance        *float64 `json:"totalDistance,omitempty"`
	TSSPlanned           *float64 `json:"tssPlanned,omitempty"`
	TSSActual            *float64 `json:"tssActual,omitempty"`
	IFPlanned            *float64 `json:"ifPlanned,omitempty"`
	IFActual             *float64 `json:"ifActual,omitempty"`
	EnergyPlanned        *float64 `json:"energyPlanned,omitempty"`
	Energy               *float64 `json:"energy,omitempty"`
	ElevationGain        *float64 `json:"elevationGain,omitempty"`
	ElevationLoss        *float64 `json:"elevationLoss,omitempty"`
	HasFile              bool     `json:"hasFile"`
}

// WorkoutMetrics contains detailed metrics for a workout.
type WorkoutMetrics struct {
	AverageHeartRate *float64 `json:"averageHeartRate,omitempty"`
	MaxHeartRate     *float64 `json:"maxHeartRate,omitempty"`
	AveragePower     *float64 `json:"averagePower,omitempty"`
	MaxPower         *float64 `json:"maxPower,omitempty"`
	NormalizedPower  *float64 `json:"normalizedPower,omitempty"`
	AverageCadence   *float64 `json:"averageCadence,omitempty"`
	MaxCadence       *float64 `json:"maxCadence,omitempty"`
	AverageSpeed     *float64 `json:"averageSpeed,omitempty"`
	MaxSpeed         *float64 `json:"maxSpeed,omitempty"`
}

// WorkoutDetail extends WorkoutSummary with detailed metrics.
type WorkoutDetail struct {
	WorkoutSummary
	Metrics *WorkoutMetrics `json:"metrics,omitempty"`
}

// FitnessMetrics represents CTL/ATL/TSB fitness data.
type FitnessMetrics struct {
	Date     string   `json:"date"`
	CTL      float64  `json:"ctl"`
	ATL      float64  `json:"atl"`
	TSB      float64  `json:"tsb"`
	DailyTSS *float64 `json:"dailyTss,omitempty"`
}

// PeakSport represents the sport type for peaks.
type PeakSport string

const (
	PeakSportBike PeakSport = "Bike"
	PeakSportRun  PeakSport = "Run"
)

// PeakType represents the type of peak/PR.
type PeakType string

// Power peak types.
const (
	PeakTypePower5Sec  PeakType = "power5sec"
	PeakTypePower10Sec PeakType = "power10sec"
	PeakTypePower20Sec PeakType = "power20sec"
	PeakTypePower30Sec PeakType = "power30sec"
	PeakTypePower1Min  PeakType = "power1min"
	PeakTypePower2Min  PeakType = "power2min"
	PeakTypePower5Min  PeakType = "power5min"
	PeakTypePower10Min PeakType = "power10min"
	PeakTypePower20Min PeakType = "power20min"
	PeakTypePower30Min PeakType = "power30min"
	PeakTypePower60Min PeakType = "power60min"
	PeakTypePower90Min PeakType = "power90min"
)

// Speed/pace peak types.
const (
	PeakTypeSpeed400m PeakType = "speed400m"
	PeakTypeSpeed800m PeakType = "speed800m"
	PeakTypeSpeed1K   PeakType = "speed1K"
	PeakTypeSpeed1Mi  PeakType = "speed1mi"
	PeakTypeSpeed2K   PeakType = "speed2K"
	PeakTypeSpeed5K   PeakType = "speed5K"
	PeakTypeSpeed10K  PeakType = "speed10K"
	PeakTypeSpeed15K  PeakType = "speed15K"
	PeakTypeSpeed20K  PeakType = "speed20K"
	PeakTypeSpeedHM   PeakType = "speedHM"
	PeakTypeSpeed25K  PeakType = "speed25K"
	PeakTypeSpeed30K  PeakType = "speed30K"
	PeakTypeSpeedM    PeakType = "speedM"
	PeakTypeSpeed50K  PeakType = "speed50K"
)

// PeakData represents a single peak/PR record.
type PeakData struct {
	Type         PeakType `json:"type"`
	Value        float64  `json:"value"`
	Unit         string   `json:"unit"`
	WorkoutID    *int     `json:"workoutId,omitempty"`
	WorkoutDate  *string  `json:"workoutDate,omitempty"`
	WorkoutTitle *string  `json:"workoutTitle,omitempty"`
}

// PeaksResponse contains peaks for a specific sport.
type PeaksResponse struct {
	Sport PeakSport  `json:"sport"`
	Peaks []PeakData `json:"peaks"`
}

// WorkoutPeaks contains peaks achieved in a specific workout.
type WorkoutPeaks struct {
	WorkoutID int        `json:"workoutId"`
	Peaks     []PeakData `json:"peaks"`
}

// Equipment represents a piece of gear (bike, shoes, etc.).
type Equipment struct {
	EquipmentID            int     `json:"equipmentId"`
	AthleteID              int     `json:"athleteId"`
	Type                   int     `json:"type"` // 1 = bike, 2 = shoes
	Name                   string  `json:"name"`
	Brand                  *string `json:"brand,omitempty"`
	Model                  *string `json:"model,omitempty"`
	Notes                  *string `json:"notes,omitempty"`
	DateOfPurchase         *string `json:"dateOfPurchase,omitempty"`
	Retired                bool    `json:"retired"`
	RetiredDate            *string `json:"retiredDate,omitempty"`
	IsDefault              bool    `json:"isDefault"`
	StartingDistance       float64 `json:"startingDistance"`
	ActualDistance         float64 `json:"actualDistance"`
	MaxDistance            float64 `json:"maxDistance"`
	Wheels                 *string `json:"wheels,omitempty"`
	CrankLengthMillimeters *int    `json:"crankLengthMillimeters,omitempty"`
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
	ATPPriority      *string         `json:"atpPriority,omitempty"` // "A", "B", or "C"
	Distance         *float64        `json:"distance,omitempty"`
	DistanceUnits    *string         `json:"distanceUnits,omitempty"`
	RaceTypeDuration *string         `json:"raceTypeDuration,omitempty"`
	IsHidden         bool            `json:"isHidden"`
	IsLocked         bool            `json:"isLocked"`
	CTLTarget        *float64        `json:"ctlTarget,omitempty"`
	Goals            *RaceEventGoals `json:"goals,omitempty"`
}

// RaceEventGoals contains goal targets for a race event.
type RaceEventGoals struct {
	Distance *float64 `json:"distance,omitempty"`
	Time     *float64 `json:"time,omitempty"`
	Place    *int     `json:"place,omitempty"`
	Finish   *bool    `json:"finish,omitempty"`
	PR       *bool    `json:"pr,omitempty"`
}

// Zone represents a single training zone.
type Zone struct {
	Label   string  `json:"label"`
	Minimum float64 `json:"minimum"`
	Maximum float64 `json:"maximum"`
}

// HeartRateZone contains heart rate zone configuration.
type HeartRateZone struct {
	Threshold         float64 `json:"threshold"`
	MaximumHeartRate  float64 `json:"maximumHeartRate"`
	RestingHeartRate  float64 `json:"restingHeartRate"`
	CalculationMethod int     `json:"calculationMethod"`
	WorkoutTypeID     int     `json:"workoutTypeId"`
	Zones             []Zone  `json:"zones"`
}

// PowerZone contains power zone configuration.
type PowerZone struct {
	Threshold         float64 `json:"threshold"`
	CalculationMethod int     `json:"calculationMethod"`
	WorkoutTypeID     int     `json:"workoutTypeId"`
	Zones             []Zone  `json:"zones"`
}

// SpeedZone contains speed/pace zone configuration.
type SpeedZone struct {
	Threshold         float64 `json:"threshold"`
	CalculationMethod int     `json:"calculationMethod"`
	WorkoutTypeID     int     `json:"workoutTypeId"`
	Distance          float64 `json:"distance"`
	Zones             []Zone  `json:"zones"`
}

// AthleteSettings contains athlete profile and training zone settings.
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

// TrainingZones contains all training zone configurations.
type TrainingZones struct {
	HeartRate []HeartRateZone `json:"heartRate"`
	Power     []PowerZone     `json:"power"`
	Speed     []SpeedZone     `json:"speed"`
}

// Availability represents an athlete availability period.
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

// CalendarNote represents a calendar note or announcement.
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

// WorkoutType represents a workout type with its subtypes.
type WorkoutType struct {
	ID       int              `json:"id"`
	Name     string           `json:"name"`
	SubTypes []WorkoutSubType `json:"subTypes"`
}

// GetWorkoutsOptions contains options for listing workouts.
type GetWorkoutsOptions struct {
	IncludeDeleted bool
}

// GetPeaksOptions contains options for listing peaks.
type GetPeaksOptions struct {
	StartDate string
	EndDate   string
	Limit     int
}
