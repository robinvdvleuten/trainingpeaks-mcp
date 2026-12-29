package api

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"math"
	"regexp"
	"strconv"
	"strings"
)

var (
	powerZoneLabels = []string{
		"Recovery",
		"Endurance",
		"Tempo",
		"Threshold",
		"VO2 Max",
		"Anaerobic Capacity",
	}
	paceUnitMetres = map[string]float64{
		"km":    1000.0,
		"mi":    1609.344,
		"mile":  1609.344,
		"miles": 1609.344,
		"m":     1.0,
		"yd":    0.9144,
	}
	paceRe     = regexp.MustCompile(`^(\d{1,2}):(\d{2})(?:/(.+))?$`)
	paceUnitRe = regexp.MustCompile(`^(\d*)\s*(km|miles?|mi|yd|m)$`)
)

const powerZoneMaximum = 2000

// zoneWorkoutTypeID resolves a sport name or "default"/"general" to a zone
// workoutTypeId (0 for default/general, or the base sport ID).
func zoneWorkoutTypeID(workoutType string) (int, bool) {
	wt := strings.ToLower(strings.TrimSpace(workoutType))
	if wt == "" || wt == "default" || wt == "general" {
		return 0, true
	}
	return SportTypeID(wt)
}

// ParsePaceToMS parses a pace string like "4:30/km", "7:15/mi", or "1:45/100m"
// into meters per second. Default unit is 100m when isSwim is true, else km.
func ParsePaceToMS(pace string, isSwim bool) (float64, error) {
	m := paceRe.FindStringSubmatch(strings.TrimSpace(pace))
	if m == nil {
		return 0, fmt.Errorf("api: invalid pace %q: use M:SS[/unit] (e.g. '4:30/km' or '1:45/100m')", pace)
	}
	mins, _ := strconv.Atoi(m[1])
	secs, _ := strconv.Atoi(m[2])
	totalSec := mins*60 + secs
	if totalSec <= 0 || secs >= 60 {
		return 0, fmt.Errorf("api: invalid pace time %q", pace)
	}
	unit := strings.ToLower(strings.TrimSpace(m[3]))
	if unit == "" {
		if isSwim {
			unit = "100m"
		} else {
			unit = "km"
		}
	}
	um := paceUnitRe.FindStringSubmatch(unit)
	if um == nil {
		return 0, fmt.Errorf("api: unknown pace unit %q in %q", unit, pace)
	}
	count := 1
	if um[1] != "" {
		count, _ = strconv.Atoi(um[1])
	}
	if count <= 0 {
		return 0, fmt.Errorf("api: invalid pace unit multiplier in %q", pace)
	}
	return (float64(count) * paceUnitMetres[um[2]]) / float64(totalSec), nil
}

// ZoneUpdateResult summarizes a zone update or creation.
type ZoneUpdateResult struct {
	WorkoutTypeID     int              `json:"workoutTypeId"`
	CalculationMethod int              `json:"calculationMethod"`
	MethodCorrect     bool             `json:"methodCorrect"`
	Threshold         float64          `json:"threshold"`
	Zones             []map[string]any `json:"zones"`
	Note              string           `json:"note,omitempty"`
}

// HRZoneChanges holds heart-rate anchors to update; at least one must be set.
type HRZoneChanges struct {
	ThresholdHR *int
	MaxHR       *int
	RestingHR   *int
	WorkoutType string // "general" (default), "bike", "run", "swim", etc.
}

// NewZoneSet describes a new per-sport zone set to create.
type NewZoneSet struct {
	Metric            string   // "power", "heartrate", or "speed"
	WorkoutType       string   // e.g. "bike", "run", "swim"
	CalculationMethod int      // from get_zone_methods
	Threshold         *float64 // watts (power) or bpm (heartrate)
	Pace              string   // e.g. "4:30/km" or "1:45/100m" (speed)
	MaxHR             *int
	RestingHR         *int
	Distance          int
}

func (s *SettingsService) fetchRawSettings(ctx context.Context, athleteID int) (map[string]any, error) {
	var raw map[string]any
	endpoint := fmt.Sprintf("/fitness/v1/athletes/%d/settings", athleteID)
	if err := s.client.do(ctx, "GET", endpoint, nil, &raw); err != nil {
		return nil, err
	}
	if raw == nil {
		return nil, fmt.Errorf("api: empty settings response")
	}
	return raw, nil
}

func (s *SettingsService) putZoneArray(ctx context.Context, athleteID int, putPath string, groups []any) error {
	endpoint := fmt.Sprintf("/fitness/v2/athletes/%d/%s", athleteID, putPath)
	if err := s.client.do(ctx, "PUT", endpoint, groups, nil); err != nil {
		return err
	}
	s.client.invalidateCache(fmt.Sprintf("/fitness/v1/athletes/%d/settings", athleteID))
	return nil
}

func selectZoneGroupIndex(groups []any, wtid int) (int, string) {
	for i, raw := range groups {
		if g, ok := raw.(map[string]any); ok && idOf(g, "workoutTypeId") == wtid {
			return i, ""
		}
	}
	for i, raw := range groups {
		if g, ok := raw.(map[string]any); ok && idOf(g, "workoutTypeId") == 0 {
			return i, fmt.Sprintf("no zone set for workoutTypeId=%d; updated the default (0) set", wtid)
		}
	}
	return 0, fmt.Sprintf("no zone set for workoutTypeId=%d or default; updated the first set", wtid)
}

func cloneMap(m map[string]any) map[string]any {
	b, _ := json.Marshal(m)
	var out map[string]any
	_ = json.Unmarshal(b, &out)
	if out == nil {
		return maps.Clone(m)
	}
	return out
}

func (s *SettingsService) calculatedZones(ctx context.Context, metric string, group map[string]any, newThreshold *float64, extra map[string]any) ([]map[string]any, *float64) {
	methodF, ok := numberFromAny(group["calculationMethod"])
	if !ok {
		return nil, nil
	}
	method := int(methodF)
	userResp, err := fetchUser(ctx, s.client)
	if err != nil {
		return nil, nil
	}
	uid := userResp.User.UserID
	if uid == 0 {
		uid = userResp.User.PersonID
	}
	if uid == 0 {
		return nil, nil
	}

	thr := group["threshold"]
	if newThreshold != nil {
		thr = *newThreshold
	}
	body := map[string]any{"zoneType": method}
	switch metric {
	case "heartrate":
		body["LTHR"] = thr
		maxHR := group["maximumHeartRate"]
		if v, ok := extra["maximumHeartRate"]; ok && v != nil {
			maxHR = v
		}
		restHR := group["restingHeartRate"]
		if v, ok := extra["restingHeartRate"]; ok && v != nil {
			restHR = v
		}
		body["maxHR"] = maxHR
		body["restingHR"] = restHR
	case "power":
		body["LTPower"] = thr
	case "speed":
		body["speed"] = thr
		if d, ok := group["distance"]; ok && d != nil {
			body["distance"] = d
		}
	default:
		return nil, nil
	}

	calc, err := s.CalculateZones(ctx, uid, metric, method, body)
	if err != nil || calc == nil || len(calc.Zones) == 0 {
		return nil, nil
	}
	useDouble := metric == "speed"
	out := make([]map[string]any, 0, len(calc.Zones))
	for _, z := range calc.Zones {
		mn, mx := z.Minimum, z.Maximum
		if useDouble {
			mn, mx = z.MinimumAsDouble, z.MaximumAsDouble
		}
		if mn == nil || mx == nil || math.IsNaN(*mn) || math.IsNaN(*mx) {
			return nil, nil
		}
		out = append(out, map[string]any{
			"label":   z.Label,
			"minimum": *mn,
			"maximum": *mx,
		})
	}
	derived := calc.ThresholdSpeed
	if derived == nil {
		derived = calc.LactateThreshold
	}
	return out, derived
}

func rescaleZoneGroup(group map[string]any, newThreshold *float64, integer bool) (map[string]any, error) {
	oldThr, ok := numberFromAny(group["threshold"])
	if !ok || oldThr <= 0 {
		return nil, fmt.Errorf("existing threshold is missing or zero")
	}
	zones, _ := group["zones"].([]any)
	if len(zones) == 0 {
		return nil, fmt.Errorf("existing zone bands are empty")
	}
	target := oldThr
	if newThreshold != nil {
		target = *newThreshold
	}
	ratio := target / oldThr
	ng := cloneMap(group)
	if integer {
		ng["threshold"] = math.Round(target)
	} else {
		ng["threshold"] = target
	}
	zlist, _ := ng["zones"].([]any)
	last := len(zlist) - 1
	for i, raw := range zlist {
		z, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		for _, bound := range []string{"minimum", "maximum"} {
			if i == last && bound == "maximum" {
				continue
			}
			if v, ok := numberFromAny(z[bound]); ok {
				scaled := v * ratio
				if integer {
					scaled = math.Round(scaled)
				}
				z[bound] = scaled
			}
		}
	}
	return ng, nil
}

func mapsFromAnyZones(raw any) []map[string]any {
	switch v := raw.(type) {
	case []map[string]any:
		return v
	case []any:
		out := make([]map[string]any, 0, len(v))
		for _, item := range v {
			if m, ok := item.(map[string]any); ok {
				out = append(out, m)
			}
		}
		return out
	default:
		return nil
	}
}

func (s *SettingsService) updateSingleZoneSet(
	ctx context.Context,
	athleteID int,
	settingsKey, putPath, metric string,
	wtid int,
	newThreshold *float64,
	integer bool,
	extra map[string]any,
) (*ZoneUpdateResult, error) {
	raw, err := s.fetchRawSettings(ctx, athleteID)
	if err != nil {
		return nil, err
	}
	groups, _ := raw[settingsKey].([]any)
	if len(groups) == 0 {
		return nil, fmt.Errorf("api: no %s found in athlete settings", settingsKey)
	}
	idx, note := selectZoneGroupIndex(groups, wtid)
	group, _ := groups[idx].(map[string]any)
	if group == nil {
		return nil, fmt.Errorf("api: malformed zone group in %s", settingsKey)
	}

	calcZones, derived := s.calculatedZones(ctx, metric, group, newThreshold, extra)
	methodCorrect := len(calcZones) > 0
	var newGroup map[string]any
	if methodCorrect {
		if newThreshold != nil && derived != nil && math.Abs(*derived-*newThreshold) > 0.02*math.Max(math.Abs(*newThreshold), 1.0) {
			return nil, fmt.Errorf("api: zone set derives its threshold from a test (e.g. Distance/Time); update via a test or change calculation method in TrainingPeaks")
		}
		newGroup = cloneMap(group)
		if newThreshold != nil {
			store := *newThreshold
			if derived != nil {
				store = *derived
			}
			if integer {
				store = math.Round(store)
			}
			newGroup["threshold"] = store
		}
		for k, v := range extra {
			if v != nil {
				newGroup[k] = v
			}
		}
		newGroup["zones"] = calcZones
	} else {
		var rescaleErr error
		newGroup, rescaleErr = rescaleZoneGroup(group, newThreshold, integer)
		if rescaleErr != nil {
			return nil, fmt.Errorf("api: zone rescale failed: %w", rescaleErr)
		}
		for k, v := range extra {
			if v != nil {
				newGroup[k] = v
			}
		}
	}

	payload := make([]any, len(groups))
	copy(payload, groups)
	payload[idx] = newGroup
	if err := s.putZoneArray(ctx, athleteID, putPath, payload); err != nil {
		return nil, err
	}

	var notes []string
	if note != "" {
		notes = append(notes, note)
	}
	if !methodCorrect {
		notes = append(notes, "zones rescaled proportionally (no server calculator for this method)")
		if newThreshold == nil {
			notes = append(notes, "only anchors changed; bands unchanged")
		}
	}
	thr, _ := numberFromAny(newGroup["threshold"])
	return &ZoneUpdateResult{
		WorkoutTypeID:     idOf(newGroup, "workoutTypeId"),
		CalculationMethod: idOf(newGroup, "calculationMethod"),
		MethodCorrect:     methodCorrect,
		Threshold:         thr,
		Zones:             mapsFromAnyZones(newGroup["zones"]),
		Note:              strings.Join(notes, "; "),
	}, nil
}

// UpdateFTP updates the athlete's power threshold (FTP) and recalculates or
// rescales the matching power-zone set. Falls back to a Coggan model when the
// athlete has no existing bands to rescale.
func (s *SettingsService) UpdateFTP(ctx context.Context, athleteID, ftp int, workoutType string) (*ZoneUpdateResult, error) {
	if err := validateAthleteID(athleteID); err != nil {
		return nil, err
	}
	if ftp <= 0 || ftp > powerZoneMaximum {
		return nil, fmt.Errorf("api: ftp %d out of range 1-%d", ftp, powerZoneMaximum)
	}
	if workoutType == "" {
		workoutType = "bike"
	}
	wtid, ok := zoneWorkoutTypeID(workoutType)
	if !ok {
		return nil, fmt.Errorf("api: unknown workoutType %q", workoutType)
	}
	thr := float64(ftp)
	res, err := s.updateSingleZoneSet(ctx, athleteID, "powerZones", "powerzones", "power", wtid, &thr, true, nil)
	if err == nil {
		return res, nil
	}
	if !strings.Contains(err.Error(), "zone rescale failed") {
		return nil, err
	}
	return s.ftpCogganFallback(ctx, athleteID, ftp, wtid)
}

func (s *SettingsService) ftpCogganFallback(ctx context.Context, athleteID, ftp, wtid int) (*ZoneUpdateResult, error) {
	raw, err := s.fetchRawSettings(ctx, athleteID)
	if err != nil {
		return nil, err
	}
	groups, _ := raw["powerZones"].([]any)
	if len(groups) == 0 {
		return nil, fmt.Errorf("api: no powerZones found in athlete settings")
	}
	idx, note := selectZoneGroupIndex(groups, wtid)
	target := cloneMap(groups[idx].(map[string]any))

	ratios := []float64{0.56, 0.76, 0.91, 1.06, 1.21}
	zones := make([]map[string]any, 0, len(powerZoneLabels))
	lo := 0
	for i, r := range ratios {
		hi := int(math.Round(float64(ftp) * r))
		zones = append(zones, map[string]any{
			"label":   powerZoneLabels[i],
			"minimum": lo,
			"maximum": hi,
		})
		lo = hi + 1
	}
	zones = append(zones, map[string]any{
		"label":   powerZoneLabels[len(powerZoneLabels)-1],
		"minimum": lo,
		"maximum": powerZoneMaximum,
	})
	target["threshold"] = ftp
	target["zones"] = zones

	payload := make([]any, len(groups))
	copy(payload, groups)
	payload[idx] = target
	if err := s.putZoneArray(ctx, athleteID, "powerzones", payload); err != nil {
		return nil, err
	}
	return &ZoneUpdateResult{
		WorkoutTypeID:     idOf(target, "workoutTypeId"),
		CalculationMethod: idOf(target, "calculationMethod"),
		MethodCorrect:     false,
		Threshold:         float64(ftp),
		Zones:             zones,
		Note:              note,
	}, nil
}

// UpdateHRZones updates heart-rate threshold/max/resting anchors for a sport.
func (s *SettingsService) UpdateHRZones(ctx context.Context, athleteID int, changes HRZoneChanges) (*ZoneUpdateResult, error) {
	if err := validateAthleteID(athleteID); err != nil {
		return nil, err
	}
	if changes.ThresholdHR == nil && changes.MaxHR == nil && changes.RestingHR == nil {
		return nil, fmt.Errorf("api: provide at least one of thresholdHr, maxHr, or restingHr")
	}
	if changes.ThresholdHR != nil && (*changes.ThresholdHR <= 50 || *changes.ThresholdHR > 250) {
		return nil, fmt.Errorf("api: thresholdHr %d out of range 51-250", *changes.ThresholdHR)
	}
	if changes.MaxHR != nil && (*changes.MaxHR <= 50 || *changes.MaxHR > 250) {
		return nil, fmt.Errorf("api: maxHr %d out of range 51-250", *changes.MaxHR)
	}
	if changes.RestingHR != nil && (*changes.RestingHR <= 20 || *changes.RestingHR > 120) {
		return nil, fmt.Errorf("api: restingHr %d out of range 21-120", *changes.RestingHR)
	}
	wt := changes.WorkoutType
	if wt == "" {
		wt = "general"
	}
	wtid, ok := zoneWorkoutTypeID(wt)
	if !ok {
		return nil, fmt.Errorf("api: unknown workoutType %q", wt)
	}
	extra := map[string]any{}
	if changes.MaxHR != nil {
		extra["maximumHeartRate"] = *changes.MaxHR
	}
	if changes.RestingHR != nil {
		extra["restingHeartRate"] = *changes.RestingHR
	}
	var newThr *float64
	if changes.ThresholdHR != nil {
		v := float64(*changes.ThresholdHR)
		newThr = &v
	}
	return s.updateSingleZoneSet(ctx, athleteID, "heartRateZones", "heartratezones", "heartrate", wtid, newThr, true, extra)
}

// SpeedZonesUpdateResult summarizes run/swim speed zone updates.
type SpeedZonesUpdateResult struct {
	Updated []ZoneUpdateResult `json:"updated"`
	Note    string             `json:"note,omitempty"`
}

// UpdateSpeedZones updates run and/or swim threshold pace zones.
func (s *SettingsService) UpdateSpeedZones(ctx context.Context, athleteID int, runPace, swimPace string) (*SpeedZonesUpdateResult, error) {
	if err := validateAthleteID(athleteID); err != nil {
		return nil, err
	}
	runPace = strings.TrimSpace(runPace)
	swimPace = strings.TrimSpace(swimPace)
	if runPace == "" && swimPace == "" {
		return nil, fmt.Errorf("api: provide at least one of runThresholdPace or swimThresholdPace")
	}

	type targetSpec struct {
		sport  string
		pace   string
		isSwim bool
		wtid   int
	}
	var specs []targetSpec
	if runPace != "" {
		specs = append(specs, targetSpec{"run", runPace, false, 3})
	}
	if swimPace != "" {
		specs = append(specs, targetSpec{"swim", swimPace, true, 1})
	}

	raw, err := s.fetchRawSettings(ctx, athleteID)
	if err != nil {
		return nil, err
	}
	groups, _ := raw["speedZones"].([]any)
	if len(groups) == 0 {
		return nil, fmt.Errorf("api: no speedZones found in athlete settings")
	}

	working := make([]any, len(groups))
	copy(working, groups)
	var updated []ZoneUpdateResult
	var notes []string

	for _, sp := range specs {
		speedMS, err := ParsePaceToMS(sp.pace, sp.isSwim)
		if err != nil {
			return nil, err
		}
		idx, note := selectZoneGroupIndex(working, sp.wtid)
		group, _ := working[idx].(map[string]any)
		calcZones, derived := s.calculatedZones(ctx, "speed", group, &speedMS, nil)
		methodCorrect := len(calcZones) > 0
		var newGroup map[string]any
		if methodCorrect {
			if derived != nil && math.Abs(*derived-speedMS) > 0.02*math.Max(math.Abs(speedMS), 1.0) {
				return nil, fmt.Errorf("api: %s zone set derives its threshold from a test (e.g. Distance/Time); update in TrainingPeaks", sp.sport)
			}
			newGroup = cloneMap(group)
			if derived != nil {
				newGroup["threshold"] = *derived
			} else {
				newGroup["threshold"] = speedMS
			}
			newGroup["zones"] = calcZones
		} else {
			newGroup, err = rescaleZoneGroup(group, &speedMS, false)
			if err != nil {
				return nil, fmt.Errorf("api: %s: %w", sp.sport, err)
			}
		}
		working[idx] = newGroup
		if note != "" {
			notes = append(notes, sp.sport+": "+note)
		}
		if !methodCorrect {
			notes = append(notes, sp.sport+": zones rescaled proportionally (no server calculator)")
		}
		thr, _ := numberFromAny(newGroup["threshold"])
		updated = append(updated, ZoneUpdateResult{
			WorkoutTypeID:     idOf(newGroup, "workoutTypeId"),
			CalculationMethod: idOf(newGroup, "calculationMethod"),
			MethodCorrect:     methodCorrect,
			Threshold:         thr,
			Zones:             mapsFromAnyZones(newGroup["zones"]),
		})
	}

	if err := s.putZoneArray(ctx, athleteID, "speedzones", working); err != nil {
		return nil, err
	}
	return &SpeedZonesUpdateResult{
		Updated: updated,
		Note:    strings.Join(notes, "; "),
	}, nil
}

// CreateZones creates a new per-sport zone set using TrainingPeaks' calculator.
func (s *SettingsService) CreateZones(ctx context.Context, athleteID int, req NewZoneSet) (*ZoneUpdateResult, error) {
	if err := validateAthleteID(athleteID); err != nil {
		return nil, err
	}
	metric := strings.ToLower(strings.TrimSpace(req.Metric))
	var settingsKey, putPath string
	switch metric {
	case "power":
		settingsKey, putPath = "powerZones", "powerzones"
	case "heartrate":
		settingsKey, putPath = "heartRateZones", "heartratezones"
	case "speed":
		settingsKey, putPath = "speedZones", "speedzones"
	default:
		return nil, fmt.Errorf("api: metric must be 'power', 'heartrate', or 'speed', got %q", req.Metric)
	}
	wtid, ok := zoneWorkoutTypeID(req.WorkoutType)
	if !ok {
		return nil, fmt.Errorf("api: unknown workoutType %q", req.WorkoutType)
	}

	var thrValue float64
	if metric == "speed" {
		if strings.TrimSpace(req.Pace) == "" {
			return nil, fmt.Errorf("api: pace is required for speed zones")
		}
		v, err := ParsePaceToMS(req.Pace, strings.EqualFold(strings.TrimSpace(req.WorkoutType), "swim"))
		if err != nil {
			return nil, err
		}
		thrValue = v
	} else {
		if req.Threshold == nil || *req.Threshold <= 0 {
			return nil, fmt.Errorf("api: positive threshold is required for %s zones", metric)
		}
		thrValue = *req.Threshold
	}

	raw, err := s.fetchRawSettings(ctx, athleteID)
	if err != nil {
		return nil, err
	}
	groups, _ := raw[settingsKey].([]any)
	for _, g := range groups {
		if gm, ok := g.(map[string]any); ok && idOf(gm, "workoutTypeId") == wtid {
			return nil, fmt.Errorf("api: %s zones already exist for workoutType %q (workoutTypeId=%d); use an update tool instead", metric, req.WorkoutType, wtid)
		}
	}

	seed := map[string]any{
		"calculationMethod": req.CalculationMethod,
		"threshold":         thrValue,
	}
	extra := map[string]any{}
	if metric == "heartrate" {
		if req.MaxHR != nil {
			extra["maximumHeartRate"] = *req.MaxHR
		}
		if req.RestingHR != nil {
			extra["restingHeartRate"] = *req.RestingHR
		}
	} else if metric == "speed" {
		seed["distance"] = req.Distance
	}

	calcZones, derived := s.calculatedZones(ctx, metric, seed, nil, extra)
	if len(calcZones) == 0 {
		return nil, fmt.Errorf("api: calculator returned no zones for method %d (%s)", req.CalculationMethod, metric)
	}
	if derived != nil && math.Abs(*derived-thrValue) > 0.02*math.Max(math.Abs(thrValue), 1.0) {
		return nil, fmt.Errorf("api: method %d derives its threshold from a test (e.g. Distance/Time); configure via a test in TrainingPeaks", req.CalculationMethod)
	}

	storedThr := thrValue
	if metric != "speed" {
		storedThr = math.Round(thrValue)
	}
	newGroup := map[string]any{
		"zoneCalculatorId":  nil,
		"threshold":         storedThr,
		"calculationMethod": req.CalculationMethod,
		"workoutTypeId":     wtid,
		"zones":             calcZones,
	}
	if metric == "heartrate" {
		if req.MaxHR != nil {
			newGroup["maximumHeartRate"] = *req.MaxHR
		}
		if req.RestingHR != nil {
			newGroup["restingHeartRate"] = *req.RestingHR
		}
	} else if metric == "speed" {
		newGroup["distance"] = req.Distance
	}

	payload := append(append([]any(nil), groups...), newGroup)
	if err := s.putZoneArray(ctx, athleteID, putPath, payload); err != nil {
		return nil, err
	}
	return &ZoneUpdateResult{
		WorkoutTypeID:     wtid,
		CalculationMethod: req.CalculationMethod,
		MethodCorrect:     true,
		Threshold:         storedThr,
		Zones:             calcZones,
	}, nil
}
