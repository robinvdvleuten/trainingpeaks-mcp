package api

import (
	"context"
	"fmt"
	"net/http"
	"testing"
)

const tagsFixture = `[
	{"id": 10, "coachId": 1135463, "name": "Group A", "athleteIds": [201, 202], "isDefault": false},
	{"id": 11, "coachId": 1135463, "name": "Default", "athleteIds": [], "isDefault": true}
]`

// userNested is the response shape the reference relies on: personId and
// athletes nested under "user".
const userNested = `{
	"user": {
		"personId": 1135463,
		"athletes": [
			{"athleteId": 201, "firstName": "Bob", "lastName": "Brown"},
			{"athleteId": 202, "firstName": "Alice", "lastName": "Adams"}
		]
	}
}`

// userTopLevel is the alternate shape our existing user.go assumes: athletes at
// the top level. personId is still resolved.
const userTopLevel = `{
	"user": {"personId": 1135463},
	"athletes": [
		{"athleteId": 201, "firstName": "Bob", "lastName": "Brown"},
		{"athleteId": 202, "firstName": "Alice", "lastName": "Adams"}
	]
}`

func TestGroupsService_ListGroups(t *testing.T) {
	t.Parallel()
	client, mux, teardown := setup(t)
	defer teardown()

	mux.HandleFunc("/users/v3/user", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, userNested)
	})
	mux.HandleFunc("/coaches/v2/coaches/1135463/tags", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		fmt.Fprint(w, tagsFixture)
	})

	groups, err := client.Groups.ListGroups(context.Background())
	if err != nil {
		t.Fatalf("ListGroups returned error: %v", err)
	}
	if len(groups) != 2 {
		t.Fatalf("ListGroups returned %d groups, want 2", len(groups))
	}
	if groups[0].Name != "Group A" || groups[0].AthleteCount != 2 || groups[0].IsDefault {
		t.Errorf("group[0] = %+v, want Group A / count 2 / not default", groups[0])
	}
	if groups[1].Name != "Default" || groups[1].AthleteCount != 0 || !groups[1].IsDefault {
		t.Errorf("group[1] = %+v, want Default / count 0 / default", groups[1])
	}
}

func TestGroupsService_ListGroups_TopLevelShape(t *testing.T) {
	t.Parallel()
	client, mux, teardown := setup(t)
	defer teardown()

	mux.HandleFunc("/users/v3/user", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, userTopLevel)
	})
	mux.HandleFunc("/coaches/v2/coaches/1135463/tags", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, tagsFixture)
	})

	groups, err := client.Groups.ListGroups(context.Background())
	if err != nil {
		t.Fatalf("ListGroups returned error: %v", err)
	}
	if len(groups) != 2 || groups[0].AthleteCount != 2 {
		t.Fatalf("top-level shape not resolved: %+v", groups)
	}
}

func TestGroupsService_GetGroupMembers(t *testing.T) {
	t.Parallel()
	client, mux, teardown := setup(t)
	defer teardown()

	// Group 10 includes an id (999) not in the roster to exercise the nil-name
	// path, and its ids are unsorted to verify name-sorting.
	tags := `[
		{"id": 10, "coachId": 1135463, "name": "Group A", "athleteIds": [201, 999, 202], "isDefault": false}
	]`
	mux.HandleFunc("/users/v3/user", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, userNested)
	})
	mux.HandleFunc("/coaches/v2/coaches/1135463/tags", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, tags)
	})

	members, err := client.Groups.GetGroupMembers(context.Background(), 10)
	if err != nil {
		t.Fatalf("GetGroupMembers returned error: %v", err)
	}
	if members.Name != "Group A" || members.Count != 3 {
		t.Fatalf("members = %+v, want Group A / count 3", members)
	}
	// Sorted by name (case-insensitive); the unknown-name athlete sorts last.
	if members.Athletes[0].Name == nil || *members.Athletes[0].Name != "Alice Adams" {
		t.Errorf("athlete[0] = %+v, want Alice Adams first", members.Athletes[0])
	}
	if members.Athletes[1].Name == nil || *members.Athletes[1].Name != "Bob Brown" {
		t.Errorf("athlete[1] = %+v, want Bob Brown second", members.Athletes[1])
	}
	if members.Athletes[2].AthleteID != 999 || members.Athletes[2].Name != nil {
		t.Errorf("athlete[2] = %+v, want id 999 with nil name last", members.Athletes[2])
	}
}

func TestGroupsService_GetGroupMembers_NotFound(t *testing.T) {
	t.Parallel()
	client, mux, teardown := setup(t)
	defer teardown()

	mux.HandleFunc("/users/v3/user", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, userNested)
	})
	mux.HandleFunc("/coaches/v2/coaches/1135463/tags", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, tagsFixture)
	})

	if _, err := client.Groups.GetGroupMembers(context.Background(), 99); err == nil {
		t.Error("GetGroupMembers with unknown group id should error")
	}
}
