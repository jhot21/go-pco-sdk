# Planning Center API SDK

Go SDK for the Planning Center REST API. Built on [`codeberg.org/jhot/go-sdk-base`](https://codeberg.org/jhot/go-sdk-base).

Module path: `codeberg.org/jhot/go-pco-sdk`

## Structure

```
go-pco-sdk/
├── config.go           # Shared Config for all product clients
└── services/
    ├── client.go       # services.Client, New(cfg)
    ├── internal.go     # JSON:API envelope types + generic paginator (unexported)
    ├── structs.go      # All exported types + request types
    ├── folders.go      # Folder CRUD
    ├── service_types.go
    ├── plans.go
    ├── items.go
    ├── songs.go
    ├── teams.go
    ├── people.go
    └── testdata/       # JSON fixture files for tests
```

## Auth

```go
cfg := pco.NewConfig(
    pco.WithPAT("app_id", "secret"),              // HTTP Basic (PAT)
    // or: pco.WithBearerToken("oauth_token"),    // Bearer (OAuth)
    pco.WithUserAgent("myapp/1.0 (me@example.com)"),
)
svc := services.New(cfg)
```

## API Method Pattern

```go
// Single page
plans, err := svc.ListPlans(serviceTypeID)

// All pages (auto-paginates)
plans, err := svc.ListAllPlans(serviceTypeID)

// Get single
plan, err := svc.GetPlan(serviceTypeID, planID)

// Create
plan, err := svc.CreatePlan(serviceTypeID, services.CreatePlanRequest{Title: "Sunday"})

// Update
plan, err := svc.UpdatePlan(serviceTypeID, planID, services.UpdatePlanRequest{Title: "Sunday AM"})

// Delete
err = svc.DeletePlan(serviceTypeID, planID)
```

## Error Handling

```go
import (
    "errors"
    "codeberg.org/jhot/go-sdk-base/apierror"
)

var apiErr *apierror.APIError
if errors.As(err, &apiErr) {
    if apiErr.IsNotFound()    { /* 404 */ }
    if apiErr.IsRateLimited() { /* 429 — check apiErr.Headers.Get("Retry-After") */ }
    if apiErr.IsServerError() { /* 5xx */ }
}
```

## Running Tests

```bash
task test
# or: go test ./...
```
