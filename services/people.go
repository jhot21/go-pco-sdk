package services

import (
	"fmt"
	"time"

	"codeberg.org/jhot/go-sdk-base/httpclient"
)

type personAttrs struct {
	FirstName               string     `json:"first_name"`
	LastName                string     `json:"last_name"`
	FullName                string     `json:"full_name"`
	Permissions             string     `json:"permissions"`
	MaxPermissions          string     `json:"max_permissions"`
	Status                  string     `json:"status"`
	PhotoURL                string     `json:"photo_url"`
	PhotoThumbnailURL       string     `json:"photo_thumbnail_url"`
	Archived                bool       `json:"archived"`
	CanEditAllPeople        bool       `json:"can_edit_all_people"`
	CanViewAllPeople        bool       `json:"can_view_all_people"`
	SiteAdministrator       bool       `json:"site_administrator"`
	AssignedToRehearsalTeam bool       `json:"assigned_to_rehearsal_team"`
	PreferredApp            string     `json:"preferred_app"`
	CreatedAt               time.Time  `json:"created_at"`
	UpdatedAt               time.Time  `json:"updated_at"`
	ArchivedAt              *time.Time `json:"archived_at"`
	Birthdate               *time.Time `json:"birthdate"`
	Anniversary             *time.Time `json:"anniversary"`
	LoggedInAt              *time.Time `json:"logged_in_at"`
}

func mapPerson(r resource[personAttrs]) Person {
	return Person{
		ID:                      r.ID,
		FirstName:               r.Attributes.FirstName,
		LastName:                r.Attributes.LastName,
		FullName:                r.Attributes.FullName,
		Permissions:             r.Attributes.Permissions,
		MaxPermissions:          r.Attributes.MaxPermissions,
		Status:                  r.Attributes.Status,
		PhotoURL:                r.Attributes.PhotoURL,
		PhotoThumbnailURL:       r.Attributes.PhotoThumbnailURL,
		Archived:                r.Attributes.Archived,
		CanEditAllPeople:        r.Attributes.CanEditAllPeople,
		CanViewAllPeople:        r.Attributes.CanViewAllPeople,
		SiteAdministrator:       r.Attributes.SiteAdministrator,
		AssignedToRehearsalTeam: r.Attributes.AssignedToRehearsalTeam,
		PreferredApp:            r.Attributes.PreferredApp,
		CreatedAt:               r.Attributes.CreatedAt,
		UpdatedAt:               r.Attributes.UpdatedAt,
		ArchivedAt:              r.Attributes.ArchivedAt,
		Birthdate:               r.Attributes.Birthdate,
		Anniversary:             r.Attributes.Anniversary,
		LoggedInAt:              r.Attributes.LoggedInAt,
	}
}

func (c *Client) listPeople(opts ...httpclient.RequestOption) ([]Person, int, error) {
	var env envelope[personAttrs]
	if err := c.client.Get("people", &env, opts...); err != nil {
		return nil, 0, err
	}
	people := make([]Person, len(env.Data))
	for i, r := range env.Data {
		people[i] = mapPerson(r)
	}
	return people, env.Meta.TotalCount, nil
}

// ListPeople returns a single page of people.
func (c *Client) ListPeople(opts ...httpclient.RequestOption) ([]Person, error) {
	people, _, err := c.listPeople(opts...)
	return people, err
}

// ListAllPeople returns all people, fetching all pages.
func (c *Client) ListAllPeople() ([]Person, error) {
	return paginate(func(offset, perPage int) ([]Person, int, error) {
		return c.listPeople(pageOpts(offset, perPage)...)
	})
}

// GetPerson returns a single person by ID.
func (c *Client) GetPerson(id string, opts ...httpclient.RequestOption) (Person, error) {
	var env singleEnvelope[personAttrs]
	if err := c.client.Get(fmt.Sprintf("people/%s", id), &env, opts...); err != nil {
		return Person{}, err
	}
	return mapPerson(env.Data), nil
}
