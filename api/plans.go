package api

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// PlansService handles training plan read and apply endpoints. Plans are the
// multi-week plans the user bought, was shared or wrote; they are separate
// from workout libraries and the ATP.
type PlansService struct {
	client *httpClient
}

// List retrieves the training plans the user has access to.
// GET /plans/v1/plans
func (s *PlansService) List(ctx context.Context) ([]map[string]any, error) {
	var plans []map[string]any
	if err := s.client.do(ctx, "GET", "/plans/v1/plans", nil, &plans); err != nil {
		return nil, err
	}
	return plans, nil
}

// Get retrieves one training plan, with its weekly duration and distance,
// planned time per sport and the user's applications of it.
// GET /plans/v1/plans/{planId}
func (s *PlansService) Get(ctx context.Context, planID int) (map[string]any, error) {
	if planID <= 0 {
		return nil, &Error{StatusCode: 400, Message: "planId must be a positive integer: call get_training_plans first"}
	}
	var plan map[string]any
	if err := s.client.do(ctx, "GET", fmt.Sprintf("/plans/v1/plans/%d", planID), nil, &plan); err != nil {
		return nil, err
	}
	return plan, nil
}

const planPeriodTypeID = 1000 // training-period annotation marker, not a workout

// GetWorkouts retrieves all workouts in a training plan.
// GET /plans/v1/plans/{planId}/workouts/{startDate}/{endDate}
func (s *PlansService) GetWorkouts(ctx context.Context, planID int) (time.Time, []map[string]any, error) {
	plan, err := s.Get(ctx, planID)
	if err != nil {
		return time.Time{}, nil, err
	}
	rawStart, _ := plan["startDate"].(string)
	if len(rawStart) < len(time.DateOnly) {
		return time.Time{}, nil, fmt.Errorf("api: plan %d has no startDate", planID)
	}
	sd, err := time.Parse(time.DateOnly, rawStart[:len(time.DateOnly)])
	if err != nil {
		return time.Time{}, nil, fmt.Errorf("api: invalid plan startDate %q: %w", rawStart, err)
	}
	days, _ := numberFromAny(plan["dayCount"])
	if days <= 0 {
		weeks, _ := numberFromAny(plan["weekCount"])
		days = weeks * 7
	}
	if days <= 0 {
		return time.Time{}, nil, fmt.Errorf("api: plan %d has no dayCount or weekCount", planID)
	}
	ed := sd.AddDate(0, 0, int(days)+1)
	var workouts []map[string]any
	endpoint := fmt.Sprintf("/plans/v1/plans/%d/workouts/%s/%s", planID, sd.Format(time.DateOnly), ed.Format(time.DateOnly))
	if err := s.client.do(ctx, "GET", endpoint, nil, &workouts); err != nil {
		return time.Time{}, nil, err
	}
	return sd, workouts, nil
}

// ApplyPlanResult summarizes a synthetic training plan application.
type ApplyPlanResult struct {
	PlanID         int    `json:"planId"`
	AthleteID      int    `json:"athleteId"`
	StartDate      string `json:"startDate"`
	Created        int    `json:"created"`
	Failed         int    `json:"failed"`
	SkippedPeriods int    `json:"skippedPeriods"`
	Total          int    `json:"total"`
	FirstError     string `json:"firstError,omitempty"`
}

// Apply copies each workout in a training plan onto the athlete's calendar
// starting at startDate (YYYY-MM-DD), preserving structure, description, and
// planned targets. Training-period annotation markers are skipped.
func (s *PlansService) Apply(ctx context.Context, athleteID, planID int, startDate string) (*ApplyPlanResult, error) {
	if err := validateAthleteID(athleteID); err != nil {
		return nil, err
	}
	targetStart, err := time.Parse(time.DateOnly, strings.TrimSpace(startDate))
	if err != nil {
		return nil, fmt.Errorf("api: invalid startDate %q: must be YYYY-MM-DD", startDate)
	}

	planStart, workouts, err := s.GetWorkouts(ctx, planID)
	if err != nil {
		return nil, err
	}

	res := &ApplyPlanResult{
		PlanID:    planID,
		AthleteID: athleteID,
		StartDate: targetStart.Format(time.DateOnly),
		Total:     len(workouts),
	}
	createEndpoint := fmt.Sprintf("/fitness/v6/athletes/%d/workouts", athleteID)

	for _, w := range workouts {
		tid := idOf(w, "workoutTypeValueId")
		if tid == planPeriodTypeID {
			res.SkippedPeriods++
			continue
		}
		wd, _ := w["workoutDay"].(string)
		if len(wd) < len(time.DateOnly) {
			res.Failed++
			continue
		}
		wDate, err := time.Parse(time.DateOnly, wd[:len(time.DateOnly)])
		if err != nil {
			res.Failed++
			continue
		}
		relDays := int(wDate.Sub(planStart).Hours() / 24)
		day := targetStart.AddDate(0, 0, relDays)

		title, _ := w["title"].(string)
		title = strings.TrimSpace(title)
		if title == "" {
			title = "Workout"
		}
		payload := map[string]any{
			"athleteId":           athleteID,
			"workoutDay":          day.Format(time.DateOnly) + "T00:00:00",
			"workoutTypeFamilyId": tid,
			"workoutTypeValueId":  tid,
			"title":               title,
		}
		for _, k := range []string{"totalTimePlanned", "description", "distancePlanned", "tssPlanned", "ifPlanned"} {
			if v, ok := w[k]; ok && v != nil {
				payload[k] = v
			}
		}
		if st, ok := w["structure"].(map[string]any); ok {
			if b, err := json.Marshal(st); err == nil {
				payload["structure"] = string(b)
			}
		}
		if err := s.client.do(ctx, "POST", createEndpoint, payload, nil); err != nil {
			res.Failed++
			if res.FirstError == "" {
				res.FirstError = err.Error()
			}
		} else {
			res.Created++
		}
	}
	if res.Created == 0 && res.Failed > 0 {
		return res, fmt.Errorf("api: failed to apply plan %d: %s", planID, res.FirstError)
	}
	return res, nil
}
