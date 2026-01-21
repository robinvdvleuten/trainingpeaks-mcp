package api

import (
	"context"
	"fmt"
)

// EventsService handles race events.
type EventsService struct {
	client *httpClient
}

// List retrieves events within a date range.
// GET /fitness/v6/athletes/{athleteId}/events/{startDate}/{endDate}
func (s *EventsService) List(ctx context.Context, athleteID int, startDate, endDate string) ([]RaceEvent, error) {
	var events []RaceEvent
	endpoint := fmt.Sprintf("/fitness/v6/athletes/%d/events/%s/%s", athleteID, startDate, endDate)
	if err := s.client.do(ctx, "GET", endpoint, nil, &events); err != nil {
		return nil, err
	}

	return events, nil
}
