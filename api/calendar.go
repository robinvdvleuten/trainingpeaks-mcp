package api

import (
	"context"
	"fmt"
)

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

// GetWorkoutTypes retrieves workout types.
// GET /fitness/v6/workouttypes
func (s *CalendarService) GetWorkoutTypes(ctx context.Context) ([]WorkoutType, error) {
	var types []WorkoutType
	if err := s.client.do(ctx, "GET", "/fitness/v6/workouttypes", nil, &types); err != nil {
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
