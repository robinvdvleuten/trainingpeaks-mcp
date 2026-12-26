package mcp

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"net/http"
	"slices"
	"sync"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/robinvdvleuten/trainingpeaks-mcp/api"
	"golang.org/x/sync/errgroup"
)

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
	Metric string `json:"metric,omitempty"`
}

type ZoneMethod struct {
	Method    int      `json:"method"`
	ZoneCount int      `json:"zoneCount"`
	Labels    []string `json:"labels"`
	// DerivesThreshold is true when the calculator returned a threshold more
	// than 2% away from the sample input: the method derives it from a test, so
	// a threshold cannot be set directly.
	DerivesThreshold bool `json:"derivesThreshold"`
}

type ZoneMethodsOutput struct {
	Methods map[string][]ZoneMethod `json:"methods"`
	// ServerErrors lists the method numbers per metric that TrainingPeaks answered
	// with a server error, so whether they exist is unknown.
	ServerErrors map[string][]int `json:"serverErrors,omitempty"`
}

func registerZoneMethodsTool(server *mcp.Server, client *api.Client, logger *slog.Logger) {
	addTool(server, logger, &mcp.Tool{
		Name:        "get_zone_methods",
		Description: "List the zone calculation methods TrainingPeaks offers per metric (power, heartrate, speed), each with its method number, zone count and zone labels. TrainingPeaks settings store only the method number; use this to see what a calculationMethod in get_settings means. derivesThreshold marks methods that derive the threshold from a test. serverErrors, if present, lists method numbers TrainingPeaks answered with a server error, so whether they exist is unknown. Optional metric (power, heartrate or speed) limits the result to one metric. Uses the signed-in user's own account, no athleteId needed. Read-only: it calls the zone calculator with sample values, which saves nothing.",
	}, func(ctx context.Context, req *mcp.CallToolRequest, input ZoneMethodsInput) (
		*mcp.CallToolResult, *ZoneMethodsOutput, error,
	) {
		metrics := []string{"power", "heartrate", "speed"}
		if input.Metric != "" {
			if _, ok := zoneProbes[input.Metric]; !ok {
				return nil, nil, fmt.Errorf("metric must be power, heartrate or speed, got %q", input.Metric)
			}
			metrics = []string{input.Metric}
		}

		user, err := client.User.Get(ctx)
		if err != nil {
			return nil, nil, err
		}

		out := &ZoneMethodsOutput{Methods: make(map[string][]ZoneMethod, len(metrics))}
		var mu sync.Mutex
		var serverErr error
		g, ctx := errgroup.WithContext(ctx)
		g.SetLimit(8)
		for _, metric := range metrics {
			out.Methods[metric] = []ZoneMethod{}
			probe := zoneProbes[metric]
			for _, method := range zoneProbeMethods {
				g.Go(func() error {
					body := map[string]any{"zoneType": method}
					for k, v := range probe.body {
						body[k] = v
					}
					calc, err := client.Settings.CalculateZones(ctx, user.ID, metric, method, body)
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
							defer mu.Unlock()
							serverErr = err
							if out.ServerErrors == nil {
								out.ServerErrors = map[string][]int{}
							}
							out.ServerErrors[metric] = append(out.ServerErrors[metric], method)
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
					out.Methods[metric] = append(out.Methods[metric], zm)
					mu.Unlock()
					return nil
				})
			}
		}
		if err := g.Wait(); err != nil {
			return nil, nil, err
		}
		found := 0
		for _, methods := range out.Methods {
			found += len(methods)
			slices.SortFunc(methods, func(a, b ZoneMethod) int { return a.Method - b.Method })
		}
		if found == 0 && serverErr != nil {
			return nil, nil, serverErr
		}
		for _, methods := range out.ServerErrors {
			slices.Sort(methods)
		}
		return nil, out, nil
	})
}
