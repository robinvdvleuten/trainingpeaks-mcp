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
	settings, err := client.Settings.Get(ctx, 456)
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

func TestSettingsService_GetPoolLengthSettings(t *testing.T) {
	t.Parallel()
	client, mux, teardown := setup(t)
	defer teardown()

	mux.HandleFunc("/fitness/v1/athletes/456/poollengthsettings", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		fmt.Fprint(w, `{"defaultPoolLength": 25, "units": "meters"}`)
	})

	ctx := context.Background()
	settings, err := client.Settings.GetPoolLengthSettings(ctx, 456)
	if err != nil {
		t.Fatalf("Settings.GetPoolLengthSettings returned error: %v", err)
	}

	if settings["defaultPoolLength"] != float64(25) {
		t.Errorf("defaultPoolLength = %v, want 25", settings["defaultPoolLength"])
	}
}
