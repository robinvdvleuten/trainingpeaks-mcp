package api

import (
	"context"
	"fmt"
	"time"
)

const settingsCacheTTL = 5 * time.Minute

// SettingsService handles athlete settings.
type SettingsService struct {
	client *httpClient
}

// Get retrieves athlete settings (cached for 5 minutes).
// GET /fitness/v1/athletes/{athleteId}/settings
func (s *SettingsService) Get(ctx context.Context, athleteID int) (*AthleteSettings, error) {
	if err := validateAthleteID(athleteID); err != nil {
		return nil, err
	}
	var settings AthleteSettings
	endpoint := fmt.Sprintf("/fitness/v1/athletes/%d/settings", athleteID)
	if err := s.client.getCached(ctx, endpoint, settingsCacheTTL, &settings); err != nil {
		return nil, err
	}

	return &settings, nil
}

// GetPoolLengthSettings retrieves pool length settings.
// GET /fitness/v1/athletes/{athleteId}/poollengthsettings
func (s *SettingsService) GetPoolLengthSettings(ctx context.Context, athleteID int) (map[string]any, error) {
	if err := validateAthleteID(athleteID); err != nil {
		return nil, err
	}
	var settings map[string]any
	endpoint := fmt.Sprintf("/fitness/v1/athletes/%d/poollengthsettings", athleteID)
	if err := s.client.do(ctx, "GET", endpoint, nil, &settings); err != nil {
		return nil, err
	}

	return settings, nil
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

// UpdateNutritionSettings sets the athlete's planned daily calories.
// POST /fitness/v1/athletes/{athleteId}/nutritionsettings
func (s *SettingsService) UpdateNutritionSettings(ctx context.Context, athleteID, plannedCalories int) (map[string]any, error) {
	if err := validateAthleteID(athleteID); err != nil {
		return nil, err
	}
	if plannedCalories < 0 || plannedCalories > 20000 {
		return nil, fmt.Errorf("api: plannedCalories %d out of range 0-20000", plannedCalories)
	}
	var resp map[string]any
	endpoint := fmt.Sprintf("/fitness/v1/athletes/%d/nutritionsettings", athleteID)
	err := s.client.do(ctx, "POST", endpoint, map[string]int{"plannedCalories": plannedCalories}, &resp)
	if err == nil {
		s.client.invalidateCache(fmt.Sprintf("/fitness/v1/athletes/%d/settings", athleteID))
	}
	return resp, err
}

// CalculateZones runs the TrainingPeaks zone calculator for one metric
// ("power", "heartrate" or "speed") and calculation method. It only computes
// zones from the threshold values in body; nothing is saved.
// POST /trainingzones/v1/users/{userId}/{metric}/calculate/{method}
func (s *SettingsService) CalculateZones(ctx context.Context, userID int, metric string, method int, body map[string]any) (*ZoneCalculation, error) {
	var calc ZoneCalculation
	endpoint := fmt.Sprintf("/trainingzones/v1/users/%d/%s/calculate/%d", userID, metric, method)
	if err := s.client.do(ctx, "POST", endpoint, body, &calc); err != nil {
		return nil, err
	}

	return &calc, nil
}

// ZoneCalculation is the zone calculator's result. Which threshold fields are
// set depends on the metric: lactateThreshold for power and heart rate,
// thresholdSpeed and distance for speed.
type ZoneCalculation struct {
	Zones             []CalculatedZone `json:"zones"`
	CalculationMethod int              `json:"calculationMethod"`
	LactateThreshold  *float64         `json:"lactateThreshold,omitempty"`
	ThresholdSpeed    *float64         `json:"thresholdSpeed,omitempty"`
	MaximumHeartRate  *float64         `json:"maximumHeartRate,omitempty"`
	RestingHeartRate  *float64         `json:"restingHeartRate,omitempty"`
	Distance          *float64         `json:"distance,omitempty"`
}

// CalculatedZone is one zone band. minimum/maximum are rounded for display;
// the *AsDouble values keep decimals (speed zones are in m/s).
type CalculatedZone struct {
	Label           string   `json:"label"`
	Minimum         *float64 `json:"minimum,omitempty"`
	Maximum         *float64 `json:"maximum,omitempty"`
	MinimumAsDouble *float64 `json:"minimumAsDouble,omitempty"`
	MaximumAsDouble *float64 `json:"maximumAsDouble,omitempty"`
}
