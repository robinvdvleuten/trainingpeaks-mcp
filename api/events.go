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
	if err := validateAthleteID(athleteID); err != nil {
		return nil, err
	}
	if err := validateDateRange(startDate, endDate); err != nil {
		return nil, err
	}
	var events []RaceEvent
	endpoint := fmt.Sprintf("/fitness/v6/athletes/%d/events/%s/%s", athleteID, startDate, endDate)
	if err := s.client.do(ctx, "GET", endpoint, nil, &events); err != nil {
		return nil, err
	}
	attachDistancesKm(events)

	return events, nil
}

// GetFocusEvent retrieves the athlete's focus event.
// GET /fitness/v6/athletes/{athleteId}/events/focusevent
func (s *EventsService) GetFocusEvent(ctx context.Context, athleteID int) (*RaceEvent, error) {
	if err := validateAthleteID(athleteID); err != nil {
		return nil, err
	}
	var event RaceEvent
	endpoint := fmt.Sprintf("/fitness/v6/athletes/%d/events/focusevent", athleteID)
	if err := s.client.do(ctx, "GET", endpoint, nil, &event); err != nil {
		return nil, err
	}
	attachDistanceKm(&event)

	return &event, nil
}

// GetNextPlannedEvent retrieves the athlete's next planned event.
// GET /fitness/v6/athletes/{athleteId}/events/nextplannedevent
func (s *EventsService) GetNextPlannedEvent(ctx context.Context, athleteID int) (*RaceEvent, error) {
	if err := validateAthleteID(athleteID); err != nil {
		return nil, err
	}
	var event RaceEvent
	endpoint := fmt.Sprintf("/fitness/v6/athletes/%d/events/nextplannedevent", athleteID)
	if err := s.client.do(ctx, "GET", endpoint, nil, &event); err != nil {
		return nil, err
	}
	attachDistanceKm(&event)

	return &event, nil
}
