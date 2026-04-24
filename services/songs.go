package services

import (
	"fmt"
	"time"

	"codeberg.org/jhot/go-sdk-base/httpclient"
)

type songAttrs struct {
	Title                   string     `json:"title"`
	Author                  string     `json:"author"`
	Admin                   string     `json:"admin"`
	Copyright               string     `json:"copyright"`
	CCLINumber              int        `json:"ccli_number"`
	Hidden                  bool       `json:"hidden"`
	Themes                  string     `json:"themes"`
	Notes                   string     `json:"notes"`
	LastScheduledShortDates string     `json:"last_scheduled_short_dates"`
	CreatedAt               time.Time  `json:"created_at"`
	UpdatedAt               time.Time  `json:"updated_at"`
	LastScheduledAt         *time.Time `json:"last_scheduled_at"`
}

func mapSong(r resource[songAttrs]) Song {
	return Song{
		ID:                      r.ID,
		Title:                   r.Attributes.Title,
		Author:                  r.Attributes.Author,
		Admin:                   r.Attributes.Admin,
		Copyright:               r.Attributes.Copyright,
		CCLINumber:              r.Attributes.CCLINumber,
		Hidden:                  r.Attributes.Hidden,
		Themes:                  r.Attributes.Themes,
		Notes:                   r.Attributes.Notes,
		LastScheduledShortDates: r.Attributes.LastScheduledShortDates,
		CreatedAt:               r.Attributes.CreatedAt,
		UpdatedAt:               r.Attributes.UpdatedAt,
		LastScheduledAt:         r.Attributes.LastScheduledAt,
	}
}

func (c *Client) listSongs(opts ...httpclient.RequestOption) ([]Song, int, error) {
	var env envelope[songAttrs]
	if err := c.client.Get("songs", &env, opts...); err != nil {
		return nil, 0, err
	}
	songs := make([]Song, len(env.Data))
	for i, r := range env.Data {
		songs[i] = mapSong(r)
	}
	return songs, env.Meta.TotalCount, nil
}

// ListSongs returns a single page of songs.
func (c *Client) ListSongs(opts ...httpclient.RequestOption) ([]Song, error) {
	songs, _, err := c.listSongs(opts...)
	return songs, err
}

// ListAllSongs returns all songs, fetching all pages.
func (c *Client) ListAllSongs() ([]Song, error) {
	return paginate(func(offset, perPage int) ([]Song, int, error) {
		return c.listSongs(pageOpts(offset, perPage)...)
	})
}

// GetSong returns a single song by ID.
func (c *Client) GetSong(id string, opts ...httpclient.RequestOption) (Song, error) {
	var env singleEnvelope[songAttrs]
	if err := c.client.Get(fmt.Sprintf("songs/%s", id), &env, opts...); err != nil {
		return Song{}, err
	}
	return mapSong(env.Data), nil
}

// CreateSong creates a new song.
func (c *Client) CreateSong(req CreateSongRequest) (Song, error) {
	var env singleEnvelope[songAttrs]
	if err := c.client.Post("songs", wrapReq("Song", req), &env); err != nil {
		return Song{}, err
	}
	return mapSong(env.Data), nil
}

// UpdateSong updates a song by ID.
func (c *Client) UpdateSong(id string, req UpdateSongRequest) (Song, error) {
	var env singleEnvelope[songAttrs]
	if err := c.client.Patch(fmt.Sprintf("songs/%s", id), wrapReq("Song", req), &env); err != nil {
		return Song{}, err
	}
	return mapSong(env.Data), nil
}

// DeleteSong deletes a song by ID.
func (c *Client) DeleteSong(id string) error {
	return c.client.Delete(fmt.Sprintf("songs/%s", id), nil)
}
