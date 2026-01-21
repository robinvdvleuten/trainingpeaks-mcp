package api

import (
	"context"
	"fmt"
)

// EquipmentService handles equipment (gear) API operations.
type EquipmentService struct {
	client *httpClient
	user   *UserService
}

// newEquipmentService creates a new EquipmentService.
func newEquipmentService(client *httpClient, user *UserService) *EquipmentService {
	return &EquipmentService{client: client, user: user}
}

// List retrieves all equipment for the athlete.
// GET /fitness/v1/athletes/{athleteId}/equipment
func (s *EquipmentService) List(ctx context.Context) ([]Equipment, error) {
	athleteID, err := s.user.GetAthleteID(ctx)
	if err != nil {
		return nil, err
	}

	endpoint := fmt.Sprintf("/fitness/v1/athletes/%d/equipment", athleteID)
	var equipment []Equipment
	if err := s.client.do(ctx, "GET", endpoint, nil, &equipment); err != nil {
		return nil, err
	}

	return equipment, nil
}
