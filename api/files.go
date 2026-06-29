package api

import (
	"context"
	"fmt"
)

// FilesService handles file downloads.
type FilesService struct {
	client *httpClient
}

// DownloadFIT downloads the FIT file for a workout.
// GET /fitness/v6/athletes/{athleteId}/workouts/{workoutId}/fordevice/fit
func (s *FilesService) DownloadFIT(ctx context.Context, athleteID, workoutID int) ([]byte, error) {
	if err := validateAthleteID(athleteID); err != nil {
		return nil, err
	}
	endpoint := fmt.Sprintf("/fitness/v6/athletes/%d/workouts/%d/fordevice/fit", athleteID, workoutID)
	return s.client.doRaw(ctx, "GET", endpoint)
}

// DownloadAttachment downloads an attachment.
// GET /fitness/v6/athletes/{athleteId}/workouts/{workoutId}/attachments/{attachmentId}/raw
func (s *FilesService) DownloadAttachment(ctx context.Context, athleteID, workoutID, attachmentID int) ([]byte, error) {
	if err := validateAthleteID(athleteID); err != nil {
		return nil, err
	}
	endpoint := fmt.Sprintf("/fitness/v6/athletes/%d/workouts/%d/attachments/%d/raw", athleteID, workoutID, attachmentID)
	return s.client.doRaw(ctx, "GET", endpoint)
}
