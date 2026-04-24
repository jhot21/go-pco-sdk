package services

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"testing"

	"codeberg.org/jhot/go-sdk-base/testutil"
)

func TestListFolders(t *testing.T) {
	base := testutil.NewTestServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/folders" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/vnd.api+json")
		data, _ := os.ReadFile("testdata/folders.json")
		w.Write(data)
	}))
	c := &Client{client: base}

	folders, err := c.ListFolders()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(folders) != 1 {
		t.Fatalf("len(folders) = %d, want 1", len(folders))
	}
	f := folders[0]
	if f.ID != "1" {
		t.Errorf("ID = %q, want %q", f.ID, "1")
	}
	if f.Name != "Sundays" {
		t.Errorf("Name = %q, want %q", f.Name, "Sundays")
	}
	if f.CreatedAt.IsZero() {
		t.Error("CreatedAt should not be zero")
	}
}

func TestGetFolder(t *testing.T) {
	base := testutil.NewTestServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/folders/1" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/vnd.api+json")
		data, _ := os.ReadFile("testdata/folder.json")
		w.Write(data)
	}))
	c := &Client{client: base}

	folder, err := c.GetFolder("1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if folder.ID != "1" {
		t.Errorf("ID = %q, want %q", folder.ID, "1")
	}
	if folder.Name != "Sundays" {
		t.Errorf("Name = %q, want %q", folder.Name, "Sundays")
	}
}

func TestCreateFolder(t *testing.T) {
	base := testutil.NewTestServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %q, want POST", r.Method)
		}
		if r.URL.Path != "/folders" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		var body reqEnvelope[CreateFolderRequest]
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatalf("failed to decode request body: %v", err)
		}
		if body.Data.Attributes.Name != "Weekends" {
			t.Errorf("body name = %q, want %q", body.Data.Attributes.Name, "Weekends")
		}
		w.Header().Set("Content-Type", "application/vnd.api+json")
		w.WriteHeader(http.StatusCreated)
		fmt.Fprint(w, `{"data":{"type":"Folder","id":"2","attributes":{"name":"Weekends","created_at":"2025-01-01T00:00:00Z","updated_at":"2025-01-01T00:00:00Z"}}}`)
	}))
	c := &Client{client: base}

	folder, err := c.CreateFolder(CreateFolderRequest{Name: "Weekends"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if folder.ID != "2" {
		t.Errorf("ID = %q, want %q", folder.ID, "2")
	}
	if folder.Name != "Weekends" {
		t.Errorf("Name = %q, want %q", folder.Name, "Weekends")
	}
}

func TestUpdateFolder(t *testing.T) {
	base := testutil.NewTestServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPatch {
			t.Errorf("method = %q, want PATCH", r.Method)
		}
		if r.URL.Path != "/folders/1" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/vnd.api+json")
		fmt.Fprint(w, `{"data":{"type":"Folder","id":"1","attributes":{"name":"Updated","created_at":"2025-01-01T00:00:00Z","updated_at":"2025-01-03T00:00:00Z"}}}`)
	}))
	c := &Client{client: base}

	folder, err := c.UpdateFolder("1", UpdateFolderRequest{Name: "Updated"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if folder.Name != "Updated" {
		t.Errorf("Name = %q, want %q", folder.Name, "Updated")
	}
}

func TestDeleteFolder(t *testing.T) {
	base := testutil.NewTestServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete {
			t.Errorf("method = %q, want DELETE", r.Method)
		}
		if r.URL.Path != "/folders/1" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	c := &Client{client: base}

	if err := c.DeleteFolder("1"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestListFolders_NotFound(t *testing.T) {
	base := testutil.NewTestServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		fmt.Fprint(w, `{"errors":[{"status":"404","title":"Not Found"}]}`)
	}))
	c := &Client{client: base}

	_, err := c.ListFolders()
	if err == nil {
		t.Fatal("expected error for 404, got nil")
	}
}
