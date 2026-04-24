package services

import (
	"net/http"
	"os"
	"testing"

	"codeberg.org/jhot/go-sdk-base/testutil"
)

func TestListTeams(t *testing.T) {
	base := testutil.NewTestServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/teams" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/vnd.api+json")
		data, _ := os.ReadFile("testdata/teams.json")
		w.Write(data)
	}))
	c := &Client{client: base}

	teams, err := c.ListTeams()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(teams) != 1 {
		t.Fatalf("len(teams) = %d, want 1", len(teams))
	}
	tm := teams[0]
	if tm.ID != "1" {
		t.Errorf("ID = %q, want %q", tm.ID, "1")
	}
	if tm.Name != "Worship Team" {
		t.Errorf("Name = %q, want %q", tm.Name, "Worship Team")
	}
	if tm.StageColor != "#FF0000" {
		t.Errorf("StageColor = %q, want %q", tm.StageColor, "#FF0000")
	}
	if !tm.DefaultPrepareNotifications {
		t.Error("DefaultPrepareNotifications should be true")
	}
	if tm.ArchivedAt != nil {
		t.Errorf("ArchivedAt = %v, want nil", tm.ArchivedAt)
	}
}

func TestGetTeam(t *testing.T) {
	base := testutil.NewTestServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/teams/1" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/vnd.api+json")
		data, _ := os.ReadFile("testdata/team.json")
		w.Write(data)
	}))
	c := &Client{client: base}

	team, err := c.GetTeam("1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if team.ID != "1" {
		t.Errorf("ID = %q, want %q", team.ID, "1")
	}
}
