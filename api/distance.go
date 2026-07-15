package api

import "strings"

const kmPerMile = 1.609344

// distanceKm computes a canonical distance in kilometres from TrainingPeaks'
// raw distance value and its (often inconsistent) distanceUnits string.
//
// TP returns the same race differently across athletes: (50000, "Meters"),
// (50, "Kilometers"), (50000, "") or (50, nil). Unit strings are matched
// case-insensitively. When units are blank or missing, a value >= 1000 is
// assumed to be metres (no real-world event is >= 1000 km); otherwise the value
// is treated as already being in kilometres.
func distanceKm(distance *float64, units *string) *float64 {
	if distance == nil {
		return nil
	}
	value := *distance
	u := ""
	if units != nil {
		u = strings.ToLower(strings.TrimSpace(*units))
	}

	var km float64
	switch u {
	case "meters", "metres", "meter", "metre", "m":
		km = value / 1000.0
	case "miles", "mile", "mi":
		km = value * kmPerMile
	case "kilometers", "kilometres", "kilometer", "kilometre", "km":
		km = value
	case "":
		if value >= 1000 {
			// Blank units with a large value: assume metres (best-effort guess).
			km = value / 1000.0
		} else {
			km = value
		}
	default:
		km = value
	}
	return &km
}

// attachDistanceKm derives the DistanceKm field for a single event.
func attachDistanceKm(event *RaceEvent) {
	if event == nil {
		return
	}
	event.DistanceKm = distanceKm(event.Distance, event.DistanceUnits)
}

// attachDistancesKm derives the DistanceKm field for each event in the slice.
func attachDistancesKm(events []RaceEvent) {
	for i := range events {
		attachDistanceKm(&events[i])
	}
}
