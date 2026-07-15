package api

import (
	"context"
	"fmt"
	"net/http"
	"testing"
)

func TestEquipmentService_List(t *testing.T) {
	t.Parallel()
	client, mux, teardown := setup(t)
	defer teardown()

	mux.HandleFunc("/fitness/v1/athletes/456/equipment", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		fmt.Fprint(w, `[
			{
				"equipmentId": 1,
				"athleteId": 456,
				"equipmentType": 1,
				"name": "Road Bike",
				"brand": "Trek",
				"model": "Domane",
				"retired": false,
				"isDefault": true,
				"startingDistance": 0,
				"distance": 5000,
				"maxDistance": 50000,
				"crankLengthMillimeters": 175.0
			},
			{
				"equipmentId": 2,
				"athleteId": 456,
				"equipmentType": 2,
				"name": "Running Shoes",
				"brand": "Nike",
				"retired": true,
				"isDefault": false,
				"startingDistance": 0,
				"distance": 800,
				"maxDistance": 800
			}
		]`)
	})

	ctx := context.Background()
	equipment, err := client.Equipment.List(ctx, 456)
	if err != nil {
		t.Fatalf("Equipment.List returned error: %v", err)
	}

	if len(equipment) != 2 {
		t.Fatalf("Equipment.List returned %d items, want 2", len(equipment))
	}

	if equipment[0].Name != "Road Bike" {
		t.Errorf("First equipment name = %s, want Road Bike", equipment[0].Name)
	}
	if equipment[0].Type != 1 {
		t.Errorf("First equipment type = %d, want 1 (bike); check the equipmentType json key", equipment[0].Type)
	}
	// TrainingPeaks returns accrued distance under the "distance" key, not
	// "actualDistance"; a wrong key silently yields 0.
	if equipment[0].ActualDistance != 5000 {
		t.Errorf("First equipment ActualDistance = %v, want 5000; check the distance json key", equipment[0].ActualDistance)
	}
	// TrainingPeaks returns crank length as a JSON number that can carry a
	// decimal (e.g. 175.0), so the field must decode as a float, not an int.
	if equipment[0].CrankLengthMillimeters == nil || *equipment[0].CrankLengthMillimeters != 175.0 {
		t.Errorf("First equipment crankLength = %v, want 175", equipment[0].CrankLengthMillimeters)
	}
}
