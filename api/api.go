// Package api provides a Go client for the TrainingPeaks API.
package api

import (
	"errors"
	"log/slog"
	"net/http"
	"time"
)

// Client is the TrainingPeaks API client.
type Client struct {
	User        *UserService
	Workouts    *WorkoutsService
	Analysis    *AnalysisService
	Performance *PerformanceService
	Metrics     *MetricsService
	Peaks       *PeaksService
	Files       *FilesService
	Equipment   *EquipmentService
	Events      *EventsService
	Settings    *SettingsService
	Calendar    *CalendarService
	Library     *LibraryService
	Strength    *StrengthService
	Groups      *GroupsService

	http *httpClient
}

// NewClient creates a new TrainingPeaks API client.
func NewClient(opts ...Option) (*Client, error) {
	cfg := &config{
		baseURL:         defaultBaseURL,
		analysisBaseURL: defaultAnalysisBaseURL,
		// Bounded overall timeout so a hung TrainingPeaks response can never
		// wedge a tool call forever; large detail-data payloads fit comfortably.
		httpClient: &http.Client{Timeout: 90 * time.Second},
		logger:     slog.Default(),
	}

	for _, opt := range opts {
		opt(cfg)
	}

	if cfg.tokenSource == nil {
		return nil, errors.New("api: token source required (use WithTokenSource or WithToken)")
	}

	h := newHTTPClient(cfg.baseURL, cfg.analysisBaseURL, cfg.httpClient, cfg.tokenSource, cfg.logger)

	c := &Client{http: h}
	c.User = &UserService{client: h}
	c.Workouts = &WorkoutsService{client: h}
	c.Analysis = &AnalysisService{client: h}
	c.Performance = &PerformanceService{client: h}
	c.Metrics = &MetricsService{client: h}
	c.Peaks = &PeaksService{client: h}
	c.Files = &FilesService{client: h}
	c.Equipment = &EquipmentService{client: h}
	c.Events = &EventsService{client: h}
	c.Settings = &SettingsService{client: h}
	c.Calendar = &CalendarService{client: h}
	c.Library = &LibraryService{client: h}
	c.Strength = &StrengthService{client: h}
	c.Groups = &GroupsService{client: h}

	return c, nil
}
