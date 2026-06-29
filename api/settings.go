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
