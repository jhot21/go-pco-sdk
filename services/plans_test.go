package services

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"testing"

	"codeberg.org/jhot/go-sdk-base/testutil"
)

func TestListPlans(t *testing.T) {
	base := testutil.NewTestServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/service_types/42/plans" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/vnd.api+json")
		data, _ := os.ReadFile("testdata/plans.json")
		w.Write(data)
	}))
	c := &Client{client: base}

	plans, err := c.ListPlans("42")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(plans) != 1 {
		t.Fatalf("len(plans) = %d, want 1", len(plans))
	}
	p := plans[0]
	if p.ID != "1" {
		t.Errorf("ID = %q, want %q", p.ID, "1")
	}
	if p.Title != "Morning Service" {
		t.Errorf("Title = %q, want %q", p.Title, "Morning Service")
	}
	if p.SeriesTitle != "Christmas Series" {
		t.Errorf("SeriesTitle = %q, want %q", p.SeriesTitle, "Christmas Series")
	}
	if !p.Public {
		t.Error("Public should be true")
	}
	if p.TotalLength != 3600 {
		t.Errorf("TotalLength = %d, want 3600", p.TotalLength)
	}
	if p.SortDate.IsZero() {
		t.Error("SortDate should not be zero")
	}
	if p.LastTimeAt != nil {
		t.Errorf("LastTimeAt = %v, want nil", p.LastTimeAt)
	}
}

func TestGetPlan(t *testing.T) {
	base := testutil.NewTestServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/service_types/42/plans/1" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/vnd.api+json")
		data, _ := os.ReadFile("testdata/plan.json")
		w.Write(data)
	}))
	c := &Client{client: base}

	plan, err := c.GetPlan("42", "1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if plan.ID != "1" {
		t.Errorf("ID = %q, want %q", plan.ID, "1")
	}
}

func TestCreatePlan(t *testing.T) {
	base := testutil.NewTestServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %q, want POST", r.Method)
		}
		if r.URL.Path != "/service_types/42/plans" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		var body reqEnvelope[CreatePlanRequest]
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatalf("failed to decode request body: %v", err)
		}
		if body.Data.Attributes.Title != "Easter Service" {
			t.Errorf("body title = %q, want %q", body.Data.Attributes.Title, "Easter Service")
		}
		w.Header().Set("Content-Type", "application/vnd.api+json")
		w.WriteHeader(http.StatusCreated)
		fmt.Fprint(w, `{"data":{"type":"Plan","id":"2","attributes":{"title":"Easter Service","series_title":"","dates":"","short_dates":"","sort_date":"2025-04-20T09:00:00Z","total_length":0,"items_count":0,"plan_people_count":0,"plan_notes_count":0,"needed_positions_count":0,"service_time_count":0,"rehearsal_time_count":0,"other_time_count":0,"public":false,"multi_day":false,"reminders_disabled":false,"rehearsable":false,"planning_center_url":"","created_at":"2025-01-01T00:00:00Z","updated_at":"2025-01-01T00:00:00Z","last_time_at":null,"files_expire_at":null}}}`)
	}))
	c := &Client{client: base}

	plan, err := c.CreatePlan("42", CreatePlanRequest{Title: "Easter Service"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if plan.ID != "2" {
		t.Errorf("ID = %q, want %q", plan.ID, "2")
	}
	if plan.Title != "Easter Service" {
		t.Errorf("Title = %q, want %q", plan.Title, "Easter Service")
	}
}

func TestUpdatePlan(t *testing.T) {
	base := testutil.NewTestServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPatch {
			t.Errorf("method = %q, want PATCH", r.Method)
		}
		if r.URL.Path != "/service_types/42/plans/1" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/vnd.api+json")
		fmt.Fprint(w, `{"data":{"type":"Plan","id":"1","attributes":{"title":"Updated Service","series_title":"","dates":"","short_dates":"","sort_date":"2025-12-25T09:00:00Z","total_length":0,"items_count":0,"plan_people_count":0,"plan_notes_count":0,"needed_positions_count":0,"service_time_count":0,"rehearsal_time_count":0,"other_time_count":0,"public":false,"multi_day":false,"reminders_disabled":false,"rehearsable":false,"planning_center_url":"","created_at":"2025-01-01T00:00:00Z","updated_at":"2025-01-03T00:00:00Z","last_time_at":null,"files_expire_at":null}}}`)
	}))
	c := &Client{client: base}

	plan, err := c.UpdatePlan("42", "1", UpdatePlanRequest{Title: "Updated Service"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if plan.Title != "Updated Service" {
		t.Errorf("Title = %q, want %q", plan.Title, "Updated Service")
	}
}

func TestDeletePlan(t *testing.T) {
	base := testutil.NewTestServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete {
			t.Errorf("method = %q, want DELETE", r.Method)
		}
		if r.URL.Path != "/service_types/42/plans/1" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	c := &Client{client: base}

	if err := c.DeletePlan("42", "1"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}
