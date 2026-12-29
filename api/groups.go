package api

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
)

// GroupsService handles coach athlete-group (tag) operations.
//
// TrainingPeaks exposes a coach's "Athlete Groups" as tags:
//
//	GET    /coaches/v2/coaches/{coachId}/tags
//	POST   /coaches/v1/coaches/{coachId}/tags
//	PUT    /coaches/v1/coaches/{coachId}/tags/{tagId}
//	DELETE /coaches/v1/coaches/{coachId}/tags/{tagId}
//	POST   /coaches/v1/coaches/{coachId}/tags/{tagId}/athletes
//	DELETE /coaches/v1/coaches/{coachId}/tags/{tagId}/athletes/{athleteId}
//
// where coachId is the personId of the token owner.
type GroupsService struct {
	client *httpClient
}

const (
	groupsTagsEndpoint      = "/coaches/v2/coaches/%d/tags"
	groupsTagsWriteEndpoint = "/coaches/v1/coaches/%d/tags"
	groupsTagWriteEndpoint  = "/coaches/v1/coaches/%d/tags/%d"
	groupsTagAthletesWrite  = "/coaches/v1/coaches/%d/tags/%d/athletes"
	groupsTagAthleteDelete  = "/coaches/v1/coaches/%d/tags/%d/athletes/%d"
)

// coachTag is the raw tag payload returned by the tags endpoint.
type coachTag struct {
	ID         int    `json:"id"`
	CoachID    int    `json:"coachId"`
	Name       string `json:"name"`
	AthleteIDs []int  `json:"athleteIds"`
	IsDefault  bool   `json:"isDefault"`
}

// AthleteGroup is a slimmed athlete group for listing.
type AthleteGroup struct {
	ID           int    `json:"id"`
	Name         string `json:"name"`
	AthleteCount int    `json:"athleteCount"`
	IsDefault    bool   `json:"isDefault"`
}

// GroupAthlete is one athlete in a group, with its name resolved from the
// coach's roster. Name is nil when the athlete is not in this account's roster.
type GroupAthlete struct {
	AthleteID int     `json:"athleteId"`
	Name      *string `json:"name"`
}

// GroupMembers is the resolved membership of a single group.
type GroupMembers struct {
	GroupID  int            `json:"groupId"`
	Name     string         `json:"name"`
	Athletes []GroupAthlete `json:"athletes"`
	Count    int            `json:"count"`
}

// coachInfo holds the token owner's personId (the coachId) and their roster
// keyed by athleteId -> display name.
type coachInfo struct {
	personID int
	roster   map[int]string
}

// resolveCoachInfo reads the token owner's personId (the coachId) and roster
// from /users/v3/user.
func (s *GroupsService) resolveCoachInfo(ctx context.Context) (*coachInfo, error) {
	resp, err := fetchUser(ctx, s.client)
	if err != nil {
		return nil, err
	}
	if resp.User.PersonID == 0 {
		return nil, errors.New("api: could not resolve coach personId (not a coach account?)")
	}

	roster := make(map[int]string, len(resp.User.Athletes))
	for _, a := range resp.User.Athletes {
		roster[a.AthleteID] = strings.TrimSpace(a.FirstName + " " + a.LastName)
	}
	return &coachInfo{personID: resp.User.PersonID, roster: roster}, nil
}

func (s *GroupsService) tags(ctx context.Context, coachID int) ([]coachTag, error) {
	var tags []coachTag
	endpoint := fmt.Sprintf(groupsTagsEndpoint, coachID)
	if err := s.client.do(ctx, "GET", endpoint, nil, &tags); err != nil {
		return nil, err
	}
	return tags, nil
}

// ListGroups lists the coach's athlete groups (tags).
func (s *GroupsService) ListGroups(ctx context.Context) ([]AthleteGroup, error) {
	info, err := s.resolveCoachInfo(ctx)
	if err != nil {
		return nil, err
	}
	tags, err := s.tags(ctx, info.personID)
	if err != nil {
		return nil, err
	}
	groups := make([]AthleteGroup, 0, len(tags))
	for _, t := range tags {
		groups = append(groups, AthleteGroup{
			ID:           t.ID,
			Name:         t.Name,
			AthleteCount: len(t.AthleteIDs),
			IsDefault:    t.IsDefault,
		})
	}
	return groups, nil
}

// GetGroupMembers lists the athletes in one group, resolving athleteIds to
// names from the coach's roster (sorted by name; unknown names come last).
func (s *GroupsService) GetGroupMembers(ctx context.Context, groupID int) (*GroupMembers, error) {
	info, err := s.resolveCoachInfo(ctx)
	if err != nil {
		return nil, err
	}
	tags, err := s.tags(ctx, info.personID)
	if err != nil {
		return nil, err
	}

	var tag *coachTag
	for i := range tags {
		if tags[i].ID == groupID {
			tag = &tags[i]
			break
		}
	}
	if tag == nil {
		return nil, fmt.Errorf("api: no athlete group with id %d", groupID)
	}

	athletes := make([]GroupAthlete, 0, len(tag.AthleteIDs))
	for _, aid := range tag.AthleteIDs {
		var name *string
		if n, ok := info.roster[aid]; ok {
			name = &n
		}
		athletes = append(athletes, GroupAthlete{AthleteID: aid, Name: name})
	}
	slices.SortStableFunc(athletes, func(a, b GroupAthlete) int {
		return cmp.Compare(groupAthleteSortKey(a), groupAthleteSortKey(b))
	})

	return &GroupMembers{
		GroupID:  tag.ID,
		Name:     tag.Name,
		Athletes: athletes,
		Count:    len(athletes),
	}, nil
}

// groupAthleteSortKey sorts athletes without a resolved name last (an empty
// string would sort first).
func groupAthleteSortKey(a GroupAthlete) string {
	if a.Name == nil {
		return "￿"
	}
	return strings.ToLower(*a.Name)
}

func (s *GroupsService) findTag(ctx context.Context, coachID, groupID int) (*coachTag, error) {
	tags, err := s.tags(ctx, coachID)
	if err != nil {
		return nil, err
	}
	for i := range tags {
		if tags[i].ID == groupID {
			return &tags[i], nil
		}
	}
	return nil, &Error{StatusCode: 404, Message: fmt.Sprintf("no athlete group with id %d", groupID)}
}

// CreateGroup creates a new coach athlete group (tag).
// POST /coaches/v1/coaches/{coachId}/tags
func (s *GroupsService) CreateGroup(ctx context.Context, name string) (map[string]any, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, fmt.Errorf("api: group name must not be empty")
	}
	info, err := s.resolveCoachInfo(ctx)
	if err != nil {
		return nil, err
	}
	var resp map[string]any
	endpoint := fmt.Sprintf(groupsTagsWriteEndpoint, info.personID)
	if err := s.client.do(ctx, "POST", endpoint, map[string]string{"Value": name}, &resp); err != nil {
		return nil, err
	}
	return resp, nil
}

// RenameGroup renames an existing non-default athlete group.
// PUT /coaches/v1/coaches/{coachId}/tags/{groupId}
func (s *GroupsService) RenameGroup(ctx context.Context, groupID int, name string) (map[string]any, error) {
	if groupID <= 0 {
		return nil, fmt.Errorf("api: groupId must be positive")
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, fmt.Errorf("api: group name must not be empty")
	}
	info, err := s.resolveCoachInfo(ctx)
	if err != nil {
		return nil, err
	}
	tag, err := s.findTag(ctx, info.personID, groupID)
	if err != nil {
		return nil, err
	}
	if tag.IsDefault {
		return nil, &Error{StatusCode: 403, Message: "the default group cannot be renamed"}
	}
	endpoint := fmt.Sprintf(groupsTagWriteEndpoint, info.personID, groupID)
	if err := s.client.do(ctx, "PUT", endpoint, map[string]string{"Value": name}, nil); err != nil {
		return nil, err
	}
	return map[string]any{"id": groupID, "name": name}, nil
}

// DeleteGroup permanently deletes a non-default athlete group (athletes are not deleted).
// DELETE /coaches/v1/coaches/{coachId}/tags/{groupId}
func (s *GroupsService) DeleteGroup(ctx context.Context, groupID int) error {
	if groupID <= 0 {
		return fmt.Errorf("api: groupId must be positive")
	}
	info, err := s.resolveCoachInfo(ctx)
	if err != nil {
		return err
	}
	tag, err := s.findTag(ctx, info.personID, groupID)
	if err != nil {
		return err
	}
	if tag.IsDefault {
		return &Error{StatusCode: 403, Message: "the default group cannot be deleted"}
	}
	endpoint := fmt.Sprintf(groupsTagWriteEndpoint, info.personID, groupID)
	return s.client.do(ctx, "DELETE", endpoint, nil, nil)
}

// GroupMembershipResult summarizes a batch add/remove operation on a group.
type GroupMembershipResult struct {
	GroupID   int            `json:"groupId"`
	Succeeded []int          `json:"succeeded"`
	Errors    []GroupOpError `json:"errors,omitempty"`
}

// GroupOpError records one athlete that failed to be added or removed.
type GroupOpError struct {
	AthleteID int    `json:"athleteId"`
	Message   string `json:"message"`
}

// AddAthletesToGroup adds one or more athletes to a non-default group.
// POST /coaches/v1/coaches/{coachId}/tags/{groupId}/athletes
func (s *GroupsService) AddAthletesToGroup(ctx context.Context, groupID int, athleteIDs []int) (*GroupMembershipResult, error) {
	return s.mutateGroupMembership(ctx, groupID, athleteIDs, true)
}

// RemoveAthletesFromGroup removes one or more athletes from a non-default group.
// DELETE /coaches/v1/coaches/{coachId}/tags/{groupId}/athletes/{athleteId}
func (s *GroupsService) RemoveAthletesFromGroup(ctx context.Context, groupID int, athleteIDs []int) (*GroupMembershipResult, error) {
	return s.mutateGroupMembership(ctx, groupID, athleteIDs, false)
}

func (s *GroupsService) mutateGroupMembership(ctx context.Context, groupID int, athleteIDs []int, add bool) (*GroupMembershipResult, error) {
	if groupID <= 0 {
		return nil, fmt.Errorf("api: groupId must be positive")
	}
	if len(athleteIDs) == 0 {
		return nil, fmt.Errorf("api: athleteIds must not be empty")
	}
	info, err := s.resolveCoachInfo(ctx)
	if err != nil {
		return nil, err
	}
	tag, err := s.findTag(ctx, info.personID, groupID)
	if err != nil {
		return nil, err
	}
	if tag.IsDefault {
		return nil, &Error{StatusCode: 403, Message: "membership of the default group cannot be edited"}
	}

	res := &GroupMembershipResult{
		GroupID:   groupID,
		Succeeded: make([]int, 0, len(athleteIDs)),
	}
	for _, aid := range athleteIDs {
		var opErr error
		if add {
			endpoint := fmt.Sprintf(groupsTagAthletesWrite, info.personID, groupID)
			opErr = s.client.do(ctx, "POST", endpoint, map[string]int{"Value": aid}, nil)
		} else {
			endpoint := fmt.Sprintf(groupsTagAthleteDelete, info.personID, groupID, aid)
			opErr = s.client.do(ctx, "DELETE", endpoint, nil, nil)
		}
		if opErr != nil {
			res.Errors = append(res.Errors, GroupOpError{AthleteID: aid, Message: opErr.Error()})
		} else {
			res.Succeeded = append(res.Succeeded, aid)
		}
	}
	if len(res.Errors) > 0 && len(res.Succeeded) == 0 {
		return nil, fmt.Errorf("api: all %d athlete updates failed: %s", len(res.Errors), res.Errors[0].Message)
	}
	return res, nil
}
