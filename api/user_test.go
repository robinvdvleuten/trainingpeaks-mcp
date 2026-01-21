package api

import (
	"context"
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
		fmt.Fprint(w, `{
			"user": {
				"userId": 123,
				"firstName": "John",
				"lastName": "Doe",
				"email": "john@example.com",
				"dateOfBirth": "1990-01-15",
				"gender": "Male",
				"countryCode": "US",
				"timezone": "America/New_York"
			},
			"athletes": [
				{"athleteId": 456, "isPremium": true}
			]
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
				"email": "jane@example.com"
			},
			"athletes": []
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

func TestUserService_Get_Cached(t *testing.T) {
	t.Parallel()
	client, mux, teardown := setup(t)
	defer teardown()

	callCount := 0
	mux.HandleFunc("/users/v3/user", func(w http.ResponseWriter, r *http.Request) {
		callCount++
		fmt.Fprint(w, `{
			"user": {"userId": 123, "firstName": "John", "lastName": "Doe", "email": "john@example.com"},
			"athletes": [{"athleteId": 456}]
		}`)
	})

	ctx := context.Background()

	// First call
	_, err := client.User.Get(ctx)
	if err != nil {
		t.Fatalf("First User.Get returned error: %v", err)
	}

	// Second call should use cache
	_, err = client.User.Get(ctx)
	if err != nil {
		t.Fatalf("Second User.Get returned error: %v", err)
	}

	if callCount != 1 {
		t.Errorf("API was called %d times, want 1 (should be cached)", callCount)
	}
}

func TestUserService_GetAthleteID(t *testing.T) {
	t.Parallel()
	client, mux, teardown := setup(t)
	defer teardown()

	mux.HandleFunc("/users/v3/user", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{
			"user": {"userId": 123, "firstName": "John", "lastName": "Doe", "email": "john@example.com"},
			"athletes": [{"athleteId": 456}]
		}`)
	})

	ctx := context.Background()
	athleteID, err := client.User.GetAthleteID(ctx)
	if err != nil {
		t.Fatalf("User.GetAthleteID returned error: %v", err)
	}

	if athleteID != 456 {
		t.Errorf("User.GetAthleteID = %d, want 456", athleteID)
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

	if !IsUnauthorized(err) {
		t.Errorf("Expected unauthorized error, got: %v", err)
	}
}
