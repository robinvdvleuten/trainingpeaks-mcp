package api

import (
	"context"
	"errors"
	"sync"
)

// userAPIResponse represents the raw API response for user data.
type userAPIResponse struct {
	User struct {
		UserID      int     `json:"userId"`
		FirstName   string  `json:"firstName"`
		LastName    string  `json:"lastName"`
		Email       string  `json:"email"`
		DateOfBirth *string `json:"dateOfBirth,omitempty"`
		Gender      *string `json:"gender,omitempty"`
		CountryCode *string `json:"countryCode,omitempty"`
		Timezone    *string `json:"timezone,omitempty"`
	} `json:"user"`
	Athletes []struct {
		AthleteID int   `json:"athleteId"`
		IsPremium *bool `json:"isPremium,omitempty"`
	} `json:"athletes"`
}

// UserService handles user-related API operations.
type UserService struct {
	client *httpClient

	mu         sync.Mutex
	cachedUser *User
}

// newUserService creates a new UserService.
func newUserService(client *httpClient) *UserService {
	return &UserService{client: client}
}

// Get retrieves the current user's profile.
func (s *UserService) Get(ctx context.Context) (*User, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.cachedUser != nil {
		return s.cachedUser, nil
	}

	var resp userAPIResponse
	if err := s.client.do(ctx, "GET", "/users/v3/user", nil, &resp); err != nil {
		return nil, err
	}

	if resp.User.UserID == 0 {
		return nil, errors.New("invalid response from user API")
	}

	athleteID := resp.User.UserID
	var isPremium *bool
	if len(resp.Athletes) > 0 {
		athleteID = resp.Athletes[0].AthleteID
		isPremium = resp.Athletes[0].IsPremium
	}

	user := &User{
		ID:          resp.User.UserID,
		AthleteID:   athleteID,
		Email:       resp.User.Email,
		FirstName:   resp.User.FirstName,
		LastName:    resp.User.LastName,
		DateOfBirth: resp.User.DateOfBirth,
		Gender:      resp.User.Gender,
		CountryCode: resp.User.CountryCode,
		Timezone:    resp.User.Timezone,
		IsPremium:   isPremium,
	}

	s.cachedUser = user
	return user, nil
}

// GetAthleteID retrieves the current user's athlete ID.
func (s *UserService) GetAthleteID(ctx context.Context) (int, error) {
	user, err := s.Get(ctx)
	if err != nil {
		return 0, err
	}
	return user.AthleteID, nil
}

// ClearCache clears the cached user data.
func (s *UserService) ClearCache() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cachedUser = nil
}
