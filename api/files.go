package api

import (
	"context"
	"fmt"
)

// FilesService handles file downloads (FIT files, attachments) from the API.
type FilesService struct {
	client *httpClient
	user   *UserService
}

// newFilesService creates a new FilesService.
func newFilesService(client *httpClient, user *UserService) *FilesService {
	return &FilesService{client: client, user: user}
}

// DownloadFIT downloads the FIT file for a workout.
func (s *FilesService) DownloadFIT(ctx context.Context, workoutID int) ([]byte, error) {
	athleteID, err := s.user.GetAthleteID(ctx)
	if err != nil {
		return nil, err
	}

	endpoint := fmt.Sprintf("/fitness/v6/athletes/%d/workouts/%d/fordevice/fit", athleteID, workoutID)
	return s.client.doRaw(ctx, "GET", endpoint)
}

// DownloadAttachment downloads an attachment for a workout.
func (s *FilesService) DownloadAttachment(ctx context.Context, workoutID, attachmentID int) ([]byte, error) {
	athleteID, err := s.user.GetAthleteID(ctx)
	if err != nil {
		return nil, err
	}

	endpoint := fmt.Sprintf("/fitness/v6/athletes/%d/workouts/%d/attachments/%d/raw", athleteID, workoutID, attachmentID)
	return s.client.doRaw(ctx, "GET", endpoint)
}
