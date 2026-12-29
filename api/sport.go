package api

import "strings"

// workoutTypeValueToSport maps a TrainingPeaks base-sport id
// (workoutTypeValueId) to a human-readable sport name.
//
// The /fitness/v6 workout endpoints (list and single) do not return the legacy
// workoutTypeFamilyId field; the base sport is carried in workoutTypeValueId
// (any specific subtype lives separately in workoutSubTypeId). Without this
// mapping the workout tools would only expose the opaque integer. The ids match
// the families returned by /fitness/v6/workouttypes.
var workoutTypeValueToSport = map[int]string{
	1:   "Swim",
	2:   "Bike",
	3:   "Run",
	4:   "Brick",
	5:   "Crosstrain",
	6:   "Race",
	7:   "DayOff",
	8:   "MtnBike",
	9:   "Strength",
	10:  "Custom",
	11:  "XCSki",
	12:  "Rowing",
	13:  "Walk",
	29:  "Strength", // newer Strength family (Mobility/Yoga/etc. subtypes)
	100: "Other",
}

// sportFromTypeValue resolves a base-sport name from a workoutTypeValueId.
// Returns nil for a nil id or an id not present in the mapping.
func sportFromTypeValue(valueID *int) *string {
	if valueID == nil {
		return nil
	}
	name, ok := workoutTypeValueToSport[*valueID]
	if !ok {
		return nil
	}
	return &name
}

// sportNameToTypeValue maps lowercase sport names to their TrainingPeaks
// workoutTypeValueId (which equals workoutTypeFamilyId for base sports).
var sportNameToTypeValue = map[string]int{
	"swim":       1,
	"bike":       2,
	"run":        3,
	"brick":      4,
	"crosstrain": 5,
	"race":       6,
	"dayoff":     7,
	"mtnbike":    8,
	"strength":   9,
	"custom":     10,
	"xcski":      11,
	"rowing":     12,
	"walk":       13,
	"other":      100,
}

// SportTypeID resolves a case-insensitive sport name (e.g. "Bike", "Run")
// to its TrainingPeaks base sport ID (workoutTypeFamilyId / workoutTypeValueId).
func SportTypeID(sport string) (int, bool) {
	id, ok := sportNameToTypeValue[strings.ToLower(strings.TrimSpace(sport))]
	return id, ok
}
