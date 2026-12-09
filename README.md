![Laravel Go Umami](banners/laravel-go-umami.png)

# Laravel Go Umami

[![Release](https://img.shields.io/github/v/release/jeffersongoncalves/laravel-go-umami?style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-umami/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/jeffersongoncalves/laravel-go-umami/tests.yml?branch=main&label=tests&style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-umami/actions/workflows/tests.yml)
[![License](https://img.shields.io/github/license/jeffersongoncalves/laravel-go-umami?style=flat-square)](LICENSE.md)

[Umami Analytics script](https://umami.is) for [Laravel for Go](https://go.laravel.com), with its settings stored in the database: change them without a deploy.

Go port of [jeffersongoncalves/laravel-umami](https://github.com/jeffersongoncalves/laravel-umami). The settings live in the same `settings` rows (group `umami`), through [laravel-go-settings](https://github.com/jeffersongoncalves/laravel-go-settings), so a PHP app and a Go app can share them.

> Laravel for Go is in beta (0.x). This module follows it and may break with it until 1.0.

## Installation

```bash
go get github.com/jeffersongoncalves/laravel-go-umami
```

Register the settings package (it creates the `settings` table):

```go
import (
	settings "github.com/jeffersongoncalves/laravel-go-settings"
	umami "github.com/jeffersongoncalves/laravel-go-umami"
)

laravel.Options{
	Packages: []laravel.Package{settings.New()},
}
```

## Usage

```go
s := umami.Settings{}.Defaults()
s.WebsiteID = new("94db1cb1-74f4-4a40-ad6c-962362670409")
err := settings.Save(r, s)

// in your layout's <head>; "" without a website ID
head, err := umami.Render(r)
```

`Render` returns a `template.HTML` and adds the request's CSP nonce (`vite.CSPNonce`, set by [laravel-go-security-headers](https://github.com/jeffersongoncalves/laravel-go-security-headers)). `umami.Script(settings, nonce)` renders from given settings (`nonce` `""` for none).

## Settings

`Settings`, json names = row names:

| Setting | Default | Meaning |
|---|---|---|
| `website_id` | `nil` | Website ID. Empty renders nothing. |
| `host_analytics` | `https://cloud.umami.is` | Where `script.js` is served from. |
| `host_url` | `nil` | `data-host-url`: where events are sent. |
| `auto_track` | `true` | `data-auto-track`. |
| `domains` | `nil` | `data-domains`: only track on these. |
| `tag` | `nil` | `data-tag`. |
| `exclude_search` | `false` | `data-exclude-search`. |
| `exclude_hash` | `false` | `data-exclude-hash`. |

Missing rows read as the defaults above (the PHP settings migration's values).

## Errors

The PHP package renders nothing when the settings can't be read; `Render` returns the `error` instead.

## Testing

```bash
go test ./...
```

## License

The MIT License (MIT). See [LICENSE](LICENSE.md).
