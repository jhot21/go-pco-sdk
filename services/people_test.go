package services

import (
	"net/http"
	"os"
	"testing"

	"codeberg.org/jhot/go-sdk-base/testutil"
)

func TestListPeople(t *testing.T) {
	base := testutil.NewTestServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/people" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/vnd.api+json")
		data, _ := os.ReadFile("testdata/people.json")
		w.Write(data)
	}))
	c := &Client{client: base}

	people, err := c.ListPeople()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(people) != 1 {
		t.Fatalf("len(people) = %d, want 1", len(people))
	}
	p := people[0]
	if p.ID != "1" {
		t.Errorf("ID = %q, want %q", p.ID, "1")
	}
	if p.FirstName != "Jane" {
		t.Errorf("FirstName = %q, want %q", p.FirstName, "Jane")
	}
	if p.LastName != "Doe" {
		t.Errorf("LastName = %q, want %q", p.LastName, "Doe")
	}
	if p.FullName != "Jane Doe" {
		t.Errorf("FullName = %q, want %q", p.FullName, "Jane Doe")
	}
	if p.Permissions != "Viewer" {
		t.Errorf("Permissions = %q, want %q", p.Permissions, "Viewer")
	}
	if !p.CanViewAllPeople {
		t.Error("CanViewAllPeople should be true")
	}
	if p.ArchivedAt != nil {
		t.Errorf("ArchivedAt = %v, want nil", p.ArchivedAt)
	}
	if p.LoggedInAt == nil {
		t.Error("LoggedInAt should not be nil")
	}
}

func TestGetPerson(t *testing.T) {
	base := testutil.NewTestServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/people/1" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/vnd.api+json")
		data, _ := os.ReadFile("testdata/person.json")
		w.Write(data)
	}))
	c := &Client{client: base}

	person, err := c.GetPerson("1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if person.ID != "1" {
		t.Errorf("ID = %q, want %q", person.ID, "1")
	}
}
