package services

import (
	"fmt"
	"time"

	"codeberg.org/jhot/go-sdk-base/httpclient"
)

type itemAttrs struct {
	Title           string    `json:"title"`
	Description     string    `json:"description"`
	HTMLDetails     string    `json:"html_details"`
	ItemType        string    `json:"item_type"`
	ServicePosition string    `json:"service_position"`
	Sequence        int       `json:"sequence"`
	Length          int       `json:"length"`
	KeyName         string    `json:"key_name"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

func mapItem(r resource[itemAttrs]) Item {
	return Item{
		ID:              r.ID,
		Title:           r.Attributes.Title,
		Description:     r.Attributes.Description,
		HTMLDetails:     r.Attributes.HTMLDetails,
		ItemType:        r.Attributes.ItemType,
		ServicePosition: r.Attributes.ServicePosition,
		Sequence:        r.Attributes.Sequence,
		Length:          r.Attributes.Length,
		KeyName:         r.Attributes.KeyName,
		CreatedAt:       r.Attributes.CreatedAt,
		UpdatedAt:       r.Attributes.UpdatedAt,
	}
}

func (c *Client) listItems(serviceTypeID, planID string, opts ...httpclient.RequestOption) ([]Item, int, error) {
	var env envelope[itemAttrs]
	path := fmt.Sprintf("service_types/%s/plans/%s/items", serviceTypeID, planID)
	if err := c.client.Get(path, &env, opts...); err != nil {
		return nil, 0, err
	}
	items := make([]Item, len(env.Data))
	for i, r := range env.Data {
		items[i] = mapItem(r)
	}
	return items, env.Meta.TotalCount, nil
}

// ListItems returns a single page of items for the given service type and plan.
func (c *Client) ListItems(serviceTypeID, planID string, opts ...httpclient.RequestOption) ([]Item, error) {
	items, _, err := c.listItems(serviceTypeID, planID, opts...)
	return items, err
}

// ListAllItems returns all items for the given service type and plan, fetching all pages.
func (c *Client) ListAllItems(serviceTypeID, planID string) ([]Item, error) {
	return paginate(func(offset, perPage int) ([]Item, int, error) {
		return c.listItems(serviceTypeID, planID, pageOpts(offset, perPage)...)
	})
}

// GetItem returns a single item by service type ID, plan ID, and item ID.
func (c *Client) GetItem(serviceTypeID, planID, itemID string, opts ...httpclient.RequestOption) (Item, error) {
	var env singleEnvelope[itemAttrs]
	path := fmt.Sprintf("service_types/%s/plans/%s/items/%s", serviceTypeID, planID, itemID)
	if err := c.client.Get(path, &env, opts...); err != nil {
		return Item{}, err
	}
	return mapItem(env.Data), nil
}

// CreateItem creates a new item within the given service type and plan.
func (c *Client) CreateItem(serviceTypeID, planID string, req CreateItemRequest) (Item, error) {
	var env singleEnvelope[itemAttrs]
	path := fmt.Sprintf("service_types/%s/plans/%s/items", serviceTypeID, planID)
	if err := c.client.Post(path, wrapReq("Item", req), &env); err != nil {
		return Item{}, err
	}
	return mapItem(env.Data), nil
}

// UpdateItem updates an item by service type ID, plan ID, and item ID.
func (c *Client) UpdateItem(serviceTypeID, planID, itemID string, req UpdateItemRequest) (Item, error) {
	var env singleEnvelope[itemAttrs]
	path := fmt.Sprintf("service_types/%s/plans/%s/items/%s", serviceTypeID, planID, itemID)
	if err := c.client.Patch(path, wrapReq("Item", req), &env); err != nil {
		return Item{}, err
	}
	return mapItem(env.Data), nil
}

// DeleteItem deletes an item by service type ID, plan ID, and item ID.
func (c *Client) DeleteItem(serviceTypeID, planID, itemID string) error {
	return c.client.Delete(fmt.Sprintf("service_types/%s/plans/%s/items/%s", serviceTypeID, planID, itemID), nil)
}
