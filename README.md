![Laravel Go beehiiv](banners/laravel-go-beehiiv.png)

# Laravel Go beehiiv

[![Release](https://img.shields.io/github/v/release/jeffersongoncalves/laravel-go-beehiiv?style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-beehiiv/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/jeffersongoncalves/laravel-go-beehiiv/tests.yml?branch=main&label=tests&style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-beehiiv/actions/workflows/tests.yml)
[![License](https://img.shields.io/github/license/jeffersongoncalves/laravel-go-beehiiv?style=flat-square)](LICENSE.md)

beehiiv API v2 client for [Laravel for Go](https://go.laravel.com): publications, subscriptions, posts, segments, automations and the referral program.

Go port of [jeffersongoncalves/laravel-beehiiv](https://github.com/jeffersongoncalves/laravel-beehiiv). A refused call is a `*beehiiv.APIError` (the body's `message` or first error `title`, the status and the whole body); a missing required argument or publication id is a `*beehiiv.ArgumentError` and sends nothing.

> Laravel for Go is in beta (0.x). This module follows it and may break with it until 1.0.

## Installation

```bash
go get github.com/jeffersongoncalves/laravel-go-beehiiv
```

```go
import "github.com/jeffersongoncalves/laravel-go-beehiiv"

laravel.Options{
	Packages: []laravel.Package{beehiiv.New()},
}
```

## Configuration

| Env | Default | Meaning |
|---|---|---|
| `BEEHIIV_API_URL` | `https://api.beehiiv.com/v2` | API base URL |
| `BEEHIIV_API_KEY` | | Sent as a bearer token |
| `BEEHIIV_PUBLICATION_ID` | | Publication the calls use |
| `BEEHIIV_DEFAULT_LIMIT` | `10` | Page size of list calls (a `limit` filter overrides it) |

## Usage

```go
b := beehiiv.From(r)

subs, err := b.Subscriptions().List(r, url.Values{"status": {"active"}, "expand[]": {"stats"}})
b.Subscriptions().Create(r, beehiiv.M{"email": "a@b.c", "send_welcome_email": true})
posts, err := b.Posts().List(r, nil)
b.Segments(r)
b.Automations(r)
b.ReferralProgram(r)

// Another publication
b.Publication("pub_2").Posts().Get(r, "post_9")

// Anything else
result, err := b.Get(r, "/publications", nil)
```

## Testing

```bash
go test ./...
```

## License

The MIT License (MIT). See [LICENSE](LICENSE.md).
