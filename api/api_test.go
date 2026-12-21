package api

import (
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

	client := NewClient(
		oauth2.StaticTokenSource(&oauth2.Token{AccessToken: "test-token"}),
		WithBaseURL(server.URL),
		WithPeakswareBaseURL(server.URL),
	)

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

// assertNilError fails the test if err is not nil.
func assertNilError(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}
