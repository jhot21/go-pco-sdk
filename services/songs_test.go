package services

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"testing"

	"codeberg.org/jhot/go-sdk-base/testutil"
)

func TestListSongs(t *testing.T) {
	base := testutil.NewTestServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/songs" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/vnd.api+json")
		data, _ := os.ReadFile("testdata/songs.json")
		w.Write(data)
	}))
	c := &Client{client: base}

	songs, err := c.ListSongs()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(songs) != 1 {
		t.Fatalf("len(songs) = %d, want 1", len(songs))
	}
	s := songs[0]
	if s.ID != "1" {
		t.Errorf("ID = %q, want %q", s.ID, "1")
	}
	if s.Title != "How Great Thou Art" {
		t.Errorf("Title = %q, want %q", s.Title, "How Great Thou Art")
	}
	if s.Author != "Carl Boberg" {
		t.Errorf("Author = %q, want %q", s.Author, "Carl Boberg")
	}
	if s.CCLINumber != 14181 {
		t.Errorf("CCLINumber = %d, want 14181", s.CCLINumber)
	}
	if s.LastScheduledAt == nil {
		t.Error("LastScheduledAt should not be nil")
	}
}

func TestGetSong(t *testing.T) {
	base := testutil.NewTestServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/songs/1" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/vnd.api+json")
		data, _ := os.ReadFile("testdata/song.json")
		w.Write(data)
	}))
	c := &Client{client: base}

	song, err := c.GetSong("1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if song.ID != "1" {
		t.Errorf("ID = %q, want %q", song.ID, "1")
	}
}

func TestCreateSong(t *testing.T) {
	base := testutil.NewTestServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %q, want POST", r.Method)
		}
		if r.URL.Path != "/songs" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		var body reqEnvelope[CreateSongRequest]
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatalf("failed to decode request body: %v", err)
		}
		if body.Data.Attributes.Title != "Amazing Grace" {
			t.Errorf("body title = %q, want %q", body.Data.Attributes.Title, "Amazing Grace")
		}
		w.Header().Set("Content-Type", "application/vnd.api+json")
		w.WriteHeader(http.StatusCreated)
		fmt.Fprint(w, `{"data":{"type":"Song","id":"2","attributes":{"title":"Amazing Grace","author":"John Newton","admin":"","copyright":"Public Domain","ccli_number":0,"hidden":false,"themes":"","notes":"","last_scheduled_short_dates":"","created_at":"2025-01-01T00:00:00Z","updated_at":"2025-01-01T00:00:00Z","last_scheduled_at":null}}}`)
	}))
	c := &Client{client: base}

	song, err := c.CreateSong(CreateSongRequest{Title: "Amazing Grace", Author: "John Newton"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if song.ID != "2" {
		t.Errorf("ID = %q, want %q", song.ID, "2")
	}
	if song.Title != "Amazing Grace" {
		t.Errorf("Title = %q, want %q", song.Title, "Amazing Grace")
	}
}

func TestUpdateSong(t *testing.T) {
	base := testutil.NewTestServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPatch {
			t.Errorf("method = %q, want PATCH", r.Method)
		}
		if r.URL.Path != "/songs/1" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/vnd.api+json")
		fmt.Fprint(w, `{"data":{"type":"Song","id":"1","attributes":{"title":"How Great Thou Art (Updated)","author":"Carl Boberg","admin":"","copyright":"Public Domain","ccli_number":14181,"hidden":false,"themes":"Worship","notes":"","last_scheduled_short_dates":"","created_at":"2025-01-01T00:00:00Z","updated_at":"2025-01-03T00:00:00Z","last_scheduled_at":null}}}`)
	}))
	c := &Client{client: base}

	song, err := c.UpdateSong("1", UpdateSongRequest{Title: "How Great Thou Art (Updated)"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if song.Title != "How Great Thou Art (Updated)" {
		t.Errorf("Title = %q, want %q", song.Title, "How Great Thou Art (Updated)")
	}
}

func TestDeleteSong(t *testing.T) {
	base := testutil.NewTestServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete {
			t.Errorf("method = %q, want DELETE", r.Method)
		}
		if r.URL.Path != "/songs/1" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	c := &Client{client: base}

	if err := c.DeleteSong("1"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}
