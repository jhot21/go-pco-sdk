package services

import (
	"fmt"
	"time"

	"codeberg.org/jhot/go-sdk-base/httpclient"
)

type planAttrs struct {
	Title                string     `json:"title"`
	SeriesTitle          string     `json:"series_title"`
	Dates                string     `json:"dates"`
	ShortDates           string     `json:"short_dates"`
	SortDate             time.Time  `json:"sort_date"`
	TotalLength          int        `json:"total_length"`
	ItemsCount           int        `json:"items_count"`
	PlanPeopleCount      int        `json:"plan_people_count"`
	PlanNotesCount       int        `json:"plan_notes_count"`
	NeededPositionsCount int        `json:"needed_positions_count"`
	ServiceTimeCount     int        `json:"service_time_count"`
	RehearsalTimeCount   int        `json:"rehearsal_time_count"`
	OtherTimeCount       int        `json:"other_time_count"`
	Public               bool       `json:"public"`
	MultiDay             bool       `json:"multi_day"`
	RemindersDisabled    bool       `json:"reminders_disabled"`
	Rehearsable          bool       `json:"rehearsable"`
	PlanningCenterURL    string     `json:"planning_center_url"`
	CreatedAt            time.Time  `json:"created_at"`
	UpdatedAt            time.Time  `json:"updated_at"`
	LastTimeAt           *time.Time `json:"last_time_at"`
	FilesExpireAt        *time.Time `json:"files_expire_at"`
}

func mapPlan(r resource[planAttrs]) Plan {
	return Plan{
		ID:                   r.ID,
		Title:                r.Attributes.Title,
		SeriesTitle:          r.Attributes.SeriesTitle,
		Dates:                r.Attributes.Dates,
		ShortDates:           r.Attributes.ShortDates,
		SortDate:             r.Attributes.SortDate,
		TotalLength:          r.Attributes.TotalLength,
		ItemsCount:           r.Attributes.ItemsCount,
		PlanPeopleCount:      r.Attributes.PlanPeopleCount,
		PlanNotesCount:       r.Attributes.PlanNotesCount,
		NeededPositionsCount: r.Attributes.NeededPositionsCount,
		ServiceTimeCount:     r.Attributes.ServiceTimeCount,
		RehearsalTimeCount:   r.Attributes.RehearsalTimeCount,
		OtherTimeCount:       r.Attributes.OtherTimeCount,
		Public:               r.Attributes.Public,
		MultiDay:             r.Attributes.MultiDay,
		RemindersDisabled:    r.Attributes.RemindersDisabled,
		Rehearsable:          r.Attributes.Rehearsable,
		PlanningCenterURL:    r.Attributes.PlanningCenterURL,
		CreatedAt:            r.Attributes.CreatedAt,
		UpdatedAt:            r.Attributes.UpdatedAt,
		LastTimeAt:           r.Attributes.LastTimeAt,
		FilesExpireAt:        r.Attributes.FilesExpireAt,
	}
}

func (c *Client) listPlans(serviceTypeID string, opts ...httpclient.RequestOption) ([]Plan, int, error) {
	var env envelope[planAttrs]
	path := fmt.Sprintf("service_types/%s/plans", serviceTypeID)
	if err := c.client.Get(path, &env, opts...); err != nil {
		return nil, 0, err
	}
	plans := make([]Plan, len(env.Data))
	for i, r := range env.Data {
		plans[i] = mapPlan(r)
	}
	return plans, env.Meta.TotalCount, nil
}

// ListPlans returns a single page of plans for the given service type.
func (c *Client) ListPlans(serviceTypeID string, opts ...httpclient.RequestOption) ([]Plan, error) {
	plans, _, err := c.listPlans(serviceTypeID, opts...)
	return plans, err
}

// ListAllPlans returns all plans for the given service type, fetching all pages.
func (c *Client) ListAllPlans(serviceTypeID string) ([]Plan, error) {
	return paginate(func(offset, perPage int) ([]Plan, int, error) {
		return c.listPlans(serviceTypeID, pageOpts(offset, perPage)...)
	})
}

// GetPlan returns a single plan by service type ID and plan ID.
func (c *Client) GetPlan(serviceTypeID, planID string, opts ...httpclient.RequestOption) (Plan, error) {
	var env singleEnvelope[planAttrs]
	path := fmt.Sprintf("service_types/%s/plans/%s", serviceTypeID, planID)
	if err := c.client.Get(path, &env, opts...); err != nil {
		return Plan{}, err
	}
	return mapPlan(env.Data), nil
}

// CreatePlan creates a new plan within the given service type.
func (c *Client) CreatePlan(serviceTypeID string, req CreatePlanRequest) (Plan, error) {
	var env singleEnvelope[planAttrs]
	path := fmt.Sprintf("service_types/%s/plans", serviceTypeID)
	if err := c.client.Post(path, wrapReq("Plan", req), &env); err != nil {
		return Plan{}, err
	}
	return mapPlan(env.Data), nil
}

// UpdatePlan updates a plan by service type ID and plan ID.
func (c *Client) UpdatePlan(serviceTypeID, planID string, req UpdatePlanRequest) (Plan, error) {
	var env singleEnvelope[planAttrs]
	path := fmt.Sprintf("service_types/%s/plans/%s", serviceTypeID, planID)
	if err := c.client.Patch(path, wrapReq("Plan", req), &env); err != nil {
		return Plan{}, err
	}
	return mapPlan(env.Data), nil
}

// DeletePlan deletes a plan by service type ID and plan ID.
func (c *Client) DeletePlan(serviceTypeID, planID string) error {
	return c.client.Delete(fmt.Sprintf("service_types/%s/plans/%s", serviceTypeID, planID), nil)
}
