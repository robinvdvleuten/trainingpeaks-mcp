package api

import (
	"context"
	"fmt"
	"strconv"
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

	var raw any
	if err := s.client.do(ctx, "POST", endpoint, body, &raw); err != nil {
		return nil, err
	}

	data := PerformanceDataResponse{}
	switch v := raw.(type) {
	case []any:
		for _, item := range v {
			if m, ok := item.(map[string]any); ok {
				data.Data = append(data.Data, performanceDataPointFromMap(m))
			}
		}
	case map[string]any:
		if items, ok := v["data"].([]any); ok {
			for _, item := range items {
				if m, ok := item.(map[string]any); ok {
					data.Data = append(data.Data, performanceDataPointFromMap(m))
				}
			}
		}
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

func performanceDataPointFromMap(m map[string]any) PerformanceDataPoint {
	point := PerformanceDataPoint{
		CTL:        optionalFloat(m["ctl"]),
		ATL:        optionalFloat(m["atl"]),
		TSB:        optionalFloat(m["tsb"]),
		TSSActual:  optionalFloat(m["tssActual"]),
		TSSPlanned: optionalFloat(m["tssPlanned"]),
		IFActual:   optionalFloat(m["ifActual"]),
		IFPlanned:  optionalFloat(m["ifPlanned"]),
	}
	if workoutDay, ok := m["workoutDay"].(string); ok {
		point.WorkoutDay = workoutDay
	}
	return point
}

func optionalFloat(v any) *float64 {
	switch value := v.(type) {
	case nil:
		return nil
	case float64:
		return &value
	case string:
		if value == "" || value == "NaN" {
			return nil
		}
		parsed, err := strconv.ParseFloat(value, 64)
		if err != nil {
			return nil
		}
		return &parsed
	default:
		return nil
	}
}
