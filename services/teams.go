package services

import (
	"fmt"
	"time"

	"codeberg.org/jhot/go-sdk-base/httpclient"
)

type teamAttrs struct {
	Name                        string     `json:"name"`
	Sequence                    int        `json:"sequence"`
	StageColor                  string     `json:"stage_color"`
	StageVariant                string     `json:"stage_variant"`
	DefaultStatus               string     `json:"default_status"`
	DefaultPrepareNotifications bool       `json:"default_prepare_notifications"`
	RehearsalTeam               bool       `json:"rehearsal_team"`
	SecureTeam                  bool       `json:"secure_team"`
	AssignedDirectly            bool       `json:"assigned_directly"`
	ScheduleTo                  string     `json:"schedule_to"`
	LastPlanFrom                string     `json:"last_plan_from"`
	CreatedAt                   time.Time  `json:"created_at"`
	UpdatedAt                   time.Time  `json:"updated_at"`
	ArchivedAt                  *time.Time `json:"archived_at"`
	DeletedAt                   *time.Time `json:"deleted_at"`
}

func mapTeam(r resource[teamAttrs]) Team {
	return Team{
		ID:                          r.ID,
		Name:                        r.Attributes.Name,
		Sequence:                    r.Attributes.Sequence,
		StageColor:                  r.Attributes.StageColor,
		StageVariant:                r.Attributes.StageVariant,
		DefaultStatus:               r.Attributes.DefaultStatus,
		DefaultPrepareNotifications: r.Attributes.DefaultPrepareNotifications,
		RehearsalTeam:               r.Attributes.RehearsalTeam,
		SecureTeam:                  r.Attributes.SecureTeam,
		AssignedDirectly:            r.Attributes.AssignedDirectly,
		ScheduleTo:                  r.Attributes.ScheduleTo,
		LastPlanFrom:                r.Attributes.LastPlanFrom,
		CreatedAt:                   r.Attributes.CreatedAt,
		UpdatedAt:                   r.Attributes.UpdatedAt,
		ArchivedAt:                  r.Attributes.ArchivedAt,
		DeletedAt:                   r.Attributes.DeletedAt,
	}
}

func (c *Client) listTeams(opts ...httpclient.RequestOption) ([]Team, int, error) {
	var env envelope[teamAttrs]
	if err := c.client.Get("teams", &env, opts...); err != nil {
		return nil, 0, err
	}
	teams := make([]Team, len(env.Data))
	for i, r := range env.Data {
		teams[i] = mapTeam(r)
	}
	return teams, env.Meta.TotalCount, nil
}

// ListTeams returns a single page of teams.
func (c *Client) ListTeams(opts ...httpclient.RequestOption) ([]Team, error) {
	teams, _, err := c.listTeams(opts...)
	return teams, err
}

// ListAllTeams returns all teams, fetching all pages.
func (c *Client) ListAllTeams() ([]Team, error) {
	return paginate(func(offset, perPage int) ([]Team, int, error) {
		return c.listTeams(pageOpts(offset, perPage)...)
	})
}

// GetTeam returns a single team by ID.
func (c *Client) GetTeam(id string, opts ...httpclient.RequestOption) (Team, error) {
	var env singleEnvelope[teamAttrs]
	if err := c.client.Get(fmt.Sprintf("teams/%s", id), &env, opts...); err != nil {
		return Team{}, err
	}
	return mapTeam(env.Data), nil
}
