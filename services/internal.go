package services

import (
	"strconv"

	"codeberg.org/jhot/go-sdk-base/httpclient"
)

// envelope is the JSON:API list response wrapper.
type envelope[T any] struct {
	Data []resource[T] `json:"data"`
	Meta struct {
		TotalCount int `json:"total_count"`
	} `json:"meta"`
}

// resource is a single JSON:API resource object.
type resource[T any] struct {
	ID         string `json:"id"`
	Attributes T      `json:"attributes"`
}

// singleEnvelope is the JSON:API single-resource response wrapper.
type singleEnvelope[T any] struct {
	Data resource[T] `json:"data"`
}

// reqEnvelope wraps a create/update request body in the JSON:API format.
type reqEnvelope[T any] struct {
	Data reqData[T] `json:"data"`
}

type reqData[T any] struct {
	Type       string `json:"type"`
	Attributes T      `json:"attributes"`
}

// wrapReq wraps attrs in a JSON:API request envelope with the given type name.
func wrapReq[T any](typeName string, attrs T) reqEnvelope[T] {
	return reqEnvelope[T]{Data: reqData[T]{Type: typeName, Attributes: attrs}}
}

// paginate calls fetch repeatedly with increasing offsets until all items are collected.
// fetch receives (offset, perPage) and returns (items, totalCount, error).
// Page size is fixed at 100 (PCO maximum).
func paginate[T any](fetch func(offset, perPage int) ([]T, int, error)) ([]T, error) {
	const pageSize = 100
	var all []T
	offset := 0
	for {
		page, total, err := fetch(offset, pageSize)
		if err != nil {
			return nil, err
		}
		all = append(all, page...)
		offset += len(page)
		if len(page) == 0 || offset >= total {
			break
		}
	}
	return all, nil
}

// pageOpts returns RequestOptions that set offset and per_page query parameters.
func pageOpts(offset, perPage int) []httpclient.RequestOption {
	return []httpclient.RequestOption{
		httpclient.WithQueryParam("offset", strconv.Itoa(offset)),
		httpclient.WithQueryParam("per_page", strconv.Itoa(perPage)),
	}
}
