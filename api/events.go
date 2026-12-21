package api

import (
	"context"
	"encoding/json"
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

	return &event, nil
}

// RaceEvent represents a race or goal event.
type RaceEvent struct {
	ID               int             `json:"id"`
	PersonID         int             `json:"personId"`
	EventDate        string          `json:"eventDate"`
	Name             string          `json:"name"`
	EventType        string          `json:"eventType"`
	Description      *string         `json:"description,omitempty"`
	Comment          *string         `json:"comment,omitempty"`
	ATPPriority      *string         `json:"atpPriority,omitempty"` // A, B, or C
	Distance         *float64        `json:"distance,omitempty"`
	DistanceUnits    *string         `json:"distanceUnits,omitempty"`
	DistanceKm       *float64        `json:"distanceKm,omitempty"`
	RaceTypeDuration *string         `json:"raceTypeDuration,omitempty"`
	IsHidden         bool            `json:"isHidden"`
	IsLocked         bool            `json:"isLocked"`
	CTLTarget        *float64        `json:"ctlTarget,omitempty"`
	Goals            *RaceEventGoals `json:"goals,omitempty"`
}

// UnmarshalJSON decodes an event and derives DistanceKm from its raw distance
// and units, so every endpoint returning an event exposes it.
func (e *RaceEvent) UnmarshalJSON(data []byte) error {
	type raw RaceEvent
	if err := json.Unmarshal(data, (*raw)(e)); err != nil {
		return err
	}
	e.DistanceKm = distanceKm(e.Distance, e.DistanceUnits)
	return nil
}

// RaceEventGoals contains goal targets for a race event. Each metric is
// returned as a structured EventGoal object rather than a bare value.
type RaceEventGoals struct {
	AthleteEventID int        `json:"athleteEventId,omitempty"`
	AthleteID      int        `json:"athleteId,omitempty"`
	Distance       *EventGoal `json:"distance,omitempty"`
	Time           *EventGoal `json:"time,omitempty"`
	Place          *EventGoal `json:"place,omitempty"`
	Finish         *EventGoal `json:"finish,omitempty"`
	PR             *EventGoal `json:"pr,omitempty"`
	Written        []any      `json:"written,omitempty"`
}

// EventGoal is a single goal target on a race event. Value holds a number for
// distance, time, and place goals and a boolean for finish and pr goals.
type EventGoal struct {
	EventGoalID   int     `json:"eventGoalId,omitempty"`
	SetByPersonID int     `json:"setByPersonId,omitempty"`
	DisplayUnits  *string `json:"displayUnits,omitempty"`
	Complete      bool    `json:"complete"`
	SortOrder     int     `json:"sortOrder"`
	Value         any     `json:"value,omitempty"`
}
