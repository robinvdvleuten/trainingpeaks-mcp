package api

import (
	"context"
	"fmt"
	"net/http"
	"testing"
)

func TestSettingsService_Get(t *testing.T) {
	t.Parallel()
	client, mux, teardown := setup(t)
	defer teardown()

	mux.HandleFunc("/users/v3/user", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"user": {"userId": 123}, "athletes": [{"athleteId": 456}]}`)
	})

	mux.HandleFunc("/fitness/v1/athletes/456/settings", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		fmt.Fprint(w, `{
			"athleteId": 456,
			"userName": "johndoe",
			"email": "john@example.com",
			"firstName": "John",
			"lastName": "Doe",
			"gender": "Male",
			"birthday": "1990-01-15",
			"age": 35,
			"units": 1,
			"timeZone": "America/New_York",
			"heartRateZones": [
				{
					"threshold": 170,
					"maximumHeartRate": 190,
					"restingHeartRate": 50,
					"calculationMethod": 1,
					"workoutTypeId": 2,
					"zones": [
						{"label": "Zone 1", "minimum": 100, "maximum": 130},
						{"label": "Zone 2", "minimum": 130, "maximum": 150}
					]
				}
			],
			"powerZones": [
				{
					"threshold": 280,
					"calculationMethod": 1,
					"workoutTypeId": 2,
					"zones": [
						{"label": "Zone 1", "minimum": 0, "maximum": 150},
						{"label": "Zone 2", "minimum": 150, "maximum": 200}
					]
				}
			],
			"speedZones": []
		}`)
	})

	ctx := context.Background()
	settings, err := client.Settings.Get(ctx)
	if err != nil {
		t.Fatalf("Settings.Get returned error: %v", err)
	}

	if settings.AthleteID != 456 {
		t.Errorf("AthleteID = %d, want 456", settings.AthleteID)
	}
	if settings.UserName != "johndoe" {
		t.Errorf("UserName = %s, want johndoe", settings.UserName)
	}
	if settings.TimeZone != "America/New_York" {
		t.Errorf("TimeZone = %s, want America/New_York", settings.TimeZone)
	}
	if len(settings.HeartRateZones) != 1 {
		t.Errorf("HeartRateZones count = %d, want 1", len(settings.HeartRateZones))
	}
	if len(settings.PowerZones) != 1 {
		t.Errorf("PowerZones count = %d, want 1", len(settings.PowerZones))
	}
}

func TestSettingsService_GetTrainingZones(t *testing.T) {
	t.Parallel()
	client, mux, teardown := setup(t)
	defer teardown()

	mux.HandleFunc("/users/v3/user", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"user": {"userId": 123}, "athletes": [{"athleteId": 456}]}`)
	})

	mux.HandleFunc("/fitness/v1/athletes/456/settings", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{
			"athleteId": 456,
			"userName": "johndoe",
			"email": "john@example.com",
			"firstName": "John",
			"lastName": "Doe",
			"units": 1,
			"timeZone": "UTC",
			"heartRateZones": [
				{"threshold": 170, "maximumHeartRate": 190, "restingHeartRate": 50, "calculationMethod": 1, "workoutTypeId": 2, "zones": []}
			],
			"powerZones": [
				{"threshold": 280, "calculationMethod": 1, "workoutTypeId": 2, "zones": []}
			],
			"speedZones": [
				{"threshold": 300, "calculationMethod": 1, "workoutTypeId": 3, "distance": 1000, "zones": []}
			]
		}`)
	})

	ctx := context.Background()
	zones, err := client.Settings.GetTrainingZones(ctx)
	if err != nil {
		t.Fatalf("Settings.GetTrainingZones returned error: %v", err)
	}

	if len(zones.HeartRate) != 1 {
		t.Errorf("HeartRate zones count = %d, want 1", len(zones.HeartRate))
	}
	if len(zones.Power) != 1 {
		t.Errorf("Power zones count = %d, want 1", len(zones.Power))
	}
	if len(zones.Speed) != 1 {
		t.Errorf("Speed zones count = %d, want 1", len(zones.Speed))
	}
}
