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

	mux.HandleFunc("/users/v3/user", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"user": {"userId": 123}, "athletes": [{"athleteId": 456}]}`)
	})

	mux.HandleFunc("/fitness/v1/athletes/456/equipment", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		fmt.Fprint(w, `[
			{
				"equipmentId": 1,
				"athleteId": 456,
				"type": 1,
				"name": "Road Bike",
				"brand": "Trek",
				"model": "Domane",
				"retired": false,
				"isDefault": true,
				"startingDistance": 0,
				"actualDistance": 5000,
				"maxDistance": 50000
			},
			{
				"equipmentId": 2,
				"athleteId": 456,
				"type": 2,
				"name": "Running Shoes",
				"brand": "Nike",
				"retired": true,
				"isDefault": false,
				"startingDistance": 0,
				"actualDistance": 800,
				"maxDistance": 800
			}
		]`)
	})

	ctx := context.Background()
	equipment, err := client.Equipment.List(ctx)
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
		t.Errorf("First equipment type = %d, want 1 (bike)", equipment[0].Type)
	}
}

func TestEquipmentService_ListActive(t *testing.T) {
	t.Parallel()
	client, mux, teardown := setup(t)
	defer teardown()

	mux.HandleFunc("/users/v3/user", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"user": {"userId": 123}, "athletes": [{"athleteId": 456}]}`)
	})

	mux.HandleFunc("/fitness/v1/athletes/456/equipment", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `[
			{"equipmentId": 1, "athleteId": 456, "type": 1, "name": "Active Bike", "retired": false, "isDefault": true, "startingDistance": 0, "actualDistance": 0, "maxDistance": 0},
			{"equipmentId": 2, "athleteId": 456, "type": 2, "name": "Retired Shoes", "retired": true, "isDefault": false, "startingDistance": 0, "actualDistance": 0, "maxDistance": 0}
		]`)
	})

	ctx := context.Background()
	equipment, err := client.Equipment.ListActive(ctx)
	if err != nil {
		t.Fatalf("Equipment.ListActive returned error: %v", err)
	}

	if len(equipment) != 1 {
		t.Fatalf("Equipment.ListActive returned %d items, want 1 (only active)", len(equipment))
	}

	if equipment[0].Name != "Active Bike" {
		t.Errorf("Active equipment name = %s, want Active Bike", equipment[0].Name)
	}
}
