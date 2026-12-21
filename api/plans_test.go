package api

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"testing"
)

// Keys mirror live /plans/v1/plans responses.
func TestPlansService_List(t *testing.T) {
	t.Parallel()
	client, mux, teardown := setup(t)
	defer teardown()

	mux.HandleFunc("/plans/v1/plans", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		fmt.Fprint(w, `[{"planId": 576810, "title": "Marathon Base", "author": "Coach", "weekCount": 20, "dayCount": 140, "workoutCount": 96, "startDate": "2021-01-04T00:00:00", "isDynamic": false}]`)
	})

	plans, err := client.Plans.List(context.Background())
	if err != nil {
		t.Fatalf("Plans.List returned error: %v", err)
	}
	if len(plans) != 1 || plans[0]["title"] != "Marathon Base" || plans[0]["weekCount"] != float64(20) {
		t.Errorf("plans = %#v, want one raw plan", plans)
	}
}

func TestPlansService_Get(t *testing.T) {
	t.Parallel()
	client, mux, teardown := setup(t)
	defer teardown()

	mux.HandleFunc("/plans/v1/plans/576810", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		fmt.Fprint(w, `{"planId": 576810, "title": "Marathon Base", "trainingDurationByWeek": [4.5, 5.25], "trainingDistanceByWeek": [42000, 48500.5], "plannedWorkoutTypeDurations": [{"workoutTypeId": 3, "duration": 9.75, "distance": 90500.5}], "planApplications": []}`)
	})

	plan, err := client.Plans.Get(context.Background(), 576810)
	if err != nil {
		t.Fatalf("Plans.Get returned error: %v", err)
	}
	if weeks, _ := plan["trainingDurationByWeek"].([]any); len(weeks) != 2 {
		t.Errorf("plan = %#v, want the raw plan with its weekly durations", plan)
	}
}

func TestPlansService_Get_RejectsNonPositiveID(t *testing.T) {
	t.Parallel()
	client, _, teardown := setup(t)
	defer teardown()

	_, err := client.Plans.Get(context.Background(), 0)
	var apiErr *Error
	if !errors.As(err, &apiErr) || apiErr.StatusCode != 400 {
		t.Errorf("Plans.Get(0) error = %v, want a 400 *Error", err)
	}
}
