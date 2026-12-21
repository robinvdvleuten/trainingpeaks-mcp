package api

import (
	"context"
	"fmt"
)

// SettingsService handles athlete settings.
type SettingsService struct {
	client *httpClient
}

// Get retrieves athlete settings.
// GET /fitness/v1/athletes/{athleteId}/settings
func (s *SettingsService) Get(ctx context.Context, athleteID int) (*AthleteSettings, error) {
	if err := validateAthleteID(athleteID); err != nil {
		return nil, err
	}
	var settings AthleteSettings
	endpoint := fmt.Sprintf("/fitness/v1/athletes/%d/settings", athleteID)
	if err := s.client.do(ctx, "GET", endpoint, nil, &settings); err != nil {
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
