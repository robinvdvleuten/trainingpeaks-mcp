package mcp

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"maps"
	"math"
	"net/http"
	"slices"
	"sync"
	"time"

	"github.com/google/jsonschema-go/jsonschema"
	"github.com/robinvdvleuten/trainingpeaks-mcp/api"
	"golang.org/x/sync/errgroup"
)

const zoneMethodsCacheTTL = 24 * time.Hour

// zoneProbes holds, per metric, a sample threshold body for the zone calculator
// and the threshold it carries. TrainingPeaks has no endpoint that lists zone
// calculation methods, but zone count and labels belong to the method, not the
// athlete, so calculating zones for sample values identifies each method.
var zoneProbes = map[string]struct {
	body      map[string]any
	threshold float64
}{
	"power":     {map[string]any{"LTPower": 250}, 250},
	"heartrate": {map[string]any{"LTHR": 160, "maxHR": 190, "restingHR": 50}, 160},
	"speed":     {map[string]any{"speed": 4.0, "distance": 3000}, 4.0},
}

// zoneProbeMethods are the method numbers tried. Seen in practice: power 1-7,
// heart rate 1-5 and 31, speed 2, 5 and 14. Unknown numbers return 400.
var zoneProbeMethods = []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 31}

type ZoneMethodsInput struct {
	Metric string `json:"metric,omitempty" jsonschema:"Limit results to one metric: power, heartrate, or speed. Omit to return all three."`
}

type ZoneMethod struct {
	Method           int      `json:"method"`
	ZoneCount        int      `json:"zoneCount"`
	Labels           []string `json:"labels"`
	DerivesThreshold bool     `json:"derivesThreshold"`
}

type ZoneMethodsOutput struct {
	Methods      map[string][]ZoneMethod `json:"methods"`
	ServerErrors map[string][]int        `json:"serverErrors,omitempty"`
}

type cachedZoneMetric struct {
	methods      []ZoneMethod
	serverErrors []int
	expiresAt    time.Time
}

func (r *registrar) registerZoneMethodsTool() {
	var cacheMu sync.Mutex
	cache := make(map[string]cachedZoneMetric)

	addToolWithSchema(r, "get_zone_methods",
		"List the zone calculation methods TrainingPeaks offers per metric (power, heartrate, speed), each with its method number, zone count, labels, and whether it derives the threshold from a test. Results are cached in memory for 24 hours. Read-only: calls the zone calculator with sample values and saves nothing.",
		func(s *jsonschema.Schema) {
			setPropEnum(s, "metric", "power", "heartrate", "speed")
		},
		func(ctx context.Context, input ZoneMethodsInput) (*ZoneMethodsOutput, error) {
			metrics := []string{"power", "heartrate", "speed"}
			if input.Metric != "" {
				if _, ok := zoneProbes[input.Metric]; !ok {
					return nil, fmt.Errorf("metric must be power, heartrate or speed, got %q", input.Metric)
				}
				metrics = []string{input.Metric}
			}

			now := time.Now()
			out := &ZoneMethodsOutput{Methods: make(map[string][]ZoneMethod, len(metrics))}
			var missing []string

			cacheMu.Lock()
			for _, m := range metrics {
				if entry, ok := cache[m]; ok && now.Before(entry.expiresAt) {
					out.Methods[m] = slices.Clone(entry.methods)
					if len(entry.serverErrors) > 0 {
						if out.ServerErrors == nil {
							out.ServerErrors = map[string][]int{}
						}
						out.ServerErrors[m] = slices.Clone(entry.serverErrors)
					}
				} else {
					missing = append(missing, m)
				}
			}
			cacheMu.Unlock()

			if len(missing) == 0 {
				return out, nil
			}

			user, err := r.client.User.Get(ctx)
			if err != nil {
				return nil, err
			}

			var mu sync.Mutex
			var serverErr error
			probedMethods := make(map[string][]ZoneMethod, len(missing))
			probedErrors := make(map[string][]int)
			for _, m := range missing {
				probedMethods[m] = []ZoneMethod{}
			}

			g, gctx := errgroup.WithContext(ctx)
			g.SetLimit(8)
			for _, metric := range missing {
				probe := zoneProbes[metric]
				for _, method := range zoneProbeMethods {
					g.Go(func() error {
						body := maps.Clone(probe.body)
						body["zoneType"] = method
						calc, err := r.client.Settings.CalculateZones(gctx, user.ID, metric, method, body)
						if err != nil {
							var apiErr *api.Error
							if !errors.As(err, &apiErr) {
								return err
							}
							switch {
							case apiErr.StatusCode == http.StatusBadRequest || apiErr.StatusCode == http.StatusNotFound:
								return nil // not a method for this metric
							case apiErr.StatusCode >= http.StatusInternalServerError:
								mu.Lock()
								serverErr = err
								probedErrors[metric] = append(probedErrors[metric], method)
								mu.Unlock()
								return nil
							}
							return err
						}
						if len(calc.Zones) == 0 {
							return nil
						}
						zm := ZoneMethod{Method: method, ZoneCount: len(calc.Zones)}
						for _, z := range calc.Zones {
							zm.Labels = append(zm.Labels, z.Label)
						}
						derived := calc.LactateThreshold
						if derived == nil {
							derived = calc.ThresholdSpeed
						}
						zm.DerivesThreshold = derived != nil && math.Abs(*derived-probe.threshold)/probe.threshold > 0.02

						mu.Lock()
						probedMethods[metric] = append(probedMethods[metric], zm)
						mu.Unlock()
						return nil
					})
				}
			}
			if err := g.Wait(); err != nil {
				return nil, err
			}

			found := 0
			for _, m := range missing {
				methods := probedMethods[m]
				slices.SortFunc(methods, func(a, b ZoneMethod) int { return cmp.Compare(a.Method, b.Method) })
				found += len(methods)
				out.Methods[m] = methods

				errs := probedErrors[m]
				slices.Sort(errs)
				if len(errs) > 0 {
					if out.ServerErrors == nil {
						out.ServerErrors = map[string][]int{}
					}
					out.ServerErrors[m] = errs
				}
			}
			if found == 0 && len(out.Methods) == len(missing) && serverErr != nil {
				return nil, serverErr
			}

			// Cache any metric where at least one method was discovered cleanly.
			cacheMu.Lock()
			for _, m := range missing {
				if len(probedMethods[m]) > 0 {
					cache[m] = cachedZoneMetric{
						methods:      slices.Clone(probedMethods[m]),
						serverErrors: slices.Clone(probedErrors[m]),
						expiresAt:    time.Now().Add(zoneMethodsCacheTTL),
					}
				}
			}
			cacheMu.Unlock()

			return out, nil
		})
}
