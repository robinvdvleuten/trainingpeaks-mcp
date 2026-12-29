package api

import (
	"context"
	"fmt"
	"strings"
	"time"
)

const workoutTypesCacheTTL = time.Hour

// CalendarService handles calendar operations.
type CalendarService struct {
	client *httpClient
}

// GetAvailability retrieves availability periods.
// GET /fitness/v1/athletes/{athleteId}/availability/{startDate}/{endDate}
func (s *CalendarService) GetAvailability(ctx context.Context, athleteID int, startDate, endDate string) ([]Availability, error) {
	if err := validateAthleteID(athleteID); err != nil {
		return nil, err
	}
	if err := validateDateRange(startDate, endDate); err != nil {
		return nil, err
	}
	var availability []Availability
	endpoint := fmt.Sprintf("/fitness/v1/athletes/%d/availability/%s/%s", athleteID, startDate, endDate)
	if err := s.client.do(ctx, "GET", endpoint, nil, &availability); err != nil {
		return nil, err
	}

	return availability, nil
}

// GetNotes retrieves calendar notes.
// GET /fitness/v1/athletes/{athleteId}/calendarNote/{startDate}/{endDate}
func (s *CalendarService) GetNotes(ctx context.Context, athleteID int, startDate, endDate string) ([]CalendarNote, error) {
	if err := validateAthleteID(athleteID); err != nil {
		return nil, err
	}
	if err := validateDateRange(startDate, endDate); err != nil {
		return nil, err
	}
	var notes []CalendarNote
	endpoint := fmt.Sprintf("/fitness/v1/athletes/%d/calendarNote/%s/%s", athleteID, startDate, endDate)
	if err := s.client.do(ctx, "GET", endpoint, nil, &notes); err != nil {
		return nil, err
	}

	return notes, nil
}

// GetNote retrieves a calendar note by ID.
// GET /fitness/v1/athletes/{athleteId}/calendarNote/{noteId}
func (s *CalendarService) GetNote(ctx context.Context, athleteID, noteID int) (*CalendarNote, error) {
	if err := validateAthleteID(athleteID); err != nil {
		return nil, err
	}
	var note CalendarNote
	endpoint := fmt.Sprintf("/fitness/v1/athletes/%d/calendarNote/%d", athleteID, noteID)
	if err := s.client.do(ctx, "GET", endpoint, nil, &note); err != nil {
		return nil, err
	}

	return &note, nil
}

// GetNoteComments retrieves comments for a calendar note.
// GET /fitness/v1/athletes/{athleteId}/calendarNote/{noteId}/comments
func (s *CalendarService) GetNoteComments(ctx context.Context, athleteID, noteID int) ([]map[string]any, error) {
	if err := validateAthleteID(athleteID); err != nil {
		return nil, err
	}
	var comments []map[string]any
	endpoint := fmt.Sprintf("/fitness/v1/athletes/%d/calendarNote/%d/comments", athleteID, noteID)
	if err := s.client.do(ctx, "GET", endpoint, nil, &comments); err != nil {
		return nil, err
	}

	return comments, nil
}

// GetATP retrieves Annual Training Plan entries.
// GET /fitness/v1/athletes/{athleteId}/atp/{startDate}/{endDate}
func (s *CalendarService) GetATP(ctx context.Context, athleteID int, startDate, endDate string) ([]map[string]any, error) {
	if err := validateAthleteID(athleteID); err != nil {
		return nil, err
	}
	if err := validateDateRange(startDate, endDate); err != nil {
		return nil, err
	}
	var atp []map[string]any
	endpoint := fmt.Sprintf("/fitness/v1/athletes/%d/atp/%s/%s", athleteID, startDate, endDate)
	if err := s.client.do(ctx, "GET", endpoint, nil, &atp); err != nil {
		return nil, err
	}

	return atp, nil
}

// GetWorkoutTypes retrieves workout types (cached for 1 hour).
// GET /fitness/v6/workouttypes
func (s *CalendarService) GetWorkoutTypes(ctx context.Context) ([]WorkoutType, error) {
	var types []WorkoutType
	if err := s.client.getCached(ctx, "/fitness/v6/workouttypes", workoutTypesCacheTTL, &types); err != nil {
		return nil, err
	}

	return types, nil
}

// Availability represents an availability period.
type Availability struct {
	ID                  int     `json:"id"`
	PersonID            int     `json:"personId"`
	StartDate           string  `json:"startDate"`
	EndDate             string  `json:"endDate"`
	Type                int     `json:"type"`
	Description         *string `json:"description,omitempty"`
	Reason              *string `json:"reason,omitempty"`
	LimitedAvailability bool    `json:"limitedAvailability"`
	AvailableSportTypes []int   `json:"availableSportTypes,omitempty"`
}

// CalendarNote represents a calendar note.
type CalendarNote struct {
	ID           int     `json:"id"`
	AthleteID    int     `json:"athleteId"`
	NoteDate     string  `json:"noteDate"`
	Title        string  `json:"title"`
	Description  *string `json:"description,omitempty"`
	IsHidden     bool    `json:"isHidden"`
	CreatedDate  string  `json:"createdDate"`
	ModifiedDate string  `json:"modifiedDate"`
}

// WorkoutType represents a workout type.
type WorkoutType struct {
	ID       int              `json:"id"`
	Name     string           `json:"name"`
	SubTypes []WorkoutSubType `json:"subTypes"`
}

// WorkoutSubType represents a workout subtype.
type WorkoutSubType struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

// CreateNote creates a calendar note.
// POST /fitness/v1/athletes/{athleteId}/calendarNote
func (s *CalendarService) CreateNote(ctx context.Context, athleteID int, date, title, description string) (map[string]any, error) {
	if err := validateAthleteID(athleteID); err != nil {
		return nil, err
	}
	if err := validateDateRange(date, date); err != nil {
		return nil, err
	}
	title = strings.TrimSpace(title)
	if title == "" {
		return nil, fmt.Errorf("api: title must not be empty")
	}
	body := map[string]any{
		"athleteId": athleteID,
		"noteDate":  date + "T00:00:00",
		"title":     title,
	}
	if description != "" {
		body["description"] = description
	}
	var resp map[string]any
	endpoint := fmt.Sprintf("/fitness/v1/athletes/%d/calendarNote", athleteID)
	err := s.client.do(ctx, "POST", endpoint, body, &resp)
	return resp, err
}

// NoteChanges holds the calendar note fields to change; nil fields are kept.
type NoteChanges struct {
	Title       *string
	Description *string
	Date        *string // YYYY-MM-DD
	IsHidden    *bool
}

// UpdateNote changes fields of a calendar note. TrainingPeaks replaces the
// whole note on PUT, so the note is read as a raw document and only the given
// fields are changed; a typed read would drop fields CalendarNote lacks.
// GET + PUT /fitness/v1/athletes/{athleteId}/calendarNote/{noteId}
func (s *CalendarService) UpdateNote(ctx context.Context, athleteID, noteID int, changes NoteChanges) (map[string]any, error) {
	if err := validateAthleteID(athleteID); err != nil {
		return nil, err
	}
	if changes == (NoteChanges{}) {
		return nil, fmt.Errorf("api: give at least one of title, description, date, isHidden")
	}
	if changes.Date != nil {
		if err := validateDateRange(*changes.Date, *changes.Date); err != nil {
			return nil, err
		}
	}
	endpoint := fmt.Sprintf("/fitness/v1/athletes/%d/calendarNote/%d", athleteID, noteID)
	var note map[string]any
	if err := s.client.do(ctx, "GET", endpoint, nil, &note); err != nil {
		return nil, err
	}
	if changes.Title != nil {
		note["title"] = strings.TrimSpace(*changes.Title)
	}
	if changes.Description != nil {
		note["description"] = *changes.Description
	}
	if changes.Date != nil {
		note["noteDate"] = *changes.Date + "T00:00:00"
	}
	if changes.IsHidden != nil {
		note["isHidden"] = *changes.IsHidden
	}
	var resp map[string]any
	if err := s.client.do(ctx, "PUT", endpoint, note, &resp); err != nil {
		return nil, err
	}
	if resp == nil {
		resp = note
	}
	return resp, nil
}

// DeleteNote permanently deletes a calendar note.
// DELETE /fitness/v1/athletes/{athleteId}/calendarNote/{noteId}
func (s *CalendarService) DeleteNote(ctx context.Context, athleteID, noteID int) error {
	if err := validateAthleteID(athleteID); err != nil {
		return err
	}
	if noteID <= 0 {
		return fmt.Errorf("api: noteId must be positive")
	}
	endpoint := fmt.Sprintf("/fitness/v1/athletes/%d/calendarNote/%d", athleteID, noteID)
	return s.client.do(ctx, "DELETE", endpoint, nil, nil)
}

// AddNoteComment appends a comment to a calendar note. TrainingPeaks uses PUT
// here even though each call adds a comment.
// PUT /fitness/v1/athletes/{athleteId}/calendarNote/{noteId}/comment
func (s *CalendarService) AddNoteComment(ctx context.Context, athleteID, noteID int, comment string) (map[string]any, error) {
	if err := validateAthleteID(athleteID); err != nil {
		return nil, err
	}
	comment = strings.TrimSpace(comment)
	if comment == "" {
		return nil, fmt.Errorf("api: comment must not be empty")
	}
	var resp map[string]any
	endpoint := fmt.Sprintf("/fitness/v1/athletes/%d/calendarNote/%d/comment", athleteID, noteID)
	err := s.client.do(ctx, "PUT", endpoint, map[string]string{"Comment": comment}, &resp)
	return resp, err
}

// NewAvailability describes an availability block to create. When Limited is
// set, SportTypeIDs lists the sports that remain available.
type NewAvailability struct {
	StartDate    string // YYYY-MM-DD
	EndDate      string // YYYY-MM-DD
	Limited      bool
	SportTypeIDs []int
	Description  string
}

// CreateAvailability blocks a date range, fully or limited to some sports.
// POST /fitness/v1/athletes/{athleteId}/availability
func (s *CalendarService) CreateAvailability(ctx context.Context, athleteID int, a NewAvailability) (map[string]any, error) {
	if err := validateAthleteID(athleteID); err != nil {
		return nil, err
	}
	if err := validateDateRange(a.StartDate, a.EndDate); err != nil {
		return nil, err
	}
	availabilityType := 1 // unavailable
	if a.Limited {
		availabilityType = 2
	}
	body := map[string]any{
		"personId":  athleteID,
		"startDate": a.StartDate + "T00:00:00",
		"endDate":   a.EndDate + "T00:00:00",
		"type":      availabilityType,
		// "Other" is the only reason value the reference verified live.
		"reason": "Other",
	}
	if a.Description != "" {
		body["description"] = a.Description
	}
	if a.Limited && len(a.SportTypeIDs) > 0 {
		body["availableSportTypes"] = a.SportTypeIDs
	}
	var resp map[string]any
	endpoint := fmt.Sprintf("/fitness/v1/athletes/%d/availability", athleteID)
	err := s.client.do(ctx, "POST", endpoint, body, &resp)
	return resp, err
}

// DeleteAvailability removes an availability block.
// DELETE /fitness/v1/athletes/{athleteId}/availability/{availabilityId}
func (s *CalendarService) DeleteAvailability(ctx context.Context, athleteID, availabilityID int) error {
	if err := validateAthleteID(athleteID); err != nil {
		return err
	}
	endpoint := fmt.Sprintf("/fitness/v1/athletes/%d/availability/%d", athleteID, availabilityID)
	return s.client.do(ctx, "DELETE", endpoint, nil, nil)
}
