// Package api provides a Go client for the TrainingPeaks API.
package api

import (
	"log/slog"
	"net/http"
	"time"

	"golang.org/x/oauth2"
)

// Client is the TrainingPeaks API client.
type Client struct {
	User        *UserService
	Workouts    *WorkoutsService
	Analysis    *AnalysisService
	Performance *PerformanceService
	Metrics     *MetricsService
	Peaks       *PeaksService
	Equipment   *EquipmentService
	Events      *EventsService
	Settings    *SettingsService
	Calendar    *CalendarService
	Library     *LibraryService
	Strength    *StrengthService
	Groups      *GroupsService
	Plans       *PlansService
}

// NewClient creates a TrainingPeaks API client authenticated by ts.
func NewClient(ts oauth2.TokenSource, opts ...Option) *Client {
	h := &httpClient{
		baseURL:          defaultBaseURL,
		peakswareBaseURL: defaultPeakswareBaseURL,
		// Bounded overall timeout so a hung TrainingPeaks response can never
		// wedge a tool call forever; large detail-data payloads fit comfortably.
		client:      &http.Client{Timeout: 90 * time.Second},
		tokenSource: ts,
		logger:      slog.Default(),
		cache:       newResponseCache(),
	}
	for _, opt := range opts {
		opt(h)
	}

	return &Client{
		User:        &UserService{client: h},
		Workouts:    &WorkoutsService{client: h},
		Analysis:    &AnalysisService{client: h},
		Performance: &PerformanceService{client: h},
		Metrics:     &MetricsService{client: h},
		Peaks:       &PeaksService{client: h},
		Equipment:   &EquipmentService{client: h},
		Events:      &EventsService{client: h},
		Settings:    &SettingsService{client: h},
		Calendar:    &CalendarService{client: h},
		Library:     &LibraryService{client: h},
		Strength:    &StrengthService{client: h},
		Groups:      &GroupsService{client: h},
		Plans:       &PlansService{client: h},
	}
}

// Option configures the Client.
type Option func(*httpClient)

// WithBaseURL sets the base URL of the TrainingPeaks API.
func WithBaseURL(url string) Option {
	return func(c *httpClient) { c.baseURL = url }
}

// WithPeakswareBaseURL sets the base URL of the Peaksware API that serves
// workout analysis and strength workouts.
func WithPeakswareBaseURL(url string) Option {
	return func(c *httpClient) { c.peakswareBaseURL = url }
}

// WithLogger sets a custom logger.
func WithLogger(l *slog.Logger) Option {
	return func(c *httpClient) { c.logger = l }
}

// WithCacheDisabled disables in-memory response caching for static/slow-changing
// endpoints (such as user profile, workout types, settings, and exercise library).
func WithCacheDisabled() Option {
	return func(c *httpClient) { c.cache = nil }
}
