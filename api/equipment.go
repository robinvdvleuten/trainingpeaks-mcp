package api

import (
	"context"
	"fmt"
	"strings"
	"time"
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

// NewEquipment describes a piece of gear (bike or shoe) to add.
type NewEquipment struct {
	Name               string
	Type               string // "bike" or "shoe"
	Brand              string
	Model              string
	Notes              string
	DateOfPurchase     string // YYYY-MM-DD
	StartingDistanceKm float64
	MaxDistanceKm      *float64
	IsDefault          bool
	Wheels             string   // bike only
	CrankLengthMm      *float64 // bike only
}

// EquipmentChanges holds fields to update on an existing equipment item.
type EquipmentChanges struct {
	Name          *string
	Brand         *string
	Model         *string
	Notes         *string
	Retired       *bool
	IsDefault     *bool
	MaxDistanceKm *float64
	Wheels        *string  // bike only
	CrankLengthMm *float64 // bike only
}

// Create adds a new bike or shoe by fetching the full equipment array,
// appending the new entry, and PUTting the full array back.
// GET + PUT /fitness/v1/athletes/{athleteId}/equipment
func (s *EquipmentService) Create(ctx context.Context, athleteID int, e NewEquipment) (map[string]any, error) {
	if err := validateAthleteID(athleteID); err != nil {
		return nil, err
	}
	name := strings.TrimSpace(e.Name)
	if name == "" {
		return nil, fmt.Errorf("api: equipment name must not be empty")
	}
	var equipType int
	switch strings.ToLower(strings.TrimSpace(e.Type)) {
	case "bike":
		equipType = 1
	case "shoe", "shoes":
		equipType = 2
		if e.Wheels != "" || e.CrankLengthMm != nil {
			return nil, fmt.Errorf("api: wheels and crankLengthMm are only valid for bikes, not shoes")
		}
	default:
		return nil, fmt.Errorf("api: equipment type must be 'bike' or 'shoe', got %q", e.Type)
	}
	if e.DateOfPurchase != "" {
		if err := validateDateRange(e.DateOfPurchase, e.DateOfPurchase); err != nil {
			return nil, err
		}
	}

	endpoint := fmt.Sprintf("/fitness/v1/athletes/%d/equipment", athleteID)
	var existing []map[string]any
	if err := s.client.do(ctx, "GET", endpoint, nil, &existing); err != nil {
		return nil, err
	}

	item := map[string]any{
		"equipmentId":      nil,
		"athleteId":        athleteID,
		"name":             name,
		"type":             equipType,
		"brand":            e.Brand,
		"model":            e.Model,
		"notes":            e.Notes,
		"isDefault":        e.IsDefault,
		"retired":          false,
		"actualDistance":   0,
		"startingDistance": int(e.StartingDistanceKm * 1000),
	}
	if e.MaxDistanceKm != nil {
		item["maxDistance"] = int(*e.MaxDistanceKm * 1000)
	}
	if e.DateOfPurchase != "" {
		item["dateOfPurchase"] = e.DateOfPurchase
	}
	if e.Wheels != "" {
		item["wheels"] = e.Wheels
	}
	if e.CrankLengthMm != nil {
		item["crankLengthMillimeters"] = *e.CrankLengthMm
	}

	existing = append(existing, item)
	if err := s.client.do(ctx, "PUT", endpoint, existing, nil); err != nil {
		return nil, err
	}
	return item, nil
}

// Update modifies an existing equipment item by fetching the full array,
// mutating the matching item, and PUTting the full array back.
// GET + PUT /fitness/v1/athletes/{athleteId}/equipment
func (s *EquipmentService) Update(ctx context.Context, athleteID, equipmentID int, changes EquipmentChanges) (map[string]any, error) {
	if err := validateAthleteID(athleteID); err != nil {
		return nil, err
	}
	if equipmentID <= 0 {
		return nil, fmt.Errorf("api: equipmentId must be positive")
	}

	endpoint := fmt.Sprintf("/fitness/v1/athletes/%d/equipment", athleteID)
	var existing []map[string]any
	if err := s.client.do(ctx, "GET", endpoint, nil, &existing); err != nil {
		return nil, err
	}

	var target map[string]any
	for _, item := range existing {
		if idOf(item, "equipmentId") == equipmentID {
			target = item
			break
		}
	}
	if target == nil {
		return nil, &Error{StatusCode: 404, Message: fmt.Sprintf("equipment %d not found", equipmentID)}
	}

	if idOf(target, "type") == 2 || idOf(target, "equipmentType") == 2 {
		if changes.Wheels != nil || changes.CrankLengthMm != nil {
			return nil, fmt.Errorf("api: wheels and crankLengthMm are only valid for bikes, not shoes")
		}
	}

	if changes.Name != nil {
		target["name"] = strings.TrimSpace(*changes.Name)
	}
	if changes.Brand != nil {
		target["brand"] = *changes.Brand
	}
	if changes.Model != nil {
		target["model"] = *changes.Model
	}
	if changes.Notes != nil {
		target["notes"] = *changes.Notes
	}
	if changes.Retired != nil {
		target["retired"] = *changes.Retired
		if *changes.Retired && target["retiredDate"] == nil {
			target["retiredDate"] = time.Now().UTC().Format("2006-01-02T15:04:05")
		}
	}
	if changes.IsDefault != nil {
		target["isDefault"] = *changes.IsDefault
	}
	if changes.MaxDistanceKm != nil {
		target["maxDistance"] = int(*changes.MaxDistanceKm * 1000)
	}
	if changes.Wheels != nil {
		target["wheels"] = *changes.Wheels
	}
	if changes.CrankLengthMm != nil {
		target["crankLengthMillimeters"] = *changes.CrankLengthMm
	}

	if err := s.client.do(ctx, "PUT", endpoint, existing, nil); err != nil {
		return nil, err
	}
	return target, nil
}

// Delete removes an equipment item by fetching the full array, filtering it
// out, and PUTting the remaining array back.
// GET + PUT /fitness/v1/athletes/{athleteId}/equipment
func (s *EquipmentService) Delete(ctx context.Context, athleteID, equipmentID int) error {
	if err := validateAthleteID(athleteID); err != nil {
		return err
	}
	if equipmentID <= 0 {
		return fmt.Errorf("api: equipmentId must be positive")
	}

	endpoint := fmt.Sprintf("/fitness/v1/athletes/%d/equipment", athleteID)
	var existing []map[string]any
	if err := s.client.do(ctx, "GET", endpoint, nil, &existing); err != nil {
		return err
	}

	remaining := make([]map[string]any, 0, len(existing))
	found := false
	for _, item := range existing {
		if idOf(item, "equipmentId") == equipmentID {
			found = true
			continue
		}
		remaining = append(remaining, item)
	}
	if !found {
		return &Error{StatusCode: 404, Message: fmt.Sprintf("equipment %d not found", equipmentID)}
	}
	return s.client.do(ctx, "PUT", endpoint, remaining, nil)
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
