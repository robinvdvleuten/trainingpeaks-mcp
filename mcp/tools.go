package mcp

import (
	"context"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"time"

	"github.com/google/jsonschema-go/jsonschema"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/robinvdvleuten/trainingpeaks-mcp/api"
	"golang.org/x/sync/errgroup"
)

type registrar struct {
	server *mcp.Server
	client *api.Client
	logger *slog.Logger
}

// resolveAthleteID returns athleteID when explicitly given (>0), otherwise
// resolves the signed-in user's default athleteId from the cached profile.
func (r *registrar) resolveAthleteID(ctx context.Context, athleteID int) (int, error) {
	if athleteID > 0 {
		return athleteID, nil
	}
	user, err := r.client.User.Get(ctx)
	if err != nil {
		return 0, fmt.Errorf("resolve default athleteId: %w", err)
	}
	return user.AthleteID, nil
}

// registerTools registers all MCP tools. Tools that mutate TrainingPeaks data
// are omitted entirely when readOnly is set.
func registerTools(server *mcp.Server, client *api.Client, logger *slog.Logger, readOnly bool) {
	r := &registrar{server: server, client: client, logger: logger}
	r.registerReadTools()
	r.registerZoneMethodsTool()
	if !readOnly {
		r.registerWriteTools()
	}
}

// addTool registers a read-only tool, logging each call.
func addTool[In, Out any](r *registrar, name, description string, handler func(context.Context, In) (Out, error)) {
	addToolWithSchema(r, name, description, nil, handler)
}

// addToolWithSchema registers a read-only tool with custom InputSchema constraints (such as enums).
func addToolWithSchema[In, Out any](r *registrar, name, description string, customizeInput func(*jsonschema.Schema), handler func(context.Context, In) (Out, error)) {
	destructive, openWorld := false, true
	tool := &mcp.Tool{
		Name:        name,
		Description: description,
		InputSchema: inputSchemaFor[In](customizeInput),
		Annotations: &mcp.ToolAnnotations{
			ReadOnlyHint:    true,
			DestructiveHint: &destructive,
			OpenWorldHint:   &openWorld,
		},
	}
	registerTool(r, tool, handler)
}

// addWriteTool registers a tool that changes TrainingPeaks data. destructive
// marks tools that overwrite or remove data; idempotent marks tools whose
// repeated calls have no further effect (creates and comments are not).
func addWriteTool[In, Out any](r *registrar, name, description string, destructive, idempotent bool, handler func(context.Context, In) (Out, error)) {
	openWorld := true
	tool := &mcp.Tool{
		Name:        name,
		Description: description,
		InputSchema: inputSchemaFor[In](nil),
		Annotations: &mcp.ToolAnnotations{
			DestructiveHint: &destructive,
			IdempotentHint:  idempotent,
			OpenWorldHint:   &openWorld,
		},
	}
	registerTool(r, tool, handler)
}

func registerTool[In, Out any](r *registrar, tool *mcp.Tool, handler func(context.Context, In) (Out, error)) {
	wrapped := func(ctx context.Context, _ *mcp.CallToolRequest, input In) (*mcp.CallToolResult, Out, error) {
		start := time.Now()
		r.logger.InfoContext(ctx, "tool call started", "tool", tool.Name)

		output, err := handler(ctx, input)
		if err != nil {
			r.logger.ErrorContext(ctx, "tool call failed", "tool", tool.Name, "duration", time.Since(start), "error", err)
			return nil, output, err
		}

		r.logger.InfoContext(ctx, "tool call completed", "tool", tool.Name, "duration", time.Since(start))
		return nil, output, nil
	}
	tool.OutputSchema = sanitizedSchemaFor[Out]()
	mcp.AddTool(r.server, tool, wrapped)
}

type OptionalAthleteInput struct {
	AthleteID int `json:"athleteId,omitempty" jsonschema:"Athlete ID. Optional — defaults to the signed-in athlete; pass an athleteId from get_profile when coaching another athlete."`
}

type CalendarInput struct {
	AthleteID int      `json:"athleteId,omitempty" jsonschema:"Athlete ID. Optional — defaults to the signed-in athlete."`
	StartDate string   `json:"startDate" jsonschema:"Start date inclusive in YYYY-MM-DD format."`
	EndDate   string   `json:"endDate" jsonschema:"End date inclusive in YYYY-MM-DD format."`
	Include   []string `json:"include,omitempty" jsonschema:"Calendar sections to fetch: workouts, strength, events, notes, availability, atp. Defaults to [workouts, strength]."`
}

type CalendarOutput struct {
	StartDate        string                       `json:"startDate"`
	EndDate          string                       `json:"endDate"`
	Workouts         []api.WorkoutSummary         `json:"workouts,omitempty"`
	StrengthWorkouts []api.StrengthWorkoutSummary `json:"strengthWorkouts,omitempty"`
	Events           []api.RaceEvent              `json:"events,omitempty"`
	Notes            []api.CalendarNote           `json:"notes,omitempty"`
	Availability     []api.Availability           `json:"availability,omitempty"`
	ATP              []map[string]any             `json:"atp,omitempty"`
}

type GetWorkoutInput struct {
	AthleteID        int      `json:"athleteId,omitempty" jsonschema:"Athlete ID. Optional — defaults to the signed-in athlete."`
	WorkoutID        int      `json:"workoutId" jsonschema:"Workout ID from get_calendar or get_weekly_summary."`
	Kind             string   `json:"kind,omitempty" jsonschema:"Workout kind: endurance (default) or strength."`
	Include          []string `json:"include,omitempty" jsonschema:"Extra sections to fetch. For endurance: details, detail_data, samples, analysis, time_series, comments, private_note, personal_records. For strength: summary (lighter than full structure)."`
	TimeSeriesFields []string `json:"timeSeriesFields,omitempty" jsonschema:"When analysis time series is included, limit each point to time plus these fields (e.g. Power, HeartRate)."`
}

type WorkoutOutput struct {
	Workout         *api.WorkoutSummary         `json:"workout,omitempty"`
	Details         *api.WorkoutDetails         `json:"details,omitempty"`
	DetailData      *api.WorkoutDetailData      `json:"detailData,omitempty"`
	Analysis        *api.WorkoutAnalysis        `json:"analysis,omitempty"`
	Comments        []map[string]any            `json:"comments,omitempty"`
	PrivateNote     map[string]any              `json:"privateNote,omitempty"`
	PersonalRecords *api.PersonalRecordWorkout  `json:"personalRecords,omitempty"`
	Strength        *api.StrengthWorkoutDetail  `json:"strength,omitempty"`
	StrengthSummary *api.StrengthWorkoutSummary `json:"strengthSummary,omitempty"`
}

type PerformanceInput struct {
	AthleteID   int    `json:"athleteId,omitempty" jsonschema:"Athlete ID. Optional — defaults to the signed-in athlete."`
	StartDate   string `json:"startDate" jsonschema:"Start date inclusive in YYYY-MM-DD format."`
	EndDate     string `json:"endDate" jsonschema:"End date inclusive in YYYY-MM-DD format."`
	ATLConstant int    `json:"atlConstant,omitempty" jsonschema:"ATL decay constant in days (default 7)."`
	CTLConstant int    `json:"ctlConstant,omitempty" jsonschema:"CTL decay constant in days (default 42)."`
}

type PeaksInput struct {
	AthleteID int    `json:"athleteId,omitempty" jsonschema:"Athlete ID. Optional — defaults to the signed-in athlete."`
	Sport     string `json:"sport" jsonschema:"Sport to query: Bike or Run."`
	PRType    string `json:"prType,omitempty" jsonschema:"Specific PR type (e.g. power5min, speed5K). Omit to query every PR type for the sport in parallel."`
	StartDate string `json:"startDate,omitempty" jsonschema:"Optional range start (YYYY-MM-DD). Defaults to ~10 years ago."`
	EndDate   string `json:"endDate,omitempty" jsonschema:"Optional range end (YYYY-MM-DD). Defaults to today."`
	Limit     int    `json:"limit,omitempty" jsonschema:"Maximum records to keep per PR type in TrainingPeaks rank order (rank 0 is best; use 1 when only the best matters)."`
}

type PeaksOutput struct {
	Peaks []map[string]any `json:"peaks"`
}

type HealthMetricsInput struct {
	AthleteID int      `json:"athleteId,omitempty" jsonschema:"Athlete ID. Optional — defaults to the signed-in athlete."`
	StartDate string   `json:"startDate" jsonschema:"Start date inclusive in YYYY-MM-DD format."`
	EndDate   string   `json:"endDate" jsonschema:"End date inclusive in YYYY-MM-DD format."`
	Include   []string `json:"include,omitempty" jsonschema:"Sections to fetch: metrics, nutrition. Defaults to [metrics]."`
}

type HealthMetricsOutput struct {
	Metrics   []map[string]any `json:"metrics,omitempty"`
	Nutrition []map[string]any `json:"nutrition,omitempty"`
}

type EventsInput struct {
	AthleteID int    `json:"athleteId,omitempty" jsonschema:"Athlete ID. Optional — defaults to the signed-in athlete."`
	Mode      string `json:"mode,omitempty" jsonschema:"Query mode: range (requires startDate and endDate), focus (focus race), next (next planned event), or omit with no dates to return both focus and next."`
	StartDate string `json:"startDate,omitempty" jsonschema:"Start date inclusive in YYYY-MM-DD format (for range mode)."`
	EndDate   string `json:"endDate,omitempty" jsonschema:"End date inclusive in YYYY-MM-DD format (for range mode)."`
}

type EventsOutput struct {
	Events      []api.RaceEvent `json:"events,omitempty"`
	FocusEvent  *api.RaceEvent  `json:"focusEvent,omitempty"`
	NextPlanned *api.RaceEvent  `json:"nextPlannedEvent,omitempty"`
}

type EquipmentOutput struct {
	Equipment []api.Equipment `json:"equipment"`
}

type SettingsInput struct {
	AthleteID         int  `json:"athleteId,omitempty" jsonschema:"Athlete ID. Optional — defaults to the signed-in athlete."`
	IncludePoolLength bool `json:"includePoolLength,omitempty" jsonschema:"Also include pool length settings."`
}

type SettingsOutput struct {
	Settings   *api.AthleteSettings `json:"settings"`
	PoolLength map[string]any       `json:"poolLength,omitempty"`
}

type WorkoutTypesOutput struct {
	WorkoutTypes []api.WorkoutType `json:"workoutTypes"`
}

type CalendarNoteInput struct {
	AthleteID       int  `json:"athleteId,omitempty" jsonschema:"Athlete ID. Optional — defaults to the signed-in athlete."`
	NoteID          int  `json:"noteId" jsonschema:"Calendar note ID from get_calendar (with include: [notes])."`
	IncludeComments bool `json:"includeComments,omitempty" jsonschema:"Also include the note's comment thread."`
}

type CalendarNoteOutput struct {
	Note     *api.CalendarNote `json:"note"`
	Comments []map[string]any  `json:"comments,omitempty"`
}

type LibrariesInput struct {
	LibraryID       int  `json:"libraryId,omitempty" jsonschema:"Library ID. Omit to list all libraries; set to list items in that library."`
	ItemID          int  `json:"itemId,omitempty" jsonschema:"Item ID within libraryId. Set with libraryId to fetch a single item."`
	IncludeStrength bool `json:"includeStrength,omitempty" jsonschema:"When libraryId is set without itemId, also include structured strength workout templates."`
}

type LibrariesOutput struct {
	Libraries     []map[string]any          `json:"libraries,omitempty"`
	Items         []map[string]any          `json:"items,omitempty"`
	Item          map[string]any            `json:"item,omitempty"`
	StrengthItems []api.StrengthLibraryItem `json:"strengthItems,omitempty"`
}

type SearchExercisesInput struct {
	Query       string `json:"query,omitempty" jsonschema:"Case-insensitive search query matching title, alternate titles, and muscle groups."`
	MuscleGroup string `json:"muscleGroup,omitempty" jsonschema:"Filter by primary or secondary muscle group (e.g. Quads, Hamstrings, Abs)."`
	Limit       int    `json:"limit,omitempty" jsonschema:"Maximum exercises to return (1-100, default 20)."`
}

type ExercisesOutput struct {
	Exercises []api.StrengthLibraryExercise `json:"exercises"`
	Count     int                           `json:"count"`
}

type TrainingPlansInput struct {
	PlanID          int  `json:"planId,omitempty" jsonschema:"Training plan ID. Omit to list all plans; set to fetch one plan's weekly breakdown and applications."`
	IncludeWorkouts bool `json:"includeWorkouts,omitempty" jsonschema:"When planId is set, also include all workouts scheduled inside the plan."`
}

type TrainingPlansOutput struct {
	Plans    []map[string]any `json:"plans,omitempty"`
	Plan     map[string]any   `json:"plan,omitempty"`
	Workouts []map[string]any `json:"workouts,omitempty"`
}

type CoachGroupsInput struct {
	GroupID int `json:"groupId,omitempty" jsonschema:"Group ID. Omit to list all coach athlete groups; set to list the athletes in that group."`
}

type CoachGroupsOutput struct {
	Groups  []api.AthleteGroup `json:"groups,omitempty"`
	Members *api.GroupMembers  `json:"members,omitempty"`
}

func (r *registrar) registerReadTools() {
	addTool(r, "get_profile",
		"Get the signed-in user's profile, default athleteId, and visible athlete roster (the user themselves for an athlete account, or coached athletes for a coach). Other tools default athleteId to this user when omitted.",
		func(ctx context.Context, _ struct{}) (*api.User, error) {
			return r.client.User.Get(ctx)
		})

	addToolWithSchema(r, "get_calendar",
		"Get TrainingPeaks calendar items for a date range. By default returns both endurance workouts (with planned targets and normalized interval structure; totalTime/totalTimePlanned are decimal hours, distance is meters) and structured strength workouts. Use include to also fetch events, notes, availability, or atp.",
		func(s *jsonschema.Schema) {
			setArrayPropEnum(s, "include", "workouts", "strength", "events", "notes", "availability", "atp")
		},
		func(ctx context.Context, in CalendarInput) (*CalendarOutput, error) {
			athleteID, err := r.resolveAthleteID(ctx, in.AthleteID)
			if err != nil {
				return nil, err
			}

			explicit := len(in.Include) > 0
			wanted, err := parseIncludeSet(in.Include,
				[]string{"workouts", "strength"},
				[]string{"workouts", "strength", "events", "notes", "availability", "atp"},
			)
			if err != nil {
				return nil, err
			}

			out := &CalendarOutput{StartDate: in.StartDate, EndDate: in.EndDate}
			g, gctx := errgroup.WithContext(ctx)

			if wanted["workouts"] {
				g.Go(func() error {
					w, err := r.client.Workouts.List(gctx, athleteID, in.StartDate, in.EndDate)
					if err != nil {
						return err
					}
					out.Workouts = w
					return nil
				})
			}
			if wanted["strength"] {
				g.Go(func() error {
					sw, err := r.client.Strength.List(gctx, athleteID, in.StartDate, in.EndDate)
					if err != nil {
						// When strength was only included by default, ignore 404 for accounts without Strength.
						if !explicit && api.IsNotFound(err) {
							return nil
						}
						return err
					}
					out.StrengthWorkouts = sw
					return nil
				})
			}
			if wanted["events"] {
				g.Go(func() error {
					ev, err := r.client.Events.List(gctx, athleteID, in.StartDate, in.EndDate)
					if err != nil {
						return err
					}
					out.Events = ev
					return nil
				})
			}
			if wanted["notes"] {
				g.Go(func() error {
					notes, err := r.client.Calendar.GetNotes(gctx, athleteID, in.StartDate, in.EndDate)
					if err != nil {
						return err
					}
					out.Notes = notes
					return nil
				})
			}
			if wanted["availability"] {
				g.Go(func() error {
					av, err := r.client.Calendar.GetAvailability(gctx, athleteID, in.StartDate, in.EndDate)
					if err != nil {
						return err
					}
					out.Availability = av
					return nil
				})
			}
			if wanted["atp"] {
				g.Go(func() error {
					atp, err := r.client.Calendar.GetATP(gctx, athleteID, in.StartDate, in.EndDate)
					if err != nil {
						return err
					}
					out.ATP = atp
					return nil
				})
			}

			if err := g.Wait(); err != nil {
				return nil, err
			}
			return out, nil
		})

	addToolWithSchema(r, "get_workout",
		"Inspect a single endurance or strength workout by ID. For endurance workouts, returns the workout summary by default; pass include to fetch deeper data in parallel: details (zone times, mean-max curves), detail_data (totalStats, per-lap lapsStats, peak curves, GPS bounds), samples (detail_data plus raw time series), analysis (Peaksware v2 totals, channels, zones, laps), time_series (analysis plus raw time-series points), comments, private_note, personal_records. For kind=strength, returns full blocks/prescriptions/sets (or pass include=[\"summary\"] for the lighter completion summary).",
		func(s *jsonschema.Schema) {
			setPropEnum(s, "kind", "endurance", "strength")
			setArrayPropEnum(s, "include",
				"details", "detail_data", "samples", "analysis", "time_series",
				"comments", "private_note", "personal_records", "summary",
			)
		},
		func(ctx context.Context, in GetWorkoutInput) (*WorkoutOutput, error) {
			kind := strings.ToLower(strings.TrimSpace(in.Kind))
			if kind == "" {
				kind = "endurance"
			}
			if kind == "strength" {
				wanted, err := parseIncludeSet(in.Include, nil, []string{"summary"})
				if err != nil {
					return nil, err
				}
				if wanted["summary"] {
					sum, err := r.client.Strength.GetSummary(ctx, in.WorkoutID)
					if err != nil {
						return nil, err
					}
					return &WorkoutOutput{StrengthSummary: sum}, nil
				}
				detail, err := r.client.Strength.Get(ctx, in.WorkoutID)
				if err != nil {
					return nil, err
				}
				return &WorkoutOutput{Strength: detail}, nil
			}
			if kind != "endurance" {
				return nil, fmt.Errorf("kind must be endurance or strength, got %q", in.Kind)
			}

			athleteID, err := r.resolveAthleteID(ctx, in.AthleteID)
			if err != nil {
				return nil, err
			}

			wanted, err := parseIncludeSet(in.Include, nil, []string{
				"details", "detail_data", "samples", "analysis", "time_series",
				"comments", "private_note", "personal_records",
			})
			if err != nil {
				return nil, err
			}

			out := &WorkoutOutput{}
			g, gctx := errgroup.WithContext(ctx)

			// Always fetch the base workout summary.
			g.Go(func() error {
				w, err := r.client.Workouts.Get(gctx, athleteID, in.WorkoutID)
				if err != nil {
					return err
				}
				out.Workout = w
				if wanted["comments"] {
					if w.WorkoutComments != nil {
						out.Comments = w.WorkoutComments
					} else {
						out.Comments = []map[string]any{}
					}
				}
				return nil
			})

			if wanted["details"] {
				g.Go(func() error {
					d, err := r.client.Workouts.GetDetails(gctx, athleteID, in.WorkoutID)
					if err != nil {
						return err
					}
					out.Details = d
					return nil
				})
			}
			if wanted["detail_data"] || wanted["samples"] {
				includeSamples := wanted["samples"]
				g.Go(func() error {
					dd, err := r.client.Workouts.GetDetailData(gctx, athleteID, in.WorkoutID, includeSamples)
					if err != nil {
						return err
					}
					out.DetailData = dd
					return nil
				})
			}
			if wanted["analysis"] || wanted["time_series"] || len(in.TimeSeriesFields) > 0 {
				includeTS := wanted["time_series"] || len(in.TimeSeriesFields) > 0
				g.Go(func() error {
					a, err := r.client.Analysis.GetWorkoutAnalysis(gctx, athleteID, in.WorkoutID, includeTS, in.TimeSeriesFields)
					if err != nil {
						return err
					}
					out.Analysis = a
					return nil
				})
			}
			if wanted["private_note"] {
				g.Go(func() error {
					note, err := r.client.Workouts.GetPrivateWorkoutNote(gctx, in.WorkoutID)
					if err != nil {
						return err
					}
					out.PrivateNote = note
					return nil
				})
			}
			if wanted["personal_records"] {
				g.Go(func() error {
					prs, err := r.client.Peaks.GetPersonalRecordWorkout(gctx, athleteID, in.WorkoutID)
					if err != nil {
						return err
					}
					out.PersonalRecords = prs
					return nil
				})
			}

			if err := g.Wait(); err != nil {
				return nil, err
			}
			return out, nil
		})

	addTool(r, "get_weekly_summary",
		"Get a Monday-Sunday weekly summary with endurance workouts, actual and planned TSS and duration hours (summed only from workouts that report each value; planned values never substitute for missing actuals), and end-of-week CTL/ATL/TSB.",
		func(ctx context.Context, in WeeklySummaryInput) (*WeeklySummaryOutput, error) {
			athleteID, err := r.resolveAthleteID(ctx, in.AthleteID)
			if err != nil {
				return nil, err
			}
			return weeklySummary(ctx, r.client, athleteID, in.WeekOf, time.Now)
		})

	addTool(r, "get_performance",
		"Get TrainingPeaks Performance Management Chart data (CTL, ATL, TSB, TSS, IF) for a date range.",
		func(ctx context.Context, in PerformanceInput) (*api.PerformanceDataResponse, error) {
			athleteID, err := r.resolveAthleteID(ctx, in.AthleteID)
			if err != nil {
				return nil, err
			}
			return r.client.Performance.GetData(ctx, athleteID, in.StartDate, in.EndDate, &api.PerformanceDataOptions{
				ATLConstant: in.ATLConstant,
				CTLConstant: in.CTLConstant,
			})
		})

	addToolWithSchema(r, "get_peaks",
		"Get personal records / peak performances for Bike or Run. Pass prType (e.g. power5min, speed5K) for one curve, or omit prType to query every PR type for that sport in parallel (each record tagged with prType).",
		func(s *jsonschema.Schema) {
			setPropEnum(s, "sport", "Bike", "Run")
		},
		func(ctx context.Context, in PeaksInput) (*PeaksOutput, error) {
			athleteID, err := r.resolveAthleteID(ctx, in.AthleteID)
			if err != nil {
				return nil, err
			}
			opts := &api.ListPeaksOptions{
				StartDate: in.StartDate,
				EndDate:   in.EndDate,
				Limit:     in.Limit,
			}
			var peaks []map[string]any
			if in.PRType != "" {
				peaks, err = r.client.Peaks.Get(ctx, athleteID, in.Sport, in.PRType, opts)
			} else {
				peaks, err = r.client.Peaks.GetAll(ctx, athleteID, in.Sport, opts)
			}
			if err != nil {
				return nil, err
			}
			return &PeaksOutput{Peaks: peaks}, nil
		})

	addToolWithSchema(r, "get_health_metrics",
		"Get daily health metrics (weight, pulse, HRV, sleep, SpO2, steps, etc.) and/or nutrition entries for a date range.",
		func(s *jsonschema.Schema) {
			setArrayPropEnum(s, "include", "metrics", "nutrition")
		},
		func(ctx context.Context, in HealthMetricsInput) (*HealthMetricsOutput, error) {
			athleteID, err := r.resolveAthleteID(ctx, in.AthleteID)
			if err != nil {
				return nil, err
			}
			wanted, err := parseIncludeSet(in.Include, []string{"metrics"}, []string{"metrics", "nutrition"})
			if err != nil {
				return nil, err
			}

			out := &HealthMetricsOutput{}
			g, gctx := errgroup.WithContext(ctx)
			if wanted["metrics"] {
				g.Go(func() error {
					m, err := r.client.Metrics.GetConsolidatedTimedMetrics(gctx, athleteID, in.StartDate, in.EndDate)
					if err != nil {
						return err
					}
					out.Metrics = m
					return nil
				})
			}
			if wanted["nutrition"] {
				g.Go(func() error {
					n, err := r.client.Metrics.GetNutrition(gctx, athleteID, in.StartDate, in.EndDate)
					if err != nil {
						return err
					}
					out.Nutrition = n
					return nil
				})
			}
			if err := g.Wait(); err != nil {
				return nil, err
			}
			return out, nil
		})

	addToolWithSchema(r, "get_events",
		"Get race and goal events. Pass startDate and endDate (mode=range) for a date window, mode=focus for the A-priority focus event, mode=next for the next planned event, or omit dates and mode to fetch both focus and next.",
		func(s *jsonschema.Schema) {
			setPropEnum(s, "mode", "range", "focus", "next")
		},
		func(ctx context.Context, in EventsInput) (*EventsOutput, error) {
			athleteID, err := r.resolveAthleteID(ctx, in.AthleteID)
			if err != nil {
				return nil, err
			}
			mode := strings.ToLower(strings.TrimSpace(in.Mode))
			if mode == "" && (in.StartDate != "" || in.EndDate != "") {
				mode = "range"
			}

			out := &EventsOutput{}
			switch mode {
			case "range":
				events, err := r.client.Events.List(ctx, athleteID, in.StartDate, in.EndDate)
				if err != nil {
					return nil, err
				}
				out.Events = events
			case "focus":
				ev, err := r.client.Events.GetFocusEvent(ctx, athleteID)
				if err != nil {
					return nil, err
				}
				out.FocusEvent = ev
			case "next":
				ev, err := r.client.Events.GetNextPlannedEvent(ctx, athleteID)
				if err != nil {
					return nil, err
				}
				out.NextPlanned = ev
			case "":
				g, gctx := errgroup.WithContext(ctx)
				g.Go(func() error {
					ev, err := r.client.Events.GetFocusEvent(gctx, athleteID)
					if err != nil {
						if api.IsNotFound(err) {
							return nil
						}
						return err
					}
					out.FocusEvent = ev
					return nil
				})
				g.Go(func() error {
					ev, err := r.client.Events.GetNextPlannedEvent(gctx, athleteID)
					if err != nil {
						if api.IsNotFound(err) {
							return nil
						}
						return err
					}
					out.NextPlanned = ev
					return nil
				})
				if err := g.Wait(); err != nil {
					return nil, err
				}
			default:
				return nil, fmt.Errorf("mode must be range, focus, or next, got %q", in.Mode)
			}
			return out, nil
		})

	addTool(r, "get_equipment",
		"Get all tracked gear (bikes, shoes, etc.) with distance totals (in meters) and retirement status.",
		func(ctx context.Context, in OptionalAthleteInput) (*EquipmentOutput, error) {
			athleteID, err := r.resolveAthleteID(ctx, in.AthleteID)
			if err != nil {
				return nil, err
			}
			equipment, err := r.client.Equipment.List(ctx, athleteID)
			if err != nil {
				return nil, err
			}
			return &EquipmentOutput{Equipment: equipment}, nil
		})

	addTool(r, "get_settings",
		"Get athlete profile settings and heart rate, power, and speed training zones. Optionally include pool length settings.",
		func(ctx context.Context, in SettingsInput) (*SettingsOutput, error) {
			athleteID, err := r.resolveAthleteID(ctx, in.AthleteID)
			if err != nil {
				return nil, err
			}
			out := &SettingsOutput{}
			g, gctx := errgroup.WithContext(ctx)
			g.Go(func() error {
				s, err := r.client.Settings.Get(gctx, athleteID)
				if err != nil {
					return err
				}
				out.Settings = s
				return nil
			})
			if in.IncludePoolLength {
				g.Go(func() error {
					p, err := r.client.Settings.GetPoolLengthSettings(gctx, athleteID)
					if err != nil {
						return err
					}
					out.PoolLength = p
					return nil
				})
			}
			if err := g.Wait(); err != nil {
				return nil, err
			}
			return out, nil
		})

	addTool(r, "get_workout_types",
		"Get the master list of TrainingPeaks workout types and subtypes (cached in memory).",
		func(ctx context.Context, _ struct{}) (*WorkoutTypesOutput, error) {
			types, err := r.client.Calendar.GetWorkoutTypes(ctx)
			if err != nil {
				return nil, err
			}
			return &WorkoutTypesOutput{WorkoutTypes: types}, nil
		})

	addTool(r, "get_calendar_note",
		"Get a single calendar note by ID, optionally including its comment thread.",
		func(ctx context.Context, in CalendarNoteInput) (*CalendarNoteOutput, error) {
			athleteID, err := r.resolveAthleteID(ctx, in.AthleteID)
			if err != nil {
				return nil, err
			}
			out := &CalendarNoteOutput{}
			g, gctx := errgroup.WithContext(ctx)
			g.Go(func() error {
				note, err := r.client.Calendar.GetNote(gctx, athleteID, in.NoteID)
				if err != nil {
					return err
				}
				out.Note = note
				return nil
			})
			if in.IncludeComments {
				g.Go(func() error {
					comments, err := r.client.Calendar.GetNoteComments(gctx, athleteID, in.NoteID)
					if err != nil {
						return err
					}
					out.Comments = comments
					return nil
				})
			}
			if err := g.Wait(); err != nil {
				return nil, err
			}
			return out, nil
		})

	addTool(r, "get_libraries",
		"Browse TrainingPeaks workout libraries. Omit libraryId to list all libraries; pass libraryId to list its workout templates (set includeStrength=true to also include strength templates); pass libraryId and itemId for a single template.",
		func(ctx context.Context, in LibrariesInput) (*LibrariesOutput, error) {
			out := &LibrariesOutput{}
			switch {
			case in.LibraryID == 0:
				libs, err := r.client.Library.GetLibraries(ctx)
				if err != nil {
					return nil, err
				}
				out.Libraries = libs
			case in.ItemID > 0:
				item, err := r.client.Library.GetLibraryItem(ctx, in.LibraryID, in.ItemID)
				if err != nil {
					return nil, err
				}
				out.Item = item
			default:
				g, gctx := errgroup.WithContext(ctx)
				g.Go(func() error {
					items, err := r.client.Library.GetLibraryItems(gctx, in.LibraryID)
					if err != nil {
						return err
					}
					out.Items = items
					return nil
				})
				if in.IncludeStrength {
					g.Go(func() error {
						items, err := r.client.Strength.ListLibraryItems(gctx, in.LibraryID)
						if err != nil {
							return err
						}
						if items == nil {
							items = []api.StrengthLibraryItem{}
						}
						out.StrengthItems = items
						return nil
					})
				}
				if err := g.Wait(); err != nil {
					return nil, err
				}
			}
			return out, nil
		})

	addTool(r, "search_strength_exercises",
		"Search the TrainingPeaks strength workout builder exercise library (cached in memory). Provide query and/or muscleGroup.",
		func(ctx context.Context, in SearchExercisesInput) (*ExercisesOutput, error) {
			library, err := r.client.Strength.ListExercises(ctx)
			if err != nil {
				return nil, err
			}
			exercises, err := searchExercises(library, in.Query, in.MuscleGroup, in.Limit)
			if err != nil {
				return nil, err
			}
			return &ExercisesOutput{Exercises: exercises, Count: len(exercises)}, nil
		})

	addTool(r, "get_training_plans",
		"Get training plans the user owns, bought, or was shared. Omit planId to list all plans; pass planId for weekly duration/distance breakdowns and applications (set includeWorkouts=true to also list the plan's workouts).",
		func(ctx context.Context, in TrainingPlansInput) (*TrainingPlansOutput, error) {
			out := &TrainingPlansOutput{}
			if in.PlanID > 0 {
				plan, err := r.client.Plans.Get(ctx, in.PlanID)
				if err != nil {
					return nil, err
				}
				out.Plan = plan
				if in.IncludeWorkouts {
					_, workouts, err := r.client.Plans.GetWorkouts(ctx, in.PlanID)
					if err != nil {
						return nil, err
					}
					out.Workouts = workouts
				}
				return out, nil
			}
			plans, err := r.client.Plans.List(ctx)
			if err != nil {
				return nil, err
			}
			out.Plans = plans
			return out, nil
		})

	addTool(r, "get_coach_groups",
		"Coach accounts only. Omit groupId to list all athlete groups (tags); pass groupId to list the athletes in that group with names resolved from the coach's roster.",
		func(ctx context.Context, in CoachGroupsInput) (*CoachGroupsOutput, error) {
			out := &CoachGroupsOutput{}
			if in.GroupID > 0 {
				members, err := r.client.Groups.GetGroupMembers(ctx, in.GroupID)
				if err != nil {
					return nil, err
				}
				out.Members = members
				return out, nil
			}
			groups, err := r.client.Groups.ListGroups(ctx)
			if err != nil {
				return nil, err
			}
			out.Groups = groups
			return out, nil
		})
}

func parseIncludeSet(requested, defaults, allowed []string) (map[string]bool, error) {
	items := requested
	if len(items) == 0 {
		items = defaults
	}
	out := make(map[string]bool, len(items))
	for _, raw := range items {
		key := strings.ToLower(strings.TrimSpace(raw))
		if !slices.Contains(allowed, key) {
			return nil, fmt.Errorf("unknown include value %q (allowed: %s)", raw, strings.Join(allowed, ", "))
		}
		out[key] = true
	}
	return out, nil
}
