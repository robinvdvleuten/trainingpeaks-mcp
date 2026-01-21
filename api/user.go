package api

import (
	"context"
	"errors"
)

// UserService handles user operations.
type UserService struct {
	client *httpClient
}

// Get retrieves the current user's profile.
// GET /users/v3/user
func (s *UserService) Get(ctx context.Context) (*User, error) {
	var resp struct {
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

	if err := s.client.do(ctx, "GET", "/users/v3/user", nil, &resp); err != nil {
		return nil, err
	}

	if resp.User.UserID == 0 {
		return nil, errors.New("api: invalid user response")
	}

	athleteID := resp.User.UserID
	var isPremium *bool
	if len(resp.Athletes) > 0 {
		athleteID = resp.Athletes[0].AthleteID
		isPremium = resp.Athletes[0].IsPremium
	}

	return &User{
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
	}, nil
}

// GetAthleteID retrieves the current user's athlete ID.
func (s *UserService) GetAthleteID(ctx context.Context) (int, error) {
	u, err := s.Get(ctx)
	if err != nil {
		return 0, err
	}
	return u.AthleteID, nil
}
