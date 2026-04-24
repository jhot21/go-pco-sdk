package services

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"testing"

	"codeberg.org/jhot/go-sdk-base/testutil"
)

func TestListItems(t *testing.T) {
	base := testutil.NewTestServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/service_types/42/plans/7/items" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/vnd.api+json")
		data, _ := os.ReadFile("testdata/items.json")
		w.Write(data)
	}))
	c := &Client{client: base}

	items, err := c.ListItems("42", "7")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(items) != 1 {
		t.Fatalf("len(items) = %d, want 1", len(items))
	}
	it := items[0]
	if it.ID != "1" {
		t.Errorf("ID = %q, want %q", it.ID, "1")
	}
	if it.Title != "How Great Thou Art" {
		t.Errorf("Title = %q, want %q", it.Title, "How Great Thou Art")
	}
	if it.ItemType != "song" {
		t.Errorf("ItemType = %q, want %q", it.ItemType, "song")
	}
	if it.Length != 300 {
		t.Errorf("Length = %d, want 300", it.Length)
	}
	if it.KeyName != "G" {
		t.Errorf("KeyName = %q, want %q", it.KeyName, "G")
	}
}

func TestGetItem(t *testing.T) {
	base := testutil.NewTestServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/service_types/42/plans/7/items/1" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/vnd.api+json")
		data, _ := os.ReadFile("testdata/item.json")
		w.Write(data)
	}))
	c := &Client{client: base}

	item, err := c.GetItem("42", "7", "1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if item.ID != "1" {
		t.Errorf("ID = %q, want %q", item.ID, "1")
	}
}

func TestCreateItem(t *testing.T) {
	base := testutil.NewTestServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %q, want POST", r.Method)
		}
		if r.URL.Path != "/service_types/42/plans/7/items" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		var body reqEnvelope[CreateItemRequest]
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatalf("failed to decode request body: %v", err)
		}
		if body.Data.Attributes.Title != "Amazing Grace" {
			t.Errorf("body title = %q, want %q", body.Data.Attributes.Title, "Amazing Grace")
		}
		w.Header().Set("Content-Type", "application/vnd.api+json")
		w.WriteHeader(http.StatusCreated)
		fmt.Fprint(w, `{"data":{"type":"Item","id":"2","attributes":{"title":"Amazing Grace","description":"","html_details":"","item_type":"song","service_position":"during","sequence":2,"length":240,"key_name":"A","created_at":"2025-01-01T00:00:00Z","updated_at":"2025-01-01T00:00:00Z"}}}`)
	}))
	c := &Client{client: base}

	item, err := c.CreateItem("42", "7", CreateItemRequest{Title: "Amazing Grace", ItemType: "song"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if item.ID != "2" {
		t.Errorf("ID = %q, want %q", item.ID, "2")
	}
	if item.Title != "Amazing Grace" {
		t.Errorf("Title = %q, want %q", item.Title, "Amazing Grace")
	}
}

func TestUpdateItem(t *testing.T) {
	base := testutil.NewTestServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPatch {
			t.Errorf("method = %q, want PATCH", r.Method)
		}
		if r.URL.Path != "/service_types/42/plans/7/items/1" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/vnd.api+json")
		fmt.Fprint(w, `{"data":{"type":"Item","id":"1","attributes":{"title":"Updated Song","description":"","html_details":"","item_type":"song","service_position":"during","sequence":1,"length":360,"key_name":"C","created_at":"2025-01-01T00:00:00Z","updated_at":"2025-01-03T00:00:00Z"}}}`)
	}))
	c := &Client{client: base}

	item, err := c.UpdateItem("42", "7", "1", UpdateItemRequest{Title: "Updated Song"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if item.Title != "Updated Song" {
		t.Errorf("Title = %q, want %q", item.Title, "Updated Song")
	}
}

func TestDeleteItem(t *testing.T) {
	base := testutil.NewTestServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete {
			t.Errorf("method = %q, want DELETE", r.Method)
		}
		if r.URL.Path != "/service_types/42/plans/7/items/1" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	c := &Client{client: base}

	if err := c.DeleteItem("42", "7", "1"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}
