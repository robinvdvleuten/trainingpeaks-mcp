package api

import (
	"context"
	"errors"
	"time"
)

const userCacheTTL = 5 * time.Minute

// UserService handles user operations.
type UserService struct {
	client *httpClient
}

// userResponse is the GET /users/v3/user payload, shared by every service that
// needs the token owner's identity (keys verified against a captured response).
type userResponse struct {
	User struct {
		UserID    int     `json:"userId"`
		PersonID  int     `json:"personId"`
		FirstName string  `json:"firstName"`
		LastName  string  `json:"lastName"`
		Email     string  `json:"email"`
		Birthday  *string `json:"birthday"`
		Gender    *string `json:"gender"`
		Country   *string `json:"country"`
		TimeZone  *string `json:"timeZone"`
		Settings  struct {
			Account struct {
				IsPremium *bool `json:"isPremium"`
			} `json:"account"`
		} `json:"settings"`
		// Athletes are the athletes this user can see: themselves for an
		// athlete account, the roster for a coach.
		Athletes []ProfileAthlete `json:"athletes"`
	} `json:"user"`
}

func fetchUser(ctx context.Context, c *httpClient) (*userResponse, error) {
	var resp userResponse
	if err := c.getCached(ctx, "/users/v3/user", userCacheTTL, &resp); err != nil {
		return nil, err
	}
	if resp.User.UserID == 0 {
		return nil, errors.New("api: invalid user response")
	}
	return &resp, nil
}

// Get retrieves the current user's profile.
// GET /users/v3/user
func (s *UserService) Get(ctx context.Context) (*User, error) {
	resp, err := fetchUser(ctx, s.client)
	if err != nil {
		return nil, err
	}
	u := resp.User

	athleteID := u.UserID
	if len(u.Athletes) > 0 {
		athleteID = u.Athletes[0].AthleteID
	}

	return &User{
		ID:          u.UserID,
		AthleteID:   athleteID,
		Email:       u.Email,
		FirstName:   u.FirstName,
		LastName:    u.LastName,
		DateOfBirth: u.Birthday,
		Gender:      u.Gender,
		CountryCode: u.Country,
		Timezone:    u.TimeZone,
		IsPremium:   u.Settings.Account.IsPremium,
		Athletes:    u.Athletes,
	}, nil
}

// User represents a TrainingPeaks user.
type User struct {
	ID          int     `json:"id"`
	AthleteID   int     `json:"athleteId"`
	Email       string  `json:"email"`
	FirstName   string  `json:"firstName"`
	LastName    string  `json:"lastName"`
	DateOfBirth *string `json:"dateOfBirth,omitempty"`
	Gender      *string `json:"gender,omitempty"`
	CountryCode *string `json:"countryCode,omitempty"`
	Timezone    *string `json:"timezone,omitempty"`
	IsPremium   *bool   `json:"isPremium,omitempty"`
	// Athletes holds the user's own athlete for an athlete account, and the
	// roster for a coach.
	Athletes []ProfileAthlete `json:"athletes"`
}

// ProfileAthlete is an athlete the user can see.
type ProfileAthlete struct {
	AthleteID int    `json:"athleteId"`
	FirstName string `json:"firstName"`
	LastName  string `json:"lastName"`
	Email     string `json:"email"`
}
