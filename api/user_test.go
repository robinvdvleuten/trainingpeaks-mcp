package api

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestUserService_Get(t *testing.T) {
	t.Parallel()
	client, mux, teardown := setup(t)
	defer teardown()

	mux.HandleFunc("/users/v3/user", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		testHeader(t, r, "Authorization", "Bearer test-token")
		// Keys mirror the captured /users/v3/user payload.
		fmt.Fprint(w, `{
			"user": {
				"userId": 123,
				"personId": 123,
				"firstName": "John",
				"lastName": "Doe",
				"email": "john@example.com",
				"birthday": "1990-01-15",
				"gender": "Male",
				"country": "US",
				"timeZone": "America/New_York",
				"settings": {"account": {"isPremium": true}},
				"athletes": [
					{"athleteId": 456, "firstName": "John", "lastName": "Doe", "email": "john@example.com", "userName": "jdoe", "coachedBy": null},
					{"athleteId": 789, "firstName": "Jane", "lastName": "Roe", "email": "jane@example.com", "userName": "jroe", "coachedBy": 123}
				]
			},
			"accountStatus": {}
		}`)
	})

	ctx := context.Background()
	user, err := client.User.Get(ctx)
	if err != nil {
		t.Fatalf("User.Get returned error: %v", err)
	}

	want := &User{
		ID:          123,
		AthleteID:   456,
		Email:       "john@example.com",
		FirstName:   "John",
		LastName:    "Doe",
		DateOfBirth: Ptr("1990-01-15"),
		Gender:      Ptr("Male"),
		CountryCode: Ptr("US"),
		Timezone:    Ptr("America/New_York"),
		IsPremium:   Ptr(true),
		Athletes: []ProfileAthlete{
			{AthleteID: 456, FirstName: "John", LastName: "Doe", Email: "john@example.com"},
			{AthleteID: 789, FirstName: "Jane", LastName: "Roe", Email: "jane@example.com"},
		},
	}
	if !cmp.Equal(user, want) {
		t.Errorf("User.Get returned %+v, want %+v", user, want)
	}
}

func TestUserService_Get_NoAthletes(t *testing.T) {
	t.Parallel()
	client, mux, teardown := setup(t)
	defer teardown()

	mux.HandleFunc("/users/v3/user", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		fmt.Fprint(w, `{
			"user": {
				"userId": 789,
				"firstName": "Jane",
				"lastName": "Smith",
				"email": "jane@example.com",
				"athletes": []
			}
		}`)
	})

	ctx := context.Background()
	user, err := client.User.Get(ctx)
	if err != nil {
		t.Fatalf("User.Get returned error: %v", err)
	}

	// When no athletes, athleteId should fall back to userId
	if user.AthleteID != 789 {
		t.Errorf("User.AthleteID = %d, want 789", user.AthleteID)
	}
}

func TestUserService_Get_Error(t *testing.T) {
	t.Parallel()
	client, mux, teardown := setup(t)
	defer teardown()

	mux.HandleFunc("/users/v3/user", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		fmt.Fprint(w, `{"message": "Invalid token"}`)
	})

	ctx := context.Background()
	_, err := client.User.Get(ctx)
	if err == nil {
		t.Fatal("User.Get should have returned an error")
	}

	var apiErr *Error
	if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusUnauthorized || apiErr.Message != "Invalid token" {
		t.Errorf("Expected 401 Invalid token error, got: %v", err)
	}
}
