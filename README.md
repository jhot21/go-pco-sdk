# go-pco-sdk

Go SDK for the [Planning Center Services API](https://api.planningcenteronline.com/docs/overview).

## Installation

```bash
go get codeberg.org/jhot/go-pco-sdk
```

Requires Go 1.26+.

## Quick Start

```go
package main

import (
    "fmt"

    pco "codeberg.org/jhot/go-pco-sdk"
    "codeberg.org/jhot/go-pco-sdk/services"
)

func main() {
    cfg := pco.NewConfig(
        pco.WithPAT("your_app_id", "your_secret"),
        pco.WithUserAgent("MyApp/1.0 (you@example.com)"),
    )

    svc := services.New(cfg)

    plans, err := svc.ListPlans("your_service_type_id")
    if err != nil {
        panic(err)
    }

    for _, p := range plans {
        fmt.Println(p.Title, p.Dates)
    }
}
```

## Authentication

Planning Center supports two authentication methods. See the [Authentication docs](https://api.planningcenteronline.com/docs/overview/authentication) for details on obtaining credentials.

### Personal Access Token (PAT)

Use HTTP Basic Auth with the credentials shown on your [developer dashboard](https://api.planningcenteronline.com/oauth/applications):

```go
cfg := pco.NewConfig(
    pco.WithPAT("app_id", "secret"),
    pco.WithUserAgent("MyApp/1.0 (you@example.com)"),
)
```

### OAuth Bearer Token

Use a Bearer token obtained through the OAuth flow:

```go
cfg := pco.NewConfig(
    pco.WithBearerToken("oauth_access_token"),
    pco.WithUserAgent("MyApp/1.0 (you@example.com)"),
)
```

### User-Agent

Planning Center **requires** a `User-Agent` header. The recommended format is `AppName/Version (contact@email.com)`.

## Usage

### Pagination

Methods returning collections have two variants:

```go
// Single page (default)
plans, err := svc.ListPlans(serviceTypeID)

// All pages (auto-paginates)
plans, err := svc.ListAllPlans(serviceTypeID)
```

### Error Handling

```go
import (
    "errors"
    "codeberg.org/jhot/go-sdk-base/apierror"
)

var apiErr *apierror.APIError
if errors.As(err, &apiErr) {
    if apiErr.IsNotFound()    { /* 404 */ }
    if apiErr.IsRateLimited() { /* 429 — check Retry-After header */ }
    if apiErr.IsServerError() { /* 5xx */ }
}
```

### API Version

This SDK uses Planning Center API version `2018-11-01`.

## Supported Resources

| Resource       | List | Get | Create | Update | Delete |
|----------------|------|-----|--------|--------|--------|
| Folders        | ✓    | ✓   | ✓      | ✓      | ✓      |
| Service Types  | ✓    | ✓   | ✓      | ✓      | ✓      |
| Plans          | ✓    | ✓   | ✓      | ✓      | ✓      |
| Items          | ✓    | ✓   | ✓      | ✓      | ✓      |
| Songs          | ✓    | ✓   | ✓      | ✓      | ✓      |
| Teams          | ✓    | ✓   | —      | —      | —      |
| People         | ✓    | ✓   | —      | —      | —      |

More resources and endpoints will be added over time. For full API semantics, see the [Planning Center API reference](https://api.planningcenteronline.com/docs/overview).

## Links

- [GoDoc](https://pkg.go.dev/codeberg.org/jhot/go-pco-sdk)
- [Planning Center API Docs](https://api.planningcenteronline.com/docs/overview)
- [Authentication Guide](https://api.planningcenteronline.com/docs/overview/authentication)
