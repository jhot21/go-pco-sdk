// Package services provides a client for the Planning Center Services API.
package services

import (
	pco "codeberg.org/jhot/go-pco-sdk"
	"codeberg.org/jhot/go-sdk-base/httpclient"
)

const (
	baseURL    = "https://api.planningcenteronline.com/services/v2"
	apiVersion = "2018-11-01"
)

// Client is a Planning Center Services API client.
type Client struct {
	client *httpclient.Client
}

// New creates a Services API client using the provided Config.
func New(cfg *pco.Config) *Client {
	opts := append(cfg.Options(),
		httpclient.WithHeader("X-PCO-API-Version", apiVersion),
	)
	return &Client{
		client: httpclient.New(baseURL, opts...),
	}
}
