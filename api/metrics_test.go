package api

import (
	"context"
	"fmt"
	"net/http"
	"testing"
)

func TestMetricsService_GetConsolidatedTimedMetrics(t *testing.T) {
	t.Parallel()
	client, mux, teardown := setup(t)
	defer teardown()

	mux.HandleFunc("/metrics/v3/athletes/456/consolidatedtimedmetrics/2025-01-01/2025-01-07", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		fmt.Fprint(w, `[{"date": "2025-01-01", "weight": 70.5}]`)
	})

	ctx := context.Background()
	metrics, err := client.Metrics.GetConsolidatedTimedMetrics(ctx, 456, "2025-01-01", "2025-01-07")
	if err != nil {
		t.Fatalf("Metrics.GetConsolidatedTimedMetrics returned error: %v", err)
	}

	if len(metrics) != 1 || metrics[0]["weight"] != 70.5 {
		t.Errorf("metrics = %#v, want one raw metrics item", metrics)
	}
}

func TestMetricsService_GetNutrition(t *testing.T) {
	t.Parallel()
	client, mux, teardown := setup(t)
	defer teardown()

	mux.HandleFunc("/fitness/v1/athletes/456/nutrition/2025-01-01/2025-01-07", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		fmt.Fprint(w, `[{"date": "2025-01-01", "calories": 2500}]`)
	})

	ctx := context.Background()
	nutrition, err := client.Metrics.GetNutrition(ctx, 456, "2025-01-01", "2025-01-07")
	if err != nil {
		t.Fatalf("Metrics.GetNutrition returned error: %v", err)
	}

	if len(nutrition) != 1 || nutrition[0]["calories"] != float64(2500) {
		t.Errorf("nutrition = %#v, want one raw nutrition item", nutrition)
	}
}
