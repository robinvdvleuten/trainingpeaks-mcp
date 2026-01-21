package api

import (
	"context"
	"fmt"
)

// SettingsService handles athlete settings and training zones API operations.
type SettingsService struct {
	client *httpClient
	user   *UserService
}

// newSettingsService creates a new SettingsService.
func newSettingsService(client *httpClient, user *UserService) *SettingsService {
	return &SettingsService{client: client, user: user}
}

// Get retrieves the athlete's settings including profile and training zones.
func (s *SettingsService) Get(ctx context.Context) (*AthleteSettings, error) {
	athleteID, err := s.user.GetAthleteID(ctx)
	if err != nil {
		return nil, err
	}

	endpoint := fmt.Sprintf("/fitness/v1/athletes/%d/settings", athleteID)
	var settings AthleteSettings
	if err := s.client.do(ctx, "GET", endpoint, nil, &settings); err != nil {
		return nil, err
	}

	return &settings, nil
}

// GetTrainingZones retrieves the athlete's training zones.
func (s *SettingsService) GetTrainingZones(ctx context.Context) (*TrainingZones, error) {
	settings, err := s.Get(ctx)
	if err != nil {
		return nil, err
	}

	return &TrainingZones{
		HeartRate: settings.HeartRateZones,
		Power:     settings.PowerZones,
		Speed:     settings.SpeedZones,
	}, nil
}
