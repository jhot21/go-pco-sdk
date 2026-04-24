package services

import (
	"fmt"
	"time"

	"codeberg.org/jhot/go-sdk-base/httpclient"
)

type folderAttrs struct {
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func mapFolder(r resource[folderAttrs]) Folder {
	return Folder{
		ID:        r.ID,
		Name:      r.Attributes.Name,
		CreatedAt: r.Attributes.CreatedAt,
		UpdatedAt: r.Attributes.UpdatedAt,
	}
}

func (c *Client) listFolders(opts ...httpclient.RequestOption) ([]Folder, int, error) {
	var env envelope[folderAttrs]
	if err := c.client.Get("folders", &env, opts...); err != nil {
		return nil, 0, err
	}
	folders := make([]Folder, len(env.Data))
	for i, r := range env.Data {
		folders[i] = mapFolder(r)
	}
	return folders, env.Meta.TotalCount, nil
}

// ListFolders returns a single page of folders.
func (c *Client) ListFolders(opts ...httpclient.RequestOption) ([]Folder, error) {
	folders, _, err := c.listFolders(opts...)
	return folders, err
}

// ListAllFolders returns all folders, fetching all pages.
func (c *Client) ListAllFolders() ([]Folder, error) {
	return paginate(func(offset, perPage int) ([]Folder, int, error) {
		return c.listFolders(pageOpts(offset, perPage)...)
	})
}

// GetFolder returns a single folder by ID.
func (c *Client) GetFolder(id string, opts ...httpclient.RequestOption) (Folder, error) {
	var env singleEnvelope[folderAttrs]
	if err := c.client.Get(fmt.Sprintf("folders/%s", id), &env, opts...); err != nil {
		return Folder{}, err
	}
	return mapFolder(env.Data), nil
}

// CreateFolder creates a new folder.
func (c *Client) CreateFolder(req CreateFolderRequest) (Folder, error) {
	var env singleEnvelope[folderAttrs]
	if err := c.client.Post("folders", wrapReq("Folder", req), &env); err != nil {
		return Folder{}, err
	}
	return mapFolder(env.Data), nil
}

// UpdateFolder updates a folder by ID.
func (c *Client) UpdateFolder(id string, req UpdateFolderRequest) (Folder, error) {
	var env singleEnvelope[folderAttrs]
	if err := c.client.Patch(fmt.Sprintf("folders/%s", id), wrapReq("Folder", req), &env); err != nil {
		return Folder{}, err
	}
	return mapFolder(env.Data), nil
}

// DeleteFolder deletes a folder by ID.
func (c *Client) DeleteFolder(id string) error {
	return c.client.Delete(fmt.Sprintf("folders/%s", id), nil)
}
