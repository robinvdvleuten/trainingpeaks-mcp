package api

import (
	"context"
	"fmt"
	"net/http"
	"testing"
)

func TestFilesService_DownloadFIT(t *testing.T) {
	t.Parallel()
	client, mux, teardown := setup(t)
	defer teardown()

	mux.HandleFunc("/users/v3/user", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"user": {"userId": 123}, "athletes": [{"athleteId": 456}]}`)
	})

	fitData := []byte{0x0E, 0x10, 0x00, 0x00} // Mock FIT file header
	mux.HandleFunc("/fitness/v6/athletes/456/workouts/1001/fordevice/fit", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		testHeader(t, r, "Authorization", "Bearer test-token")
		w.Write(fitData)
	})

	ctx := context.Background()
	data, err := client.Files.DownloadFIT(ctx, 1001)
	if err != nil {
		t.Fatalf("Files.DownloadFIT returned error: %v", err)
	}

	if len(data) != len(fitData) {
		t.Errorf("Downloaded data length = %d, want %d", len(data), len(fitData))
	}
}

func TestFilesService_DownloadFIT_NotFound(t *testing.T) {
	t.Parallel()
	client, mux, teardown := setup(t)
	defer teardown()

	mux.HandleFunc("/users/v3/user", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"user": {"userId": 123}, "athletes": [{"athleteId": 456}]}`)
	})

	mux.HandleFunc("/fitness/v6/athletes/456/workouts/9999/fordevice/fit", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		fmt.Fprint(w, `{"message": "Workout not found"}`)
	})

	ctx := context.Background()
	_, err := client.Files.DownloadFIT(ctx, 9999)
	if err == nil {
		t.Fatal("Files.DownloadFIT should have returned an error")
	}

	if !IsNotFound(err) {
		t.Errorf("Expected not found error, got: %v", err)
	}
}

func TestFilesService_DownloadAttachment(t *testing.T) {
	t.Parallel()
	client, mux, teardown := setup(t)
	defer teardown()

	mux.HandleFunc("/users/v3/user", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"user": {"userId": 123}, "athletes": [{"athleteId": 456}]}`)
	})

	attachmentData := []byte("attachment content")
	mux.HandleFunc("/fitness/v6/athletes/456/workouts/1001/attachments/2001/raw", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		w.Write(attachmentData)
	})

	ctx := context.Background()
	data, err := client.Files.DownloadAttachment(ctx, 1001, 2001)
	if err != nil {
		t.Fatalf("Files.DownloadAttachment returned error: %v", err)
	}

	if string(data) != string(attachmentData) {
		t.Errorf("Downloaded data = %s, want %s", data, attachmentData)
	}
}
