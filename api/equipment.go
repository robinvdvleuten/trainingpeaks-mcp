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

// ListActive retrieves only active (non-retired) equipment.
func (s *EquipmentService) ListActive(ctx context.Context) ([]Equipment, error) {
	equipment, err := s.List(ctx)
	if err != nil {
		return nil, err
	}

	var active []Equipment
	for _, e := range equipment {
		if !e.Retired {
			active = append(active, e)
		}
	}

	return active, nil
}
