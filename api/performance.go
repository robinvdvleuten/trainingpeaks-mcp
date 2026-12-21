package api

import (
	"context"
	"encoding/json"
	"fmt"
)

// PerformanceService handles performance metrics (CTL/ATL/TSB).
type PerformanceService struct {
	client *httpClient
}

// GetData retrieves performance metrics for a date range.
// A nil opts uses the default ATL/CTL constants.
// POST /fitness/v1/athletes/{athleteId}/reporting/performancedata/{startDate}/{endDate}
func (s *PerformanceService) GetData(ctx context.Context, athleteID int, startDate, endDate string, opts *PerformanceDataOptions) (*PerformanceDataResponse, error) {
	if err := validateAthleteID(athleteID); err != nil {
		return nil, err
	}
	if err := validateDateRange(startDate, endDate); err != nil {
		return nil, err
	}
	endpoint := fmt.Sprintf("/fitness/v1/athletes/%d/reporting/performancedata/%s/%s", athleteID, startDate, endDate)
	atlConstant, ctlConstant := 7, 42
	if opts != nil {
		if opts.ATLConstant > 0 {
			atlConstant = opts.ATLConstant
		}
		if opts.CTLConstant > 0 {
			ctlConstant = opts.CTLConstant
		}
	}
	body := performanceDataRequest{
		ATLConstant:  atlConstant,
		ATLStart:     0,
		CTLConstant:  ctlConstant,
		CTLStart:     0,
		WorkoutTypes: []int{},
	}

	var data PerformanceDataResponse
	if err := s.client.do(ctx, "POST", endpoint, body, &data.Data); err != nil {
		return nil, err
	}

	return &data, nil
}

// PerformanceDataOptions configures the TrainingPeaks performance data request.
type PerformanceDataOptions struct {
	ATLConstant int
	CTLConstant int
}

type performanceDataRequest struct {
	ATLConstant  int   `json:"atlConstant"`
	ATLStart     int   `json:"atlStart"`
	CTLConstant  int   `json:"ctlConstant"`
	CTLStart     int   `json:"ctlStart"`
	WorkoutTypes []int `json:"workoutTypes"`
}

// PerformanceDataResponse represents the performance data endpoint payload.
type PerformanceDataResponse struct {
	Data []PerformanceDataPoint `json:"data"`
}

// PerformanceDataPoint contains one day of TrainingPeaks performance metrics.
// Missing, null, or NaN values are represented as nil; values are never estimated.
type PerformanceDataPoint struct {
	WorkoutDay string   `json:"workoutDay"`
	CTL        *float64 `json:"ctl"`
	ATL        *float64 `json:"atl"`
	TSB        *float64 `json:"tsb"`
	TSSActual  *float64 `json:"tssActual"`
	TSSPlanned *float64 `json:"tssPlanned"`
	IFActual   *float64 `json:"ifActual"`
	IFPlanned  *float64 `json:"ifPlanned"`
}

// UnmarshalJSON reads each metric leniently: TrainingPeaks may send a metric
// as null, a number, a numeric string or "NaN", and anything but a finite
// number is reported as unavailable.
func (p *PerformanceDataPoint) UnmarshalJSON(data []byte) error {
	var m map[string]any
	if err := json.Unmarshal(data, &m); err != nil {
		return err
	}
	*p = PerformanceDataPoint{
		WorkoutDay: stringFromAny(m["workoutDay"]),
		CTL:        floatPtrFromAny(m["ctl"]),
		ATL:        floatPtrFromAny(m["atl"]),
		TSB:        floatPtrFromAny(m["tsb"]),
		TSSActual:  floatPtrFromAny(m["tssActual"]),
		TSSPlanned: floatPtrFromAny(m["tssPlanned"]),
		IFActual:   floatPtrFromAny(m["ifActual"]),
		IFPlanned:  floatPtrFromAny(m["ifPlanned"]),
	}
	return nil
}
