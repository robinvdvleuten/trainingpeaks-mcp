package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"golang.org/x/oauth2"
)

// setup returns a client, mux, and teardown function for tests.
func setup(t *testing.T) (*Client, *http.ServeMux, func()) {
	t.Helper()

	mux := http.NewServeMux()
	server := httptest.NewServer(mux)

	// Create a client with a static token and the test server URL
	client, err := NewClient(
		WithToken(&oauth2.Token{
			AccessToken: "test-token",
		}),
		WithBaseURL(server.URL),
	)
	if err != nil {
		t.Fatalf("Failed to create client: %v", err)
	}

	return client, mux, func() {
		server.Close()
	}
}

// Ptr returns a pointer to the value (for test assertions).
func Ptr[T any](v T) *T {
	return &v
}

// testMethod verifies the HTTP method used.
func testMethod(t *testing.T, r *http.Request, want string) {
	t.Helper()
	if got := r.Method; got != want {
		t.Errorf("Request method: %v, want %v", got, want)
	}
}

// testHeader verifies a specific header value.
func testHeader(t *testing.T, r *http.Request, header, want string) {
	t.Helper()
	if got := r.Header.Get(header); got != want {
		t.Errorf("Header %s: %v, want %v", header, got, want)
	}
}

// testJSONMarshal tests JSON marshaling of a value.
func testJSONMarshal(t *testing.T, v interface{}, want string) {
	t.Helper()

	got, err := json.Marshal(v)
	if err != nil {
		t.Errorf("json.Marshal returned error: %v", err)
		return
	}

	// Normalize JSON for comparison
	var gotJSON, wantJSON interface{}
	if err := json.Unmarshal(got, &gotJSON); err != nil {
		t.Errorf("json.Unmarshal(got) returned error: %v", err)
		return
	}
	if err := json.Unmarshal([]byte(want), &wantJSON); err != nil {
		t.Errorf("json.Unmarshal(want) returned error: %v", err)
		return
	}

	gotNorm, _ := json.Marshal(gotJSON)
	wantNorm, _ := json.Marshal(wantJSON)

	if string(gotNorm) != string(wantNorm) {
		t.Errorf("json.Marshal = %s, want %s", got, want)
	}
}

// assertNilError fails the test if err is not nil.
func assertNilError(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}
