package api

import (
	"context"
	"fmt"
)

// EquipmentService handles equipment (gear).
type EquipmentService struct {
	client *httpClient
}

// List retrieves all equipment.
// GET /fitness/v1/athletes/{athleteId}/equipment
func (s *EquipmentService) List(ctx context.Context, athleteID int) ([]Equipment, error) {
	if err := validateAthleteID(athleteID); err != nil {
		return nil, err
	}
	var equipment []Equipment
	endpoint := fmt.Sprintf("/fitness/v1/athletes/%d/equipment", athleteID)
	if err := s.client.do(ctx, "GET", endpoint, nil, &equipment); err != nil {
		return nil, err
	}

	return equipment, nil
}
