package api

import (
	"context"
	"fmt"
)

// PlansService handles training plan read endpoints. Plans are the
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
