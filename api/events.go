package api

import (
	"context"
	"fmt"
)

// EventsService handles race events and goal events API operations.
type EventsService struct {
	client *httpClient
	user   *UserService
}

// newEventsService creates a new EventsService.
func newEventsService(client *httpClient, user *UserService) *EventsService {
	return &EventsService{client: client, user: user}
}

// List retrieves events within a date range.
func (s *EventsService) List(ctx context.Context, startDate, endDate string) ([]RaceEvent, error) {
	athleteID, err := s.user.GetAthleteID(ctx)
	if err != nil {
		return nil, err
	}

	endpoint := fmt.Sprintf("/fitness/v6/athletes/%d/events/%s/%s", athleteID, startDate, endDate)
	var events []RaceEvent
	if err := s.client.do(ctx, "GET", endpoint, nil, &events); err != nil {
		return nil, err
	}

	return events, nil
}
