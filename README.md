![Laravel Go Klaviyo](banners/laravel-go-klaviyo.png)

# Laravel Go Klaviyo

[![Release](https://img.shields.io/github/v/release/jeffersongoncalves/laravel-go-klaviyo?style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-klaviyo/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/jeffersongoncalves/laravel-go-klaviyo/tests.yml?branch=main&label=tests&style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-klaviyo/actions/workflows/tests.yml)
[![License](https://img.shields.io/github/license/jeffersongoncalves/laravel-go-klaviyo?style=flat-square)](LICENSE.md)

[Klaviyo](https://developers.klaviyo.com/en/reference/api_overview) API client for [Laravel for Go](https://go.laravel.com): profiles, lists and list membership, events, campaigns, flows, metrics, segments and templates (JSON:API, revisioned).

Go port of [jeffersongoncalves/laravel-klaviyo](https://github.com/jeffersongoncalves/laravel-klaviyo).

> Laravel for Go is in beta (0.x). This module follows it and may break with it until 1.0.

## Installation

```bash
go get github.com/jeffersongoncalves/laravel-go-klaviyo
```

```go
import klaviyo "github.com/jeffersongoncalves/laravel-go-klaviyo"

laravel.Options{
	Packages: []laravel.Package{klaviyo.New()},
}
```

| Env | Default | |
|---|---|---|
| `KLAVIYO_API_KEY` | | Private API key |
| `KLAVIYO_API_REVISION` | `2024-10-15` | `revision` header |
| `KLAVIYO_BASE_URL` | `https://a.klaviyo.com/api` | |

## Usage

```go
k := klaviyo.From(ctx)

k.Profiles().List(ctx, url.Values{"filter": {`equals(email,"ann@acme.com")`}})
k.Lists().Get(ctx, "L1") // also Events, Campaigns, Flows, Metrics, Segments, Templates

k.CreateProfile(ctx, map[string]any{"email": "ann@acme.com", "first_name": "Ann"})
k.UpdateProfile(ctx, "P1", map[string]any{"last_name": "Lee"})
k.CreateList(ctx, "Newsletter")
k.AddProfilesToList(ctx, "L1", "P1", "P2")
k.RemoveProfilesFromList(ctx, "L1", "P2")
k.DeleteList(ctx, "L1")

revenue := 99.9
k.CreateEvent(ctx, "Placed Order", "ann@acme.com", map[string]any{"order_id": "42"}, &revenue)
k.UpdateFlow(ctx, "F1", "live") // draft, manual or live

k.Request(ctx, "GET", "/accounts/", nil, nil) // any other endpoint
```

Results are the decoded JSON:API documents (`map[string]any`). Errors come back as `error`: `*APIError` with `Klaviyo API error (<status>): <detail>`, the status and the body, or the HTTP error. `klaviyo.WithConfig(cfg)` builds a client without the env.

## Testing

```bash
go test ./...
```

## License

The MIT License (MIT). See [LICENSE](LICENSE.md).
