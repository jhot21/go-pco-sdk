package services

import (
	"fmt"
	"time"

	"codeberg.org/jhot/go-sdk-base/httpclient"
)

type serviceTypeAttrs struct {
	Name                       string     `json:"name"`
	Sequence                   int        `json:"sequence"`
	Frequency                  string     `json:"frequency"`
	Permissions                string     `json:"permissions"`
	BackgroundCheckPermissions string     `json:"background_check_permissions"`
	AttachmentTypesEnabled     bool       `json:"attachment_types_enabled"`
	ScheduledPublish           bool       `json:"scheduled_publish"`
	CreatedAt                  time.Time  `json:"created_at"`
	UpdatedAt                  time.Time  `json:"updated_at"`
	ArchivedAt                 *time.Time `json:"archived_at"`
	DeletedAt                  *time.Time `json:"deleted_at"`
}

func mapServiceType(r resource[serviceTypeAttrs]) ServiceType {
	return ServiceType{
		ID:                         r.ID,
		Name:                       r.Attributes.Name,
		Sequence:                   r.Attributes.Sequence,
		Frequency:                  r.Attributes.Frequency,
		Permissions:                r.Attributes.Permissions,
		BackgroundCheckPermissions: r.Attributes.BackgroundCheckPermissions,
		AttachmentTypesEnabled:     r.Attributes.AttachmentTypesEnabled,
		ScheduledPublish:           r.Attributes.ScheduledPublish,
		CreatedAt:                  r.Attributes.CreatedAt,
		UpdatedAt:                  r.Attributes.UpdatedAt,
		ArchivedAt:                 r.Attributes.ArchivedAt,
		DeletedAt:                  r.Attributes.DeletedAt,
	}
}

func (c *Client) listServiceTypes(opts ...httpclient.RequestOption) ([]ServiceType, int, error) {
	var env envelope[serviceTypeAttrs]
	if err := c.client.Get("service_types", &env, opts...); err != nil {
		return nil, 0, err
	}
	types := make([]ServiceType, len(env.Data))
	for i, r := range env.Data {
		types[i] = mapServiceType(r)
	}
	return types, env.Meta.TotalCount, nil
}

// ListServiceTypes returns a single page of service types.
func (c *Client) ListServiceTypes(opts ...httpclient.RequestOption) ([]ServiceType, error) {
	types, _, err := c.listServiceTypes(opts...)
	return types, err
}

// ListAllServiceTypes returns all service types, fetching all pages.
func (c *Client) ListAllServiceTypes() ([]ServiceType, error) {
	return paginate(func(offset, perPage int) ([]ServiceType, int, error) {
		return c.listServiceTypes(pageOpts(offset, perPage)...)
	})
}

// GetServiceType returns a single service type by ID.
func (c *Client) GetServiceType(id string, opts ...httpclient.RequestOption) (ServiceType, error) {
	var env singleEnvelope[serviceTypeAttrs]
	if err := c.client.Get(fmt.Sprintf("service_types/%s", id), &env, opts...); err != nil {
		return ServiceType{}, err
	}
	return mapServiceType(env.Data), nil
}

// CreateServiceType creates a new service type.
func (c *Client) CreateServiceType(req CreateServiceTypeRequest) (ServiceType, error) {
	var env singleEnvelope[serviceTypeAttrs]
	if err := c.client.Post("service_types", wrapReq("ServiceType", req), &env); err != nil {
		return ServiceType{}, err
	}
	return mapServiceType(env.Data), nil
}

// UpdateServiceType updates a service type by ID.
func (c *Client) UpdateServiceType(id string, req UpdateServiceTypeRequest) (ServiceType, error) {
	var env singleEnvelope[serviceTypeAttrs]
	if err := c.client.Patch(fmt.Sprintf("service_types/%s", id), wrapReq("ServiceType", req), &env); err != nil {
		return ServiceType{}, err
	}
	return mapServiceType(env.Data), nil
}

// DeleteServiceType deletes a service type by ID.
func (c *Client) DeleteServiceType(id string) error {
	return c.client.Delete(fmt.Sprintf("service_types/%s", id), nil)
}
