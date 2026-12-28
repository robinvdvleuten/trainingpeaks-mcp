package api

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"testing"
)

func TestWorkoutsService_List(t *testing.T) {
	t.Parallel()
	client, mux, teardown := setup(t)
	defer teardown()

	mux.HandleFunc("/fitness/v6/athletes/456/workouts/2025-01-01/2025-01-07", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		fmt.Fprint(w, `[
			{
				"workoutId": 1001,
				"athleteId": 456,
				"title": "Morning Run",
				"workoutDay": "2025-01-02",
				"userTags": "Run,Easy",
				"totalTime": 1,
				"distance": 10000
			},
			{
				"workoutId": 1002,
				"athleteId": 456,
				"title": "Bike Ride",
				"workoutDay": "2025-01-03",
				"userTags": "Bike",
				"totalTime": 2,
				"distance": 50000
			}
		]`)
	})

	ctx := context.Background()
	workouts, err := client.Workouts.List(ctx, 456, "2025-01-01", "2025-01-07")
	if err != nil {
		t.Fatalf("Workouts.List returned error: %v", err)
	}

	if len(workouts) != 2 {
		t.Fatalf("Workouts.List returned %d workouts, want 2", len(workouts))
	}

	if workouts[0].WorkoutID != 1001 {
		t.Errorf("First workout ID = %d, want 1001", workouts[0].WorkoutID)
	}
	if workouts[0].UserTags == nil || *workouts[0].UserTags != "Run,Easy" {
		t.Errorf("First workout userTags = %v, want Run,Easy", workouts[0].UserTags)
	}
}

func TestWorkoutsService_ListRejectsInvalidAthleteID(t *testing.T) {
	t.Parallel()
	client, _, teardown := setup(t)
	defer teardown()

	_, err := client.Workouts.List(context.Background(), 0, "2025-01-01", "2025-01-07")
	if err == nil {
		t.Fatal("Workouts.List returned nil error, want invalid athleteId error")
	}
	if got, want := err.Error(), "call get_profile first"; !strings.Contains(got, want) {
		t.Fatalf("Workouts.List error = %q, want to contain %q", got, want)
	}
}

func TestWorkoutsService_List_AttachesTargets(t *testing.T) {
	t.Parallel()
	client, mux, teardown := setup(t)
	defer teardown()

	mux.HandleFunc("/fitness/v6/athletes/456/workouts/2025-01-01/2025-01-07", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		fmt.Fprint(w, `[
			{
				"workoutId": 1001,
				"athleteId": 456,
				"workoutDay": "2025-01-02",
				"structure": {
					"primaryIntensityMetric": "percentOfFtp",
					"primaryLengthMetric": "duration",
					"structure": [{
						"type": "step",
						"begin": 0,
						"end": 600,
						"steps": [{
							"name": "Warm Up",
							"length": {"value": 600, "unit": "second"},
							"targets": [{"minValue": 40, "maxValue": 55}],
							"intensityClass": "warmUp"
						}]
					}]
				}
			}
		]`)
	})

	workouts, err := client.Workouts.List(context.Background(), 456, "2025-01-01", "2025-01-07")
	if err != nil {
		t.Fatalf("Workouts.List returned error: %v", err)
	}
	if workouts[0].Targets == nil {
		t.Fatal("Targets = nil, want parsed targets")
	}
	if len(workouts[0].Targets.Steps) != 1 || workouts[0].Targets.Steps[0].Name == nil || *workouts[0].Targets.Steps[0].Name != "Warm Up" {
		t.Fatalf("Targets.Steps = %+v, want Warm Up step", workouts[0].Targets.Steps)
	}
}

func TestWorkoutsService_List_PreservesEndpointResponse(t *testing.T) {
	t.Parallel()
	client, mux, teardown := setup(t)
	defer teardown()

	mux.HandleFunc("/fitness/v6/athletes/456/workouts/2025-01-01/2025-01-07", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `[
			{"workoutId": 1001, "athleteId": 456, "workoutDay": "2025-01-02", "isDeleted": false},
			{"workoutId": 1002, "athleteId": 456, "workoutDay": "2025-01-03", "isDeleted": true}
		]`)
	})

	ctx := context.Background()
	workouts, err := client.Workouts.List(ctx, 456, "2025-01-01", "2025-01-07")
	if err != nil {
		t.Fatalf("Workouts.List returned error: %v", err)
	}

	if len(workouts) != 2 {
		t.Fatalf("Workouts.List returned %d workouts, want 2 (endpoint response preserved)", len(workouts))
	}
}

func TestWorkoutsService_List_DecodesSyncedToArray(t *testing.T) {
	t.Parallel()
	client, mux, teardown := setup(t)
	defer teardown()

	mux.HandleFunc("/fitness/v6/athletes/456/workouts/2025-01-01/2025-01-07", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		fmt.Fprint(w, `[
			{
				"workoutId": 1001,
				"athleteId": 456,
				"workoutDay": "2025-01-02",
				"syncedTo": [{"destination": "Garmin"}]
			}
		]`)
	})

	ctx := context.Background()
	workouts, err := client.Workouts.List(ctx, 456, "2025-01-01", "2025-01-07")
	if err != nil {
		t.Fatalf("Workouts.List returned error: %v", err)
	}

	syncedTo, ok := workouts[0].SyncedTo.([]any)
	if !ok {
		t.Fatalf("syncedTo type = %T, want []any", workouts[0].SyncedTo)
	}
	if len(syncedTo) != 1 {
		t.Fatalf("syncedTo length = %d, want 1", len(syncedTo))
	}
}

func TestWorkoutsService_List_DecodesSyncedToObject(t *testing.T) {
	t.Parallel()
	client, mux, teardown := setup(t)
	defer teardown()

	mux.HandleFunc("/fitness/v6/athletes/456/workouts/2025-01-01/2025-01-07", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		fmt.Fprint(w, `[
			{
				"workoutId": 1001,
				"athleteId": 456,
				"workoutDay": "2025-01-02",
				"syncedTo": {"destination": "Garmin"}
			}
		]`)
	})

	ctx := context.Background()
	workouts, err := client.Workouts.List(ctx, 456, "2025-01-01", "2025-01-07")
	if err != nil {
		t.Fatalf("Workouts.List returned error: %v", err)
	}

	syncedTo, ok := workouts[0].SyncedTo.(map[string]any)
	if !ok {
		t.Fatalf("syncedTo type = %T, want map[string]any", workouts[0].SyncedTo)
	}
	if syncedTo["destination"] != "Garmin" {
		t.Errorf("syncedTo destination = %v, want Garmin", syncedTo["destination"])
	}
}

func TestWorkoutsService_Get(t *testing.T) {
	t.Parallel()
	client, mux, teardown := setup(t)
	defer teardown()

	mux.HandleFunc("/fitness/v6/athletes/456/workouts/1001", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		fmt.Fprint(w, `{
			"workoutId": 1001,
			"athleteId": 456,
			"title": "Morning Run",
			"workoutDay": "2025-01-02",
			"userTags": "Run",
			"totalTime": 1,
			"distance": 10000,
			"tssActual": 75.5,
			"workoutDeviceSource": {"deviceMake": "Garmin", "deviceModel": "Fenix7ProSolar", "normalizedUploadClient": "Garmin"}
		}`)
	})

	ctx := context.Background()
	workout, err := client.Workouts.Get(ctx, 456, 1001)
	if err != nil {
		t.Fatalf("Workouts.Get returned error: %v", err)
	}

	if workout.WorkoutID != 1001 {
		t.Errorf("Workout ID = %d, want 1001", workout.WorkoutID)
	}
	if *workout.TSSActual != 75.5 {
		t.Errorf("Workout TSSActual = %v, want 75.5", *workout.TSSActual)
	}
	if workout.WorkoutDeviceSource == nil || *workout.WorkoutDeviceSource.DeviceMake != "Garmin" {
		t.Errorf("Workout device make = %+v, want Garmin", workout.WorkoutDeviceSource)
	}
}

func TestWorkoutsService_Get_AttachesTargets(t *testing.T) {
	t.Parallel()
	client, mux, teardown := setup(t)
	defer teardown()

	mux.HandleFunc("/fitness/v6/athletes/456/workouts/1001", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		fmt.Fprint(w, `{
			"workoutId": 1001,
			"athleteId": 456,
			"workoutDay": "2025-01-02",
			"structure": {
				"primaryIntensityMetric": "percentOfFtp",
				"structure": [{
					"type": "repetition",
					"begin": 0,
					"end": 840,
					"length": {"value": 2, "unit": "repetition"},
					"steps": [
						{"name": "Hard", "length": {"value": 300, "unit": "second"}, "targets": [{"minValue": 90, "maxValue": 100}]},
						{"name": "Easy", "length": {"value": 120, "unit": "second"}, "targets": [{"minValue": 50, "maxValue": 60}]}
					]
				}]
			}
		}`)
	})

	workout, err := client.Workouts.Get(context.Background(), 456, 1001)
	if err != nil {
		t.Fatalf("Workouts.Get returned error: %v", err)
	}
	if workout.Targets == nil {
		t.Fatal("Targets = nil, want parsed targets")
	}
	if workout.Targets.Steps[0].Reps == nil || *workout.Targets.Steps[0].Reps != 2 {
		t.Fatalf("Targets.Steps[0].Reps = %v, want 2", workout.Targets.Steps[0].Reps)
	}
	if len(workout.Targets.Steps[0].Steps) != 2 {
		t.Fatalf("Targets.Steps[0].Steps length = %d, want 2", len(workout.Targets.Steps[0].Steps))
	}
}

func TestWorkoutsService_GetDetails(t *testing.T) {
	t.Parallel()
	client, mux, teardown := setup(t)
	defer teardown()

	mux.HandleFunc("/fitness/v6/athletes/456/workouts/1001/details", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		fmt.Fprint(w, `{
			"workoutId": 1001,
			"timeInHeartRateZones": {
				"timeInZones": [{"seconds": 120.5, "minimum": 119, "maximum": 134, "label": "Zone 1"}],
				"maximum": 188,
				"threshold": 165,
				"resting": 0
			},
			"meanMaxPowers": {
				"meanMaxes": [{"label": "MM5Minutes", "value": 365}]
			},
			"workoutDeviceFileInfos": [{
				"fileId": -123,
				"fileSystemId": "-123",
				"fileName": "workout.FIT.gz",
				"dateUploaded": "2026-05-20T12:47:47"
			}]
		}`)
	})

	ctx := context.Background()
	detail, err := client.Workouts.GetDetails(ctx, 456, 1001)
	if err != nil {
		t.Fatalf("Workouts.GetDetails returned error: %v", err)
	}

	if detail.WorkoutID != 1001 {
		t.Errorf("WorkoutID = %d, want 1001", detail.WorkoutID)
	}
	if detail.TimeInHeartRateZones == nil || len(detail.TimeInHeartRateZones.TimeInZones) != 1 {
		t.Fatalf("TimeInHeartRateZones = %+v, want one zone", detail.TimeInHeartRateZones)
	}
	if detail.TimeInHeartRateZones.TimeInZones[0].Seconds != 120.5 {
		t.Errorf("HR zone seconds = %v, want 120.5", detail.TimeInHeartRateZones.TimeInZones[0].Seconds)
	}
	if detail.MeanMaxPowers == nil || *detail.MeanMaxPowers.MeanMaxes[0].Value != 365 {
		t.Errorf("MeanMaxPowers = %+v, want MM5Minutes 365", detail.MeanMaxPowers)
	}
	if len(detail.WorkoutDeviceFileInfos) != 1 || *detail.WorkoutDeviceFileInfos[0].FileName != "workout.FIT.gz" {
		t.Errorf("WorkoutDeviceFileInfos = %+v, want file info", detail.WorkoutDeviceFileInfos)
	}
}

func TestWorkoutsService_GetDetailData(t *testing.T) {
	t.Parallel()
	client, mux, teardown := setup(t)
	defer teardown()

	mux.HandleFunc("/fitness/v6/athletes/456/workouts/1001/detaildata", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		fmt.Fprint(w, `{
			"workoutId": 1001,
			"totalStats": {
				"minMaxAvgs": {
					"heartRate": {"min": 58, "max": 168, "avg": 141},
					"power": {"min": 0, "max": 410, "avg": 297}
				},
				"averageHeartRate": 141,
				"averagePower": 297,
				"normalizedPowerActual": 301.5,
				"normalizedSpeedActual": 3.62,
				"intensityFactorActual": 0.84,
				"trainingStressScoreActual": 71.2,
				"trainingStressScoreActualSource": "Power",
				"efficiencyFactor": 1.57,
				"grade": 0.4,
				"vam": 212.5,
				"vamWattsPerKg": 0.9,
				"powerPulseDecoupling": 4.2
			},
			"lapsStats": [{
				"begin": 0,
				"end": 300000,
				"elapsedTime": 300000,
				"name": "Lap #1",
				"rangeLabel": "Lap #1",
				"averageHeartRate": 135,
				"averagePower": 280,
				"averageSpeed": 3.5,
				"distance": 1050.5,
				"trainingStressScoreActual": 6.2,
				"minMaxAvgs": {
					"heartRate": {"min": 120, "max": 145, "avg": 135},
					"power": {"min": 220, "max": 320, "avg": 280}
				}
			}],
			"peakPowers": [
				{"begin": 999000, "end": 1000000, "interval": 1, "value": 511},
				{"begin": 989000, "end": 1049000, "interval": 60, "value": 460}
			],
			"sampleRate": 2000,
			"boundingBox": [[52.1249, 4.3537], [52.1401, 4.3891]],
			"workoutSampleList": {
				"isEventBased": true,
				"channelSet": ["heartRate", "power"],
				"samples": [
					{"evt": "start", "ms": 0, "values": [76.0, 0.0]},
					{"evt": "none", "ms": 1000, "values": [null, 138.0]}
				]
			}
		}`)
	})

	ctx := context.Background()
	data, err := client.Workouts.GetDetailData(ctx, 456, 1001, false)
	if err != nil {
		t.Fatalf("Workouts.GetDetailData returned error: %v", err)
	}

	if data.TotalStats == nil {
		t.Fatal("TotalStats is nil")
	}
	if *data.TotalStats.PowerPulseDecoupling != 4.2 {
		t.Errorf("PowerPulseDecoupling = %v, want 4.2", *data.TotalStats.PowerPulseDecoupling)
	}
	// Keys as in a captured response.
	for name, got := range map[string]struct {
		value *float64
		want  float64
	}{
		"NormalizedPower":  {data.TotalStats.NormalizedPower, 301.5},
		"NormalizedSpeed":  {data.TotalStats.NormalizedSpeed, 3.62},
		"IF":               {data.TotalStats.IF, 0.84},
		"TSS":              {data.TotalStats.TSS, 71.2},
		"EfficiencyFactor": {data.TotalStats.EfficiencyFactor, 1.57},
		"Grade":            {data.TotalStats.Grade, 0.4},
		"VAM":              {data.TotalStats.VAM, 212.5},
		"VAMWattsPerKg":    {data.TotalStats.VAMWattsPerKg, 0.9},
	} {
		if got.value == nil || *got.value != got.want {
			t.Errorf("TotalStats.%s = %v, want %v", name, got.value, got.want)
		}
	}
	if data.TotalStats.TSSSource == nil || *data.TotalStats.TSSSource != "Power" {
		t.Errorf("TotalStats.TSSSource = %v, want Power", data.TotalStats.TSSSource)
	}
	if *data.TotalStats.MinMaxAvgs["heartRate"].Avg != 141 {
		t.Errorf("heartRate avg = %v, want 141", *data.TotalStats.MinMaxAvgs["heartRate"].Avg)
	}
	if len(data.LapStats) != 1 {
		t.Fatalf("LapStats length = %d, want 1", len(data.LapStats))
	}
	lap := data.LapStats[0]
	if lap.TSS == nil || *lap.TSS != 6.2 {
		t.Errorf("lap TSS = %v, want 6.2", lap.TSS)
	}
	if lap.Name == nil || *lap.Name != "Lap #1" {
		t.Errorf("lap name = %v, want Lap #1", lap.Name)
	}
	if lap.AverageHeartRate == nil || *lap.AverageHeartRate != 135 {
		t.Errorf("lap averageHeartRate = %v, want 135", lap.AverageHeartRate)
	}
	if lap.Distance == nil || *lap.Distance != 1050.5 {
		t.Errorf("lap distance = %v, want 1050.5", lap.Distance)
	}

	// Mean-max peak curves.
	if len(data.PeakPowers) != 2 || data.PeakPowers[1].Value == nil || *data.PeakPowers[1].Value != 460 {
		t.Errorf("PeakPowers = %+v, want the 60s peak of 460", data.PeakPowers)
	}
	if data.SampleRate == nil || *data.SampleRate != 2000 {
		t.Errorf("SampleRate = %v, want 2000", data.SampleRate)
	}
	if len(data.BoundingBox) != 2 || data.BoundingBox[0][0] != 52.1249 {
		t.Errorf("BoundingBox = %v, want two corner points", data.BoundingBox)
	}

	// The time series is described but its samples are dropped by default.
	if data.SampleList == nil {
		t.Fatal("SampleList is nil")
	}
	if !data.SampleList.IsEventBased || len(data.SampleList.ChannelSet) != 2 {
		t.Errorf("SampleList channel metadata = %+v, want event-based with 2 channels", data.SampleList)
	}
	if data.SampleList.Samples != nil {
		t.Errorf("Samples should be omitted by default, got %d", len(data.SampleList.Samples))
	}

	// With includeSamples the raw samples are returned, nulls included.
	full, err := client.Workouts.GetDetailData(ctx, 456, 1001, true)
	if err != nil {
		t.Fatalf("GetDetailData(includeSamples) returned error: %v", err)
	}
	if full.SampleList == nil || len(full.SampleList.Samples) != 2 {
		t.Fatalf("Samples = %v, want 2 with includeSamples", full.SampleList)
	}
	if full.SampleList.Samples[1].Values[0] != nil {
		t.Errorf("second sample heartRate should be null, got %v", *full.SampleList.Samples[1].Values[0])
	}
	if full.SampleList.Samples[1].Values[1] == nil || *full.SampleList.Samples[1].Values[1] != 138 {
		t.Errorf("second sample power = %v, want 138", full.SampleList.Samples[1].Values[1])
	}
}

func TestWorkoutsService_GetPrivateWorkoutNote(t *testing.T) {
	t.Parallel()
	client, mux, teardown := setup(t)
	defer teardown()

	mux.HandleFunc("/fitness/v6/workouts/1001/privateWorkoutNote", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		fmt.Fprint(w, `{"workoutId": 1001, "note": "Private context"}`)
	})

	ctx := context.Background()
	note, err := client.Workouts.GetPrivateWorkoutNote(ctx, 1001)
	if err != nil {
		t.Fatalf("Workouts.GetPrivateWorkoutNote returned error: %v", err)
	}

	if note["note"] != "Private context" {
		t.Errorf("private note = %v, want Private context", note["note"])
	}
}
