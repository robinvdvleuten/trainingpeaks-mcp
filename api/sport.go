package api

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

// attachSports derives the Sport name for each workout in the slice.
func attachSports(workouts []WorkoutSummary) {
	for i := range workouts {
		attachSport(&workouts[i])
	}
}

// attachSport derives the Sport name from the workout's workoutTypeValueId.
func attachSport(workout *WorkoutSummary) {
	if workout == nil {
		return
	}
	workout.Sport = sportFromTypeValue(workout.WorkoutTypeValueID)
}
