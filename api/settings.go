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
	var settings AthleteSettings
	endpoint := fmt.Sprintf("/fitness/v1/athletes/%d/settings", athleteID)
	if err := s.client.do(ctx, "GET", endpoint, nil, &settings); err != nil {
		return nil, err
	}

	return &settings, nil
}
