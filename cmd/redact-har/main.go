// Command redact-har reads a local TrainingPeaks HAR capture (such as
// captures/trainingpeaks-readonly.har) and emits PII-scrubbed, size-bounded
// golden JSON fixtures under api/testdata/golden/ so contract tests run in CI
// against real TrainingPeaks JSON shapes without committing personal data.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

type harFile struct {
	Log struct {
		Entries []harEntry `json:"entries"`
	} `json:"log"`
}

type harEntry struct {
	Request struct {
		Method string `json:"method"`
		URL    string `json:"url"`
	} `json:"request"`
	Response struct {
		Status  int `json:"status"`
		Content struct {
			Text string `json:"text"`
		} `json:"content"`
	} `json:"response"`
}

// Keep structural labels on these paths intact (no PII in master workout types).
var preserveNames = map[string]bool{
	"workout_types":        true,
	"pool_length_settings": true,
}

var (
	reWorkoutsRange = regexp.MustCompile(`^/fitness/v6/athletes/\d+/workouts/\d{4}-\d{2}-\d{2}/\d{4}-\d{2}-\d{2}$`)
	reWorkoutSingle = regexp.MustCompile(`^/fitness/v6/athletes/\d+/workouts/\d+$`)
	reWorkoutDetail = regexp.MustCompile(`^/fitness/v6/athletes/\d+/workouts/\d+/details$`)
	reWorkoutData   = regexp.MustCompile(`^/fitness/v6/athletes/\d+/workouts/\d+/detaildata$`)
	reEventsRange   = regexp.MustCompile(`^/fitness/v6/athletes/\d+/events/\d{4}-\d{2}-\d{2}/\d{4}-\d{2}-\d{2}$`)
	reFocusEvent    = regexp.MustCompile(`^/fitness/v6/athletes/\d+/events/focusevent$`)
	reNextEvent     = regexp.MustCompile(`^/fitness/v6/athletes/\d+/events/nextplannedevent$`)
	reEquipment     = regexp.MustCompile(`^/fitness/v1/athletes/\d+/equipment$`)
	reSettings      = regexp.MustCompile(`^/fitness/v1/athletes/\d+/settings$`)
	rePoolLength    = regexp.MustCompile(`^/fitness/v1/athletes/\d+/poollengthsettings$`)
	rePerformance   = regexp.MustCompile(`^/fitness/v1/athletes/\d+/reporting/performancedata/\d{4}-\d{2}-\d{2}/\d{4}-\d{2}-\d{2}$`)
	reCalendarNotes = regexp.MustCompile(`^/fitness/v[13]/athletes/\d+/calendarNote/\d{4}-\d{2}-\d{2}/\d{4}-\d{2}-\d{2}$`)
	reMetrics       = regexp.MustCompile(`^/metrics/v3/athletes/\d+/consolidatedtimedmetrics/\d{4}-\d{2}-\d{2}/\d{4}-\d{2}-\d{2}$`)
	rePeaksRun      = regexp.MustCompile(`^/personalrecord/v2/athletes/\d+/Run$`)
	rePeaksBike     = regexp.MustCompile(`^/personalrecord/v2/athletes/\d+/Bike$`)
	reWorkoutPRs    = regexp.MustCompile(`^/personalrecord/v2/athletes/\d+/workouts/\d+$`)
	reLibraries     = regexp.MustCompile(`^/exerciselibrary/v2/libraries$`)
	reLibraryItems  = regexp.MustCompile(`^/exerciselibrary/v2/libraries/\d+/items$`)
)

func classify(method, rawURL string) string {
	u, err := url.Parse(rawURL)
	if err != nil {
		return ""
	}
	p := u.Path
	switch {
	case method == "GET" && p == "/users/v3/user":
		return "user"
	case method == "GET" && p == "/fitness/v6/workouttypes":
		return "workout_types"
	case method == "GET" && reWorkoutsRange.MatchString(p):
		return "workouts_list"
	case method == "GET" && reWorkoutSingle.MatchString(p):
		return "workout_single"
	case method == "GET" && reWorkoutDetail.MatchString(p):
		return "workout_details"
	case method == "GET" && reWorkoutData.MatchString(p):
		return "workout_detail_data"
	case method == "GET" && reEventsRange.MatchString(p):
		return "events_list"
	case method == "GET" && reFocusEvent.MatchString(p):
		return "event_focus"
	case method == "GET" && reNextEvent.MatchString(p):
		return "event_next"
	case method == "GET" && reEquipment.MatchString(p):
		return "equipment"
	case method == "GET" && reSettings.MatchString(p):
		return "settings"
	case method == "GET" && rePoolLength.MatchString(p):
		return "pool_length_settings"
	case method == "POST" && rePerformance.MatchString(p):
		return "performance_data"
	case method == "GET" && reCalendarNotes.MatchString(p):
		return "calendar_notes"
	case method == "GET" && reMetrics.MatchString(p):
		return "metrics"
	case method == "GET" && rePeaksRun.MatchString(p):
		return "peaks_run"
	case method == "GET" && rePeaksBike.MatchString(p):
		return "peaks_bike"
	case method == "GET" && reWorkoutPRs.MatchString(p):
		return "workout_prs"
	case method == "GET" && reLibraries.MatchString(p):
		return "libraries"
	case method == "GET" && reLibraryItems.MatchString(p):
		return "library_items"
	default:
		return ""
	}
}

func main() {
	inPath := flag.String("in", "captures/trainingpeaks-readonly.har", "input HAR file")
	outDir := flag.String("out", "api/testdata/golden", "output directory for redacted fixtures")
	flag.Parse()

	raw, err := os.ReadFile(*inPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "read %s: %v\n", *inPath, err)
		os.Exit(1)
	}

	var har harFile
	if err := json.Unmarshal(raw, &har); err != nil {
		fmt.Fprintf(os.Stderr, "parse HAR: %v\n", err)
		os.Exit(1)
	}

	if err := os.MkdirAll(*outDir, 0755); err != nil {
		fmt.Fprintf(os.Stderr, "mkdir %s: %v\n", *outDir, err)
		os.Exit(1)
	}

	// Pick the richest (largest non-empty) payload per fixture name.
	best := make(map[string]string)
	for _, e := range har.Log.Entries {
		if e.Response.Status != 200 || len(e.Response.Content.Text) == 0 {
			continue
		}
		name := classify(e.Request.Method, e.Request.URL)
		if name == "" {
			continue
		}
		// Prefer non-empty arrays/objects; for performance_data prefer the smaller non-empty window.
		if prev, ok := best[name]; !ok || (len(prev) <= 2 && len(e.Response.Content.Text) > 2) {
			best[name] = e.Response.Content.Text
		}
	}

	for name, body := range best {
		var parsed any
		if err := json.Unmarshal([]byte(body), &parsed); err != nil {
			fmt.Fprintf(os.Stderr, "decode %s: %v\n", name, err)
			os.Exit(1)
		}

		redacted := redactValue(name, "", parsed)
		out, err := json.MarshalIndent(redacted, "", "  ")
		if err != nil {
			fmt.Fprintf(os.Stderr, "marshal %s: %v\n", name, err)
			os.Exit(1)
		}
		out = append(out, '\n')

		dst := filepath.Join(*outDir, name+".json")
		if err := os.WriteFile(dst, out, 0644); err != nil {
			fmt.Fprintf(os.Stderr, "write %s: %v\n", dst, err)
			os.Exit(1)
		}
		fmt.Printf("wrote %s (%d bytes)\n", dst, len(out))
	}
}

var idKeys = map[string]float64{
	"userid":                1001,
	"personid":              1001,
	"athleteid":             1001,
	"ownerid":               1001,
	"coachid":               1001,
	"setbypersonid":         1001,
	"workoutid":             50001,
	"equipmentid":           7001,
	"exerciselibraryid":     8001,
	"exerciselibraryitemid": 8101,
	"athleteeventid":        9001,
	"eventgoalid":           9101,
	"id":                    3001,
	"fileid":                900001,
	"commenterpersonid":     1001,
	"parentplannoteid":      0,
	"appliedplanid":         0,
}

var piiStringKeys = map[string]string{
	"email":                             "athlete@example.com",
	"firstname":                         "Alex",
	"lastname":                          "Rider",
	"fullname":                          "Alex Rider",
	"username":                          "alexrider",
	"ownername":                         "Alex Rider",
	"address":                           "123 Example St",
	"address1":                          "123 Example St",
	"address2":                          "",
	"city":                              "Boulder",
	"state":                             "CO",
	"zip":                               "80301",
	"postalcode":                        "80301",
	"phone":                             "555-0100",
	"cellphone":                         "555-0100",
	"mobilephone":                       "555-0100",
	"birthday":                          "1990-01-15T00:00:00",
	"dateofbirth":                       "1990-01-15",
	"title":                             "Sample Title",
	"itemname":                          "Sample Library Item",
	"libraryname":                       "Sample Library",
	"workouttitle":                      "Sample Workout",
	"eventname":                         "Sample Race",
	"description":                       "Redacted description",
	"comment":                           "Redacted comment",
	"coachcomments":                     "Redacted coach comment",
	"notes":                             "Redacted notes",
	"usertags":                          "sample-tag",
	"brand":                             "SampleBrand",
	"model":                             "SampleModel",
	"wheels":                            "SampleWheels",
	"imageurl":                          "https://example.com/image.png",
	"photourl":                          "https://example.com/photo.png",
	"avatarurl":                         "https://example.com/avatar.png",
	"personphotourl":                    "https://example.com/photo.png",
	"commenterphotourl":                 "https://example.com/photo.png",
	"commentername":                     "Alex Rider",
	"useridentifierhash":                "REDACTEDHASH",
	"workoutsonly":                      "REDACTEDCALKEY",
	"mealsonly":                         "REDACTEDCALKEY",
	"filesystemid":                      "900001",
	"sharedworkoutinformationkey":       "redacted-key",
	"sharedworkoutinformationexpirekey": "redacted-expire",
	"country":                           "US",
	"countrycode":                       "US",
	"timezone":                          "UTC",
	"accountname":                       "Sample Account",
	"companyname":                       "Sample Co",
	"website":                           "https://example.com",
	"bio":                               "Redacted bio",
	"serialnumber":                      "SN-0000",
	"devicename":                        "SampleDevice",
	"filename":                          "sample.fit",
	"fileid":                            "file-0001",
}

var geoKeys = map[string]bool{
	"lat":          true,
	"lon":          true,
	"lng":          true,
	"latitude":     true,
	"longitude":    true,
	"minlat":       true,
	"maxlat":       true,
	"minlon":       true,
	"maxlon":       true,
	"positionlat":  true,
	"positionlong": true,
	"x":            true,
	"y":            true,
}

func redactValue(fixture, key string, v any) any {
	lk := strings.ToLower(key)

	switch val := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(val))
		for k, child := range val {
			// Drop huge irrelevant nested user blobs that aren't modeled and may contain PII.
			if fixture == "user" && (k == "preferences" || k == "subscriptions" || k == "expando" || k == "userAddresses" || k == "accountStatus") {
				out[k] = map[string]any{}
				continue
			}
			// Scrub GPS coordinates inside boundingBox, fivePointSignature, and positionLat/positionLong blocks.
			if strings.EqualFold(k, "boundingBox") || strings.EqualFold(k, "fivePointSignature") {
				out[k] = [][]float64{{0.0, 0.0}, {0.0, 0.0}}
				continue
			}
			if strings.EqualFold(k, "positionLat") || strings.EqualFold(k, "positionLong") {
				if _, isMap := child.(map[string]any); isMap {
					out[k] = map[string]any{"avg": 0.0, "min": 0.0, "max": 0.0}
					continue
				}
			}
			out[k] = redactValue(fixture, k, child)
		}
		return out

	case []any:
		limit := maxSliceLen(fixture, lk)
		if limit > 0 && len(val) > limit {
			val = val[:limit]
		}
		out := make([]any, len(val))
		for i, item := range val {
			out[i] = redactValue(fixture, key, item)
		}
		return out

	case string:
		if val == "" {
			return ""
		}
		if repl, ok := piiStringKeys[lk]; ok {
			return repl
		}
		if lk == "name" && !preserveNames[fixture] {
			return "Sample Name"
		}
		if lk == "id" && !preserveNames[fixture] {
			return "3001"
		}
		// Scrub anything that looks like an email address anywhere.
		if strings.Contains(val, "@") && strings.Contains(val, ".") {
			return "redacted@example.com"
		}
		// Scrub embedded JSON structure strings only for text fields, keeping structure valid.
		if lk == "structure" {
			var parsed any
			if json.Unmarshal([]byte(val), &parsed) == nil {
				cleaned := redactValue(fixture, "", parsed)
				if b, err := json.Marshal(cleaned); err == nil {
					return string(b)
				}
			}
		}
		return val

	case float64:
		if geoKeys[lk] {
			return 0.0
		}
		if !preserveNames[fixture] {
			if repl, ok := idKeys[lk]; ok {
				return repl
			}
		}
		return val

	default:
		return v
	}
}

func maxSliceLen(fixture, lowerKey string) int {
	switch {
	case lowerKey == "samples":
		return 3
	case lowerKey == "lapsstats":
		return 3
	case strings.HasPrefix(lowerKey, "peak") || strings.HasPrefix(lowerKey, "meanmax"):
		return 5
	case fixture == "workouts_list" && lowerKey == "":
		return 3
	case fixture == "performance_data" && lowerKey == "":
		return 5
	case fixture == "metrics" && lowerKey == "":
		return 3
	case (fixture == "peaks_run" || fixture == "peaks_bike") && lowerKey == "":
		return 3
	case fixture == "equipment" && lowerKey == "":
		return 3
	case fixture == "events_list" && lowerKey == "":
		return 3
	default:
		return 0
	}
}
