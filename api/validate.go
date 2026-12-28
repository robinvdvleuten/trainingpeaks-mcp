package api

import (
	"fmt"
	"time"
)

// validateDateRange ensures dates are in YYYY-MM-DD form and startDate <= endDate
// before they are interpolated into request paths, so malformed input yields a
// clear error instead of an altered URL or silent empty results.
func validateDateRange(startDate, endDate string) error {
	start, err := time.Parse(time.DateOnly, startDate)
	if err != nil {
		return fmt.Errorf("invalid startDate %q: must be YYYY-MM-DD", startDate)
	}
	end, err := time.Parse(time.DateOnly, endDate)
	if err != nil {
		return fmt.Errorf("invalid endDate %q: must be YYYY-MM-DD", endDate)
	}
	if end.Before(start) {
		return fmt.Errorf("invalid date range: startDate %s is after endDate %s", startDate, endDate)
	}
	return nil
}

func validateAthleteID(athleteID int) error {
	if athleteID <= 0 {
		return fmt.Errorf("invalid athleteId %d: must be a positive integer", athleteID)
	}
	return nil
}
