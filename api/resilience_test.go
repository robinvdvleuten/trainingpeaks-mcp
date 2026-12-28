package api

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"golang.org/x/oauth2"
)

type rotatingTokenSource struct {
	tokens      []string
	idx         atomic.Int32
	invalidated atomic.Int32
}

func (r *rotatingTokenSource) Token() (*oauth2.Token, error) {
	i := int(r.idx.Load())
	if i >= len(r.tokens) {
		i = len(r.tokens) - 1
	}
	return &oauth2.Token{AccessToken: r.tokens[i]}, nil
}

func (r *rotatingTokenSource) Invalidate() {
	r.invalidated.Add(1)
	r.idx.Add(1)
}

func TestHTTPClient_RetriesOnceOn401(t *testing.T) {
	t.Parallel()

	var attempts atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		attempts.Add(1)
		if r.Header.Get("Authorization") == "Bearer stale-token" {
			w.WriteHeader(http.StatusUnauthorized)
			fmt.Fprint(w, `{"message":"expired"}`)
			return
		}
		fmt.Fprint(w, `{"user":{"userId":42,"firstName":"Alex","athletes":[]}}`)
	}))
	defer srv.Close()

	ts := &rotatingTokenSource{tokens: []string{"stale-token", "fresh-token"}}
	client := NewClient(ts, WithBaseURL(srv.URL))

	user, err := client.User.Get(context.Background())
	assertNilError(t, err)
	if user.ID != 42 {
		t.Fatalf("user.ID = %d, want 42", user.ID)
	}
	if attempts.Load() != 2 {
		t.Fatalf("attempts = %d, want 2", attempts.Load())
	}
	if ts.invalidated.Load() != 1 {
		t.Fatalf("invalidated = %d, want 1", ts.invalidated.Load())
	}
}

func TestHTTPClient_DoesNotInfiniteLoopOnPersistent401(t *testing.T) {
	t.Parallel()

	var attempts atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		attempts.Add(1)
		w.WriteHeader(http.StatusUnauthorized)
		fmt.Fprint(w, `{"message":"unauthorized"}`)
	}))
	defer srv.Close()

	ts := &rotatingTokenSource{tokens: []string{"bad-1", "bad-2"}}
	client := NewClient(ts, WithBaseURL(srv.URL))

	_, err := client.User.Get(context.Background())
	if err == nil {
		t.Fatal("expected 401 error")
	}
	if attempts.Load() != 2 {
		t.Fatalf("attempts = %d, want 2 (initial + 1 retry)", attempts.Load())
	}
}

func TestClient_CachesStaticEndpointsAndInvalidatesOnWrite(t *testing.T) {
	t.Parallel()
	client, mux, teardown := setup(t)
	defer teardown()

	var userHits, typesHits, settingsHits atomic.Int32
	mux.HandleFunc("/users/v3/user", func(w http.ResponseWriter, r *http.Request) {
		userHits.Add(1)
		fmt.Fprint(w, `{"user":{"userId":10,"athletes":[{"athleteId":10}]}}`)
	})
	mux.HandleFunc("/fitness/v6/workouttypes", func(w http.ResponseWriter, r *http.Request) {
		typesHits.Add(1)
		fmt.Fprint(w, `[{"id":2,"name":"Bike","subTypes":[]}]`)
	})
	mux.HandleFunc("/fitness/v1/athletes/10/settings", func(w http.ResponseWriter, r *http.Request) {
		settingsHits.Add(1)
		fmt.Fprint(w, `{"athleteId":10,"userName":"alex"}`)
	})
	mux.HandleFunc("/fitness/v1/athletes/10/nutritionsettings", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})

	ctx := context.Background()
	for range 3 {
		_, err := client.User.Get(ctx)
		assertNilError(t, err)
		_, err = client.Calendar.GetWorkoutTypes(ctx)
		assertNilError(t, err)
		_, err = client.Settings.Get(ctx, 10)
		assertNilError(t, err)
	}

	if userHits.Load() != 1 || typesHits.Load() != 1 || settingsHits.Load() != 1 {
		t.Fatalf("expected 1 hit each, got user=%d types=%d settings=%d", userHits.Load(), typesHits.Load(), settingsHits.Load())
	}

	// Updating nutrition settings invalidates the cached settings entry.
	_, err := client.Settings.UpdateNutritionSettings(ctx, 10, 2500)
	assertNilError(t, err)
	_, err = client.Settings.Get(ctx, 10)
	assertNilError(t, err)
	if settingsHits.Load() != 2 {
		t.Fatalf("settingsHits = %d, want 2 after invalidation", settingsHits.Load())
	}
}

func TestValidateDateRange_RejectsInvertedRange(t *testing.T) {
	t.Parallel()

	err := validateDateRange("2026-08-10", "2026-08-01")
	if err == nil || !strings.Contains(err.Error(), "after") {
		t.Fatalf("expected inverted range error, got %v", err)
	}
	if err := validateDateRange("2026-08-01", "2026-08-01"); err != nil {
		t.Fatalf("same-day range should be valid, got %v", err)
	}
}
