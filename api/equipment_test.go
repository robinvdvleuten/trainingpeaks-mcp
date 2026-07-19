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
		// Keys and value shapes copied verbatim from a real
		// GET /fitness/v1/athletes/{id}/equipment response (see
		// captures/README.md). The live API uses "type" and
		// "actualDistance" — NOT "equipmentType"/"distance" — and returns
		// accrued distance as a large decimal float.
		fmt.Fprint(w, `[
			{
				"equipmentId": 836975,
				"athleteId": 456,
				"type": 1,
				"name": "Canyon Grail CF SL 7",
				"notes": null,
				"brand": "Canyon",
				"model": "Grail CF SL 7",
				"dateOfPurchase": "2024-06-24T00:00:00",
				"retired": false,
				"retiredDate": null,
				"isDefault": false,
				"startingDistance": 0.0,
				"actualDistance": 951984.8428955078,
				"maxDistance": 0.0,
				"wheels": "DT Swiss",
				"crankLengthMillimeters": 175.0
			},
			{
				"equipmentId": 1146866,
				"athleteId": 456,
				"type": 2,
				"name": "Saucony Endorphin Speed 4",
				"notes": null,
				"brand": "Saucony",
				"model": "Endorphin Speed 4",
				"dateOfPurchase": "2024-08-14T00:00:00",
				"retired": true,
				"retiredDate": "2025-07-22T00:00:00",
				"isDefault": false,
				"startingDistance": 0.0,
				"actualDistance": 305464.51953125,
				"maxDistance": 700000.0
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

	if equipment[0].Name != "Canyon Grail CF SL 7" {
		t.Errorf("First equipment name = %s, want Canyon Grail CF SL 7", equipment[0].Name)
	}
	// TrainingPeaks returns the equipment kind under the "type" key, not
	// "equipmentType"; a wrong key silently yields 0.
	if equipment[0].Type != 1 {
		t.Errorf("First equipment type = %d, want 1 (bike); check the type json key", equipment[0].Type)
	}
	// TrainingPeaks returns accrued distance under the "actualDistance" key
	// (a large decimal float), not "distance"; a wrong key silently yields 0.
	if equipment[0].ActualDistance != 951984.8428955078 {
		t.Errorf("First equipment ActualDistance = %v, want 951984.84; check the actualDistance json key", equipment[0].ActualDistance)
	}
	// TrainingPeaks returns crank length as a JSON number that can carry a
	// decimal (e.g. 175.0), so the field must decode as a float, not an int.
	if equipment[0].CrankLengthMillimeters == nil || *equipment[0].CrankLengthMillimeters != 175.0 {
		t.Errorf("First equipment crankLength = %v, want 175", equipment[0].CrankLengthMillimeters)
	}
}
