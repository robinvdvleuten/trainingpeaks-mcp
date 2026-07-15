package api

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
)

// GroupsService handles coach athlete-group (tag) operations.
//
// TrainingPeaks exposes a coach's "Athlete Groups" as tags:
//
//	GET /coaches/v2/coaches/{coachId}/tags
//
// where coachId is the personId of the token owner. These are coach-scoped —
// they describe how the coach has grouped their roster, so they take no athlete
// target. Each tag is {id, coachId, name, athleteIds:[int], isDefault}.
// This service is read-only; creating/updating/deleting groups is out of scope.
type GroupsService struct {
	client *httpClient
}

const groupsTagsEndpoint = "/coaches/v2/coaches/%d/tags"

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

// resolveCoachInfo fetches the coach's personId and athlete roster from
// /users/v3/user. It tolerates both response shapes seen in the wild:
// personId/athletes nested under "user", and at the top level.
func (s *GroupsService) resolveCoachInfo(ctx context.Context) (*coachInfo, error) {
	type rosterAthlete struct {
		AthleteID int    `json:"athleteId"`
		FirstName string `json:"firstName"`
		LastName  string `json:"lastName"`
	}
	var resp struct {
		User struct {
			PersonID int             `json:"personId"`
			Athletes []rosterAthlete `json:"athletes"`
		} `json:"user"`
		PersonID int             `json:"personId"`
		Athletes []rosterAthlete `json:"athletes"`
	}
	if err := s.client.do(ctx, "GET", "/users/v3/user", nil, &resp); err != nil {
		return nil, err
	}

	personID := resp.User.PersonID
	if personID == 0 {
		personID = resp.PersonID
	}
	if personID == 0 {
		return nil, errors.New("api: could not resolve coach personId (not a coach account?)")
	}

	athletes := resp.User.Athletes
	if len(athletes) == 0 {
		athletes = resp.Athletes
	}
	roster := make(map[int]string, len(athletes))
	for _, a := range athletes {
		roster[a.AthleteID] = strings.TrimSpace(a.FirstName + " " + a.LastName)
	}
	return &coachInfo{personID: personID, roster: roster}, nil
}

// tags fetches the coach's raw tags list.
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
			n := n
			name = &n
		}
		athletes = append(athletes, GroupAthlete{AthleteID: aid, Name: name})
	}
	sort.SliceStable(athletes, func(i, j int) bool {
		return groupAthleteSortKey(athletes[i]) < groupAthleteSortKey(athletes[j])
	})

	return &GroupMembers{
		GroupID:  tag.ID,
		Name:     tag.Name,
		Athletes: athletes,
		Count:    len(athletes),
	}, nil
}

// groupAthleteSortKey lowercases the name for stable, case-insensitive sorting.
// Athletes without a resolved name sort last (empty string would sort first).
func groupAthleteSortKey(a GroupAthlete) string {
	if a.Name == nil {
		return "￿"
	}
	return strings.ToLower(*a.Name)
}
