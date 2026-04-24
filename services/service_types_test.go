package services

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"testing"

	"codeberg.org/jhot/go-sdk-base/testutil"
)

func TestListServiceTypes(t *testing.T) {
	base := testutil.NewTestServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/service_types" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/vnd.api+json")
		data, _ := os.ReadFile("testdata/service_types.json")
		w.Write(data)
	}))
	c := &Client{client: base}

	types, err := c.ListServiceTypes()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(types) != 1 {
		t.Fatalf("len(types) = %d, want 1", len(types))
	}
	st := types[0]
	if st.ID != "1" {
		t.Errorf("ID = %q, want %q", st.ID, "1")
	}
	if st.Name != "Sunday Morning" {
		t.Errorf("Name = %q, want %q", st.Name, "Sunday Morning")
	}
	if st.Sequence != 1 {
		t.Errorf("Sequence = %d, want 1", st.Sequence)
	}
	if !st.AttachmentTypesEnabled {
		t.Error("AttachmentTypesEnabled should be true")
	}
	if st.ArchivedAt != nil {
		t.Errorf("ArchivedAt = %v, want nil", st.ArchivedAt)
	}
	if st.CreatedAt.IsZero() {
		t.Error("CreatedAt should not be zero")
	}
}

func TestGetServiceType(t *testing.T) {
	base := testutil.NewTestServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/service_types/1" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/vnd.api+json")
		data, _ := os.ReadFile("testdata/service_type.json")
		w.Write(data)
	}))
	c := &Client{client: base}

	st, err := c.GetServiceType("1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if st.ID != "1" {
		t.Errorf("ID = %q, want %q", st.ID, "1")
	}
	if st.Name != "Sunday Morning" {
		t.Errorf("Name = %q, want %q", st.Name, "Sunday Morning")
	}
}

func TestCreateServiceType(t *testing.T) {
	base := testutil.NewTestServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %q, want POST", r.Method)
		}
		if r.URL.Path != "/service_types" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		var body reqEnvelope[CreateServiceTypeRequest]
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatalf("failed to decode request body: %v", err)
		}
		if body.Data.Attributes.Name != "Wednesday Night" {
			t.Errorf("body name = %q, want %q", body.Data.Attributes.Name, "Wednesday Night")
		}
		w.Header().Set("Content-Type", "application/vnd.api+json")
		w.WriteHeader(http.StatusCreated)
		fmt.Fprint(w, `{"data":{"type":"ServiceType","id":"2","attributes":{"name":"Wednesday Night","sequence":2,"frequency":"weekly","permissions":"Viewer","background_check_permissions":"none","attachment_types_enabled":false,"scheduled_publish":false,"created_at":"2025-01-01T00:00:00Z","updated_at":"2025-01-01T00:00:00Z","archived_at":null,"deleted_at":null}}}`)
	}))
	c := &Client{client: base}

	st, err := c.CreateServiceType(CreateServiceTypeRequest{Name: "Wednesday Night"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if st.ID != "2" {
		t.Errorf("ID = %q, want %q", st.ID, "2")
	}
	if st.Name != "Wednesday Night" {
		t.Errorf("Name = %q, want %q", st.Name, "Wednesday Night")
	}
}

func TestUpdateServiceType(t *testing.T) {
	base := testutil.NewTestServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPatch {
			t.Errorf("method = %q, want PATCH", r.Method)
		}
		if r.URL.Path != "/service_types/1" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/vnd.api+json")
		fmt.Fprint(w, `{"data":{"type":"ServiceType","id":"1","attributes":{"name":"Sunday AM","sequence":1,"frequency":"weekly","permissions":"Viewer","background_check_permissions":"none","attachment_types_enabled":true,"scheduled_publish":false,"created_at":"2025-01-01T00:00:00Z","updated_at":"2025-01-03T00:00:00Z","archived_at":null,"deleted_at":null}}}`)
	}))
	c := &Client{client: base}

	st, err := c.UpdateServiceType("1", UpdateServiceTypeRequest{Name: "Sunday AM"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if st.Name != "Sunday AM" {
		t.Errorf("Name = %q, want %q", st.Name, "Sunday AM")
	}
}

func TestDeleteServiceType(t *testing.T) {
	base := testutil.NewTestServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete {
			t.Errorf("method = %q, want DELETE", r.Method)
		}
		if r.URL.Path != "/service_types/1" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	c := &Client{client: base}

	if err := c.DeleteServiceType("1"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}
