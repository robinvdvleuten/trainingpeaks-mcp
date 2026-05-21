package api

import (
	"testing"
)

func TestUser_Marshal(t *testing.T) {
	t.Parallel()

	testJSONMarshal(t, &User{}, `{"id":0,"athleteId":0,"email":"","firstName":"","lastName":""}`)

	u := &User{
		ID:        123,
		AthleteID: 456,
		Email:     "john@example.com",
		FirstName: "John",
		LastName:  "Doe",
	}
	want := `{"id":123,"athleteId":456,"email":"john@example.com","firstName":"John","lastName":"Doe"}`
	testJSONMarshal(t, u, want)
}

func TestWorkoutSummary_Marshal(t *testing.T) {
	t.Parallel()

	w := &WorkoutSummary{
		WorkoutID:  1001,
		AthleteID:  456,
		WorkoutDay: "2025-01-15",
		UserTags:   Ptr("Run"),
	}
	want := `{"workoutId":1001,"athleteId":456,"workoutDay":"2025-01-15","isItAnOr":false,"hasPrivateWorkoutNoteForCaller":false,"unreadCommentCount":0,"userTags":"Run"}`
	testJSONMarshal(t, w, want)
}

func TestPerformanceDataResponse_Marshal(t *testing.T) {
	t.Parallel()

	m := &PerformanceDataResponse{
		Data: []PerformanceDataPoint{{
			WorkoutDay: "2025-01-15T00:00:00",
			CTL:        Ptr(50.5),
			ATL:        Ptr(45.2),
			TSB:        Ptr(5.3),
		}},
	}
	want := `{"data":[{"workoutDay":"2025-01-15T00:00:00","ctl":50.5,"atl":45.2,"tsb":5.3,"tssActual":null,"tssPlanned":null,"ifActual":null,"ifPlanned":null}]}`
	testJSONMarshal(t, m, want)
}

func TestPeakData_Marshal(t *testing.T) {
	t.Parallel()

	p := &PeakData{
		Type:  "power5min",
		Value: 350,
		Unit:  "watts",
	}
	want := `{"type":"power5min","value":350,"unit":"watts"}`
	testJSONMarshal(t, p, want)
}

func TestEquipment_Marshal(t *testing.T) {
	t.Parallel()

	e := &Equipment{
		EquipmentID:      1,
		AthleteID:        456,
		Type:             1,
		Name:             "Road Bike",
		Retired:          false,
		IsDefault:        true,
		StartingDistance: 0,
		ActualDistance:   5000,
		MaxDistance:      50000,
	}
	want := `{"equipmentId":1,"athleteId":456,"type":1,"name":"Road Bike","retired":false,"isDefault":true,"startingDistance":0,"actualDistance":5000,"maxDistance":50000}`
	testJSONMarshal(t, e, want)
}

func TestRaceEvent_Marshal(t *testing.T) {
	t.Parallel()

	e := &RaceEvent{
		ID:        1001,
		PersonID:  456,
		EventDate: "2025-04-15",
		Name:      "Boston Marathon",
		EventType: "Race",
		IsHidden:  false,
		IsLocked:  false,
	}
	want := `{"id":1001,"personId":456,"eventDate":"2025-04-15","name":"Boston Marathon","eventType":"Race","isHidden":false,"isLocked":false}`
	testJSONMarshal(t, e, want)
}

func TestZone_Marshal(t *testing.T) {
	t.Parallel()

	z := &Zone{
		Label:   "Zone 2",
		Minimum: 130,
		Maximum: 150,
	}
	want := `{"label":"Zone 2","minimum":130,"maximum":150}`
	testJSONMarshal(t, z, want)
}

func TestAvailability_Marshal(t *testing.T) {
	t.Parallel()

	a := &Availability{
		ID:                  1,
		PersonID:            456,
		StartDate:           "2025-01-10",
		EndDate:             "2025-01-12",
		Type:                1,
		LimitedAvailability: true,
	}
	want := `{"id":1,"personId":456,"startDate":"2025-01-10","endDate":"2025-01-12","type":1,"limitedAvailability":true}`
	testJSONMarshal(t, a, want)
}

func TestCalendarNote_Marshal(t *testing.T) {
	t.Parallel()

	n := &CalendarNote{
		ID:           1,
		AthleteID:    456,
		NoteDate:     "2025-01-15",
		Title:        "Coach Note",
		IsHidden:     false,
		CreatedDate:  "2025-01-10T10:00:00Z",
		ModifiedDate: "2025-01-10T10:00:00Z",
	}
	want := `{"id":1,"athleteId":456,"noteDate":"2025-01-15","title":"Coach Note","isHidden":false,"createdDate":"2025-01-10T10:00:00Z","modifiedDate":"2025-01-10T10:00:00Z"}`
	testJSONMarshal(t, n, want)
}

func TestWorkoutType_Marshal(t *testing.T) {
	t.Parallel()

	wt := &WorkoutType{
		ID:   2,
		Name: "Bike",
		SubTypes: []WorkoutSubType{
			{ID: 201, Name: "Road"},
			{ID: 202, Name: "Mountain"},
		},
	}
	want := `{"id":2,"name":"Bike","subTypes":[{"id":201,"name":"Road"},{"id":202,"name":"Mountain"}]}`
	testJSONMarshal(t, wt, want)
}
