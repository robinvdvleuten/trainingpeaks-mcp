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

// Equipment represents gear (bike, shoes, etc.).
type Equipment struct {
	EquipmentID            int      `json:"equipmentId"`
	AthleteID              int      `json:"athleteId"`
	Type                   int      `json:"type"` // 1=bike, 2=shoes
	Name                   string   `json:"name"`
	Brand                  *string  `json:"brand,omitempty"`
	Model                  *string  `json:"model,omitempty"`
	Notes                  *string  `json:"notes,omitempty"`
	DateOfPurchase         *string  `json:"dateOfPurchase,omitempty"`
	Retired                bool     `json:"retired"`
	RetiredDate            *string  `json:"retiredDate,omitempty"`
	IsDefault              bool     `json:"isDefault"`
	StartingDistance       float64  `json:"startingDistance"`
	ActualDistance         float64  `json:"actualDistance"`
	MaxDistance            float64  `json:"maxDistance"`
	Wheels                 *string  `json:"wheels,omitempty"`
	CrankLengthMillimeters *float64 `json:"crankLengthMillimeters,omitempty"`
}
