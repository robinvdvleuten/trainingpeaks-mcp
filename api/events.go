package api

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"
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

// NewEvent describes a race or goal event to create.
type NewEvent struct {
	Name        string
	Date        string // YYYY-MM-DD
	EventType   string // defaults to "OtherOther"
	Priority    string // "A", "B", or "C"; defaults to "C"
	DistanceKm  *float64
	CTLTarget   *float64
	Description string
}

// EventChanges holds fields to update on an existing event; nil fields are kept.
type EventChanges struct {
	Name        *string
	Date        *string // YYYY-MM-DD
	EventType   *string
	Priority    *string // "A", "B", or "C"
	DistanceKm  *float64
	CTLTarget   *float64
	Description *string
	WorkoutIDs  []int // non-nil replaces the linked workout IDs
}

func validateEventPriority(p string) error {
	if p != "A" && p != "B" && p != "C" {
		return fmt.Errorf("api: priority must be 'A', 'B', or 'C', got %q", p)
	}
	return nil
}

// Create creates a race or goal event.
// POST /fitness/v6/athletes/{athleteId}/event
func (s *EventsService) Create(ctx context.Context, athleteID int, e NewEvent) (map[string]any, error) {
	if err := validateAthleteID(athleteID); err != nil {
		return nil, err
	}
	name := strings.TrimSpace(e.Name)
	if name == "" {
		return nil, fmt.Errorf("api: event name must not be empty")
	}
	if err := validateDateRange(e.Date, e.Date); err != nil {
		return nil, err
	}
	priority := e.Priority
	if priority == "" {
		priority = "C"
	}
	if err := validateEventPriority(priority); err != nil {
		return nil, err
	}
	eventType := e.EventType
	if eventType == "" {
		eventType = "OtherOther"
	}

	body := map[string]any{
		"goals":       map[string]any{},
		"atpPriority": priority,
		"legs":        []any{},
		"eventDate":   e.Date,
		"name":        name,
		"personId":    athleteID,
		"eventType":   eventType,
		"workouts":    []any{},
		"results": []map[string]string{
			{"resultType": "Division"},
			{"resultType": "Gender"},
			{"resultType": "Overall"},
		},
		"distance":      nil,
		"distanceUnits": nil,
	}
	if e.DistanceKm != nil {
		if *e.DistanceKm < 0 {
			return nil, fmt.Errorf("api: distanceKm must be non-negative")
		}
		body["distance"] = *e.DistanceKm
		body["distanceUnits"] = "Kilometers"
	}
	if e.CTLTarget != nil {
		if *e.CTLTarget < 0 {
			return nil, fmt.Errorf("api: ctlTarget must be non-negative")
		}
		body["ctlTarget"] = *e.CTLTarget
	}
	if e.Description != "" {
		body["description"] = e.Description
	}

	var resp map[string]any
	endpoint := fmt.Sprintf("/fitness/v6/athletes/%d/event", athleteID)
	err := s.client.do(ctx, "POST", endpoint, body, &resp)
	return resp, err
}

// Update modifies an existing event by locating it via a +/-730 day range scan,
// merging the requested changes, and PUTting the full object back.
// GET /fitness/v6/athletes/{athleteId}/events/{start}/{end} + PUT /fitness/v6/athletes/{athleteId}/event
func (s *EventsService) Update(ctx context.Context, athleteID, eventID int, changes EventChanges) (map[string]any, error) {
	if err := validateAthleteID(athleteID); err != nil {
		return nil, err
	}
	if eventID <= 0 {
		return nil, fmt.Errorf("api: eventId must be positive")
	}
	if changes.Priority != nil {
		if err := validateEventPriority(*changes.Priority); err != nil {
			return nil, err
		}
	}
	if changes.Date != nil {
		if err := validateDateRange(*changes.Date, *changes.Date); err != nil {
			return nil, err
		}
	}

	today := time.Now().UTC()
	start := today.AddDate(0, 0, -730).Format(time.DateOnly)
	end := today.AddDate(0, 0, 730).Format(time.DateOnly)
	var events []map[string]any
	listEndpoint := fmt.Sprintf("/fitness/v6/athletes/%d/events/%s/%s", athleteID, start, end)
	if err := s.client.do(ctx, "GET", listEndpoint, nil, &events); err != nil {
		return nil, err
	}

	var existing map[string]any
	for _, evt := range events {
		if idOf(evt, "id") == eventID {
			existing = evt
			break
		}
	}
	if existing == nil {
		return nil, &Error{StatusCode: 404, Message: fmt.Sprintf("event %d not found", eventID)}
	}

	existing["personId"] = athleteID
	if changes.Name != nil {
		existing["name"] = strings.TrimSpace(*changes.Name)
	}
	if changes.Date != nil {
		existing["eventDate"] = *changes.Date
	}
	if changes.EventType != nil {
		existing["eventType"] = *changes.EventType
	}
	if changes.Priority != nil {
		existing["atpPriority"] = *changes.Priority
	}
	if changes.DistanceKm != nil {
		if *changes.DistanceKm < 0 {
			return nil, fmt.Errorf("api: distanceKm must be non-negative")
		}
		existing["distance"] = *changes.DistanceKm
		existing["distanceUnits"] = "Kilometers"
	}
	if changes.CTLTarget != nil {
		if *changes.CTLTarget < 0 {
			return nil, fmt.Errorf("api: ctlTarget must be non-negative")
		}
		existing["ctlTarget"] = *changes.CTLTarget
	}
	if changes.Description != nil {
		existing["description"] = *changes.Description
	}
	if changes.WorkoutIDs != nil {
		existing["workouts"] = changes.WorkoutIDs
	}

	var resp map[string]any
	putEndpoint := fmt.Sprintf("/fitness/v6/athletes/%d/event", athleteID)
	if err := s.client.do(ctx, "PUT", putEndpoint, existing, &resp); err != nil {
		return nil, err
	}
	if resp == nil {
		resp = existing
	}
	return resp, nil
}

// Delete permanently deletes an event.
// DELETE /fitness/v6/athletes/{athleteId}/event/{eventId}
func (s *EventsService) Delete(ctx context.Context, athleteID, eventID int) error {
	if err := validateAthleteID(athleteID); err != nil {
		return err
	}
	if eventID <= 0 {
		return fmt.Errorf("api: eventId must be positive")
	}
	endpoint := fmt.Sprintf("/fitness/v6/athletes/%d/event/%d", athleteID, eventID)
	return s.client.do(ctx, "DELETE", endpoint, nil, nil)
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
