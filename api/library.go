package api

import (
	"context"
	"fmt"
	"maps"
	"math"
	"strings"
)

// LibraryService handles workout library read and write endpoints.
type LibraryService struct {
	client *httpClient
}

// GetLibraries retrieves workout library folders.
// GET /exerciselibrary/v2/libraries
func (s *LibraryService) GetLibraries(ctx context.Context) ([]map[string]any, error) {
	var libraries []map[string]any
	if err := s.client.do(ctx, "GET", "/exerciselibrary/v2/libraries", nil, &libraries); err != nil {
		return nil, err
	}

	return libraries, nil
}

// GetLibraryItems retrieves workout library items.
// GET /exerciselibrary/v2/libraries/{libraryId}/items
func (s *LibraryService) GetLibraryItems(ctx context.Context, libraryID int) ([]map[string]any, error) {
	var items []map[string]any
	endpoint := fmt.Sprintf("/exerciselibrary/v2/libraries/%d/items", libraryID)
	if err := s.client.do(ctx, "GET", endpoint, nil, &items); err != nil {
		return nil, err
	}

	return items, nil
}

// GetLibraryItem retrieves one item from the library items endpoint.
// The upstream API has no single-item endpoint, so the library is fetched
// and filtered client-side.
// GET /exerciselibrary/v2/libraries/{libraryId}/items
func (s *LibraryService) GetLibraryItem(ctx context.Context, libraryID, itemID int) (map[string]any, error) {
	// A missing ID key reads as 0, so a zero itemID would false-match any
	// item without one.
	if itemID <= 0 {
		return nil, &Error{StatusCode: 400, Message: "itemId must be a positive integer"}
	}

	items, err := s.GetLibraryItems(ctx, libraryID)
	if err != nil {
		return nil, err
	}

	for _, item := range items {
		if idOf(item, "exerciseLibraryItemId") == itemID || idOf(item, "id") == itemID {
			return item, nil
		}
	}

	return nil, &Error{StatusCode: 404, Message: "library item not found"}
}

func idOf(item map[string]any, key string) int {
	n, _ := numberFromAny(item[key])
	return int(n)
}

// CreateLibrary creates a workout library folder owned by the signed-in user.
// POST /exerciselibrary/v1/libraries
func (s *LibraryService) CreateLibrary(ctx context.Context, name string) (map[string]any, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, fmt.Errorf("api: library name must not be empty")
	}
	payload := map[string]any{"libraryName": name}
	if resp, err := fetchUser(ctx, s.client); err == nil && resp.User.PersonID > 0 {
		payload["ownerId"] = resp.User.PersonID
	}
	var out map[string]any
	if err := s.client.do(ctx, "POST", "/exerciselibrary/v1/libraries", payload, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// DeleteLibrary permanently deletes a workout library folder and all its templates.
// DELETE /exerciselibrary/v1/libraries/{libraryId}
func (s *LibraryService) DeleteLibrary(ctx context.Context, libraryID int) error {
	if libraryID <= 0 {
		return fmt.Errorf("api: libraryId must be positive")
	}
	return s.client.do(ctx, "DELETE", fmt.Sprintf("/exerciselibrary/v1/libraries/%d", libraryID), nil, nil)
}

// NewLibraryItem describes a workout template to save to a library.
type NewLibraryItem struct {
	Name          string
	WorkoutTypeID int // e.g. 1=Swim, 2=Bike, 3=Run
	SubTypeID     int // optional subtype ID
	DurationHours *float64
	TSS           *float64
	Description   string
	Structure     map[string]any
}

// LibraryItemChanges holds fields to update on a library template.
type LibraryItemChanges struct {
	Name          *string
	DurationHours *float64
	TSS           *float64
	Description   *string
	Structure     map[string]any
	WorkoutTypeID *int
	SubTypeID     *int
}

// CreateLibraryItem saves a workout template to a library.
// POST /exerciselibrary/v1/libraries/{libraryId}/items
func (s *LibraryService) CreateLibraryItem(ctx context.Context, libraryID int, item NewLibraryItem) (map[string]any, error) {
	if libraryID <= 0 {
		return nil, fmt.Errorf("api: libraryId must be positive")
	}
	name := strings.TrimSpace(item.Name)
	if name == "" {
		return nil, fmt.Errorf("api: item name must not be empty")
	}
	if item.WorkoutTypeID <= 0 {
		return nil, fmt.Errorf("api: workoutTypeId must be positive")
	}
	payload := map[string]any{
		"exerciseLibraryId": libraryID,
		"itemName":          name,
		"workoutTypeId":     item.WorkoutTypeID,
		"workoutSubTypeId":  item.SubTypeID,
	}
	if item.DurationHours != nil {
		payload["totalTimePlanned"] = *item.DurationHours
	}
	if item.TSS != nil {
		payload["tssPlanned"] = *item.TSS
	}
	if item.Description != "" {
		payload["description"] = item.Description
	}
	if item.Structure != nil {
		payload["structure"] = ensureStructurePreview(item.Structure)
	}
	var out map[string]any
	endpoint := fmt.Sprintf("/exerciselibrary/v1/libraries/%d/items", libraryID)
	if err := s.client.do(ctx, "POST", endpoint, payload, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// UpdateLibraryItem updates an existing workout template by fetching the
// library's items, merging changes, and PUTting the full item back.
// GET /exerciselibrary/v2/libraries/{libraryId}/items + PUT /exerciselibrary/v1/libraries/{libraryId}/items/{itemId}
func (s *LibraryService) UpdateLibraryItem(ctx context.Context, libraryID, itemID int, changes LibraryItemChanges) (map[string]any, error) {
	existing, err := s.GetLibraryItem(ctx, libraryID, itemID)
	if err != nil {
		return nil, err
	}
	if changes.Name != nil {
		existing["itemName"] = strings.TrimSpace(*changes.Name)
	}
	if changes.DurationHours != nil {
		existing["totalTimePlanned"] = *changes.DurationHours
	}
	if changes.TSS != nil {
		existing["tssPlanned"] = *changes.TSS
	}
	if changes.Description != nil {
		existing["description"] = *changes.Description
	}
	if changes.Structure != nil {
		existing["structure"] = ensureStructurePreview(changes.Structure)
	}
	if changes.WorkoutTypeID != nil {
		existing["workoutTypeId"] = *changes.WorkoutTypeID
	}
	if changes.SubTypeID != nil {
		existing["workoutSubTypeId"] = *changes.SubTypeID
	}
	var out map[string]any
	endpoint := fmt.Sprintf("/exerciselibrary/v1/libraries/%d/items/%d", libraryID, itemID)
	if err := s.client.do(ctx, "PUT", endpoint, existing, &out); err != nil {
		return nil, err
	}
	if out == nil {
		out = existing
	}
	return out, nil
}

// ensureStructurePreview backfills primaryIntensityTargetOrRange and polyline
// on a native structure object so TrainingPeaks renders the template thumbnail.
func ensureStructurePreview(structure map[string]any) map[string]any {
	blocks, ok := structure["structure"].([]any)
	if !ok || len(blocks) == 0 {
		return structure
	}
	out := maps.Clone(structure)
	if _, exists := out["primaryIntensityTargetOrRange"]; !exists {
		out["primaryIntensityTargetOrRange"] = "range"
	}
	if poly, ok := out["polyline"].([]any); !ok || len(poly) == 0 {
		if computed := computeNativePolyline(blocks); len(computed) > 0 {
			out["polyline"] = computed
		}
	}
	return out
}

func computeNativePolyline(blocks []any) [][]float64 {
	type span struct {
		length float64
		y      float64
	}
	var spans []span
	var total, ymax float64
	for _, rawB := range blocks {
		b, ok := rawB.(map[string]any)
		if !ok {
			continue
		}
		reps := 1
		if t, _ := b["type"].(string); t == "repetition" {
			if lenObj, ok := b["length"].(map[string]any); ok {
				if v, ok := numberFromAny(lenObj["value"]); ok && int(v) > 0 {
					reps = int(v)
				}
			}
		}
		steps, _ := b["steps"].([]any)
		for range reps {
			for _, rawS := range steps {
				s, ok := rawS.(map[string]any)
				if !ok {
					continue
				}
				var ln float64
				if lenObj, ok := s["length"].(map[string]any); ok {
					ln, _ = numberFromAny(lenObj["value"])
				}
				var y float64
				if targets, ok := s["targets"].([]any); ok && len(targets) > 0 {
					if t0, ok := targets[0].(map[string]any); ok {
						if v, ok := numberFromAny(t0["maxValue"]); ok {
							y = v
						} else if v, ok := numberFromAny(t0["minValue"]); ok {
							y = v
						}
					}
				}
				spans = append(spans, span{length: ln, y: y})
				total += ln
				if y > ymax {
					ymax = y
				}
			}
		}
	}
	if total <= 0 || ymax <= 0 {
		return nil
	}
	round4 := func(v float64) float64 { return math.Round(v*10000) / 10000 }
	poly := make([][]float64, 0, len(spans)*4)
	pos := 0.0
	for _, sp := range spans {
		yn := 0.0
		if sp.y > 0 {
			yn = round4(sp.y / ymax)
		}
		t0 := round4(pos / total)
		pos += sp.length
		t1 := round4(pos / total)
		poly = append(poly, []float64{t0, 0}, []float64{t0, yn}, []float64{t1, yn}, []float64{t1, 0})
	}
	return poly
}
