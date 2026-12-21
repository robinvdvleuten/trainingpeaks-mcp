package api

import (
	"context"
	"fmt"
)

// LibraryService handles workout library read endpoints.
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
