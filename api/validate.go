package api

import (
	"fmt"
	"time"
)

// validateDateRange ensures dates are in YYYY-MM-DD form before they are
// interpolated into request paths, so malformed input yields a clear error
// instead of an altered URL and an opaque upstream failure.
func validateDateRange(startDate, endDate string) error {
	for _, date := range []string{startDate, endDate} {
		if _, err := time.Parse(time.DateOnly, date); err != nil {
			return fmt.Errorf("invalid date %q: must be YYYY-MM-DD", date)
		}
	}
	return nil
}

func validateAthleteID(athleteID int) error {
	if athleteID <= 0 {
		return fmt.Errorf("invalid athleteId %d: call get_profile first and use the returned athleteId", athleteID)
	}
	return nil
}
