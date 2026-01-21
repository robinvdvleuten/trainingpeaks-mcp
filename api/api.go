package api

import (
	"errors"
	"log/slog"
	"net/http"
)

// Client is the main entry point for the TrainingPeaks API.
type Client struct {
	// Services
	User        *UserService
	Workouts    *WorkoutsService
	Performance *PerformanceService
	Peaks       *PeaksService
	Files       *FilesService
	Equipment   *EquipmentService
	Events      *EventsService
	Settings    *SettingsService
	Calendar    *CalendarService

	// Internal
	baseURL     string
	httpClient  *http.Client
	tokenSource TokenSource
	logger      *slog.Logger
	http        *httpClient
}

// NewClient creates a new TrainingPeaks API client.
func NewClient(opts ...ClientOption) (*Client, error) {
	c := &Client{
		baseURL:    defaultBaseURL,
		httpClient: http.DefaultClient,
		logger:     slog.Default(),
	}

	for _, opt := range opts {
		opt(c)
	}

	if c.tokenSource == nil {
		return nil, errors.New("token source is required: use WithTokenSource or WithToken")
	}

	// Initialize internal HTTP client
	c.http = newHTTPClient(c.baseURL, c.httpClient, c.tokenSource, c.logger)

	// Initialize services
	c.User = newUserService(c.http)
	c.Workouts = newWorkoutsService(c.http, c.User)
	c.Performance = newPerformanceService(c.http, c.User)
	c.Peaks = newPeaksService(c.http, c.User)
	c.Files = newFilesService(c.http, c.User)
	c.Equipment = newEquipmentService(c.http, c.User)
	c.Events = newEventsService(c.http, c.User)
	c.Settings = newSettingsService(c.http, c.User)
	c.Calendar = newCalendarService(c.http, c.User)

	return c, nil
}

// Close releases any resources held by the client.
func (c *Client) Close() error {
	// Currently no resources to release, but this provides
	// a consistent API for future use.
	return nil
}
