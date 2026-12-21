package api

import (
	"context"
	"encoding/json"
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

func TestSettingsService_CalculateZones(t *testing.T) {
	t.Parallel()
	client, mux, teardown := setup(t)
	defer teardown()

	// Shape copied from a live speed calculation (2026-12-21).
	mux.HandleFunc("/trainingzones/v1/users/1234567/speed/calculate/2", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "POST")
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatalf("decode body: %v", err)
		}
		if body["speed"] != 4.0 || body["zoneType"] != float64(2) {
			t.Errorf("body = %v", body)
		}
		fmt.Fprint(w, `{
			"zones": [{"label": "Zone 1", "maxValueAllowed": 0, "maximum": 3.1, "maximumAsDouble": 3.1, "minValueAllowed": 0, "minimum": 0, "minimumAsDouble": 0}],
			"thresholdSpeed": 4, "calculationMethod": 2, "distance": 3000
		}`)
	})

	calc, err := client.Settings.CalculateZones(context.Background(), 1234567, "speed", 2, map[string]any{"speed": 4.0, "distance": 3000, "zoneType": 2})
	if err != nil {
		t.Fatalf("CalculateZones returned error: %v", err)
	}
	if calc.CalculationMethod != 2 || calc.ThresholdSpeed == nil || *calc.ThresholdSpeed != 4 || calc.LactateThreshold != nil {
		t.Errorf("calc = %+v", calc)
	}
	if len(calc.Zones) != 1 || calc.Zones[0].Label != "Zone 1" || *calc.Zones[0].MaximumAsDouble != 3.1 {
		t.Errorf("Zones = %+v", calc.Zones)
	}
}
