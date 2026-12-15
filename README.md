[![TrustCheck — Exposure intelligence](https://raw.githubusercontent.com/trustcheckdev/trustcheckdev/main/assets/hero.webp)](https://trustchecked.org/)

# TrustCheck for Go

Build a weekly digest of newly reported data breaches, track service uptime or display TrustCheck announcements in your dashboard. This client and CLI read public metadata from [TrustCheck](https://trustchecked.org/). No account or API key is required.

[Quick start](#quick-start) · [Client](#client) · [CLI](#cli) · [Example](./examples/weekly/main.go) · [Support](https://trustchecked.org/contact)

## Quick start

With Go 1.22+ installed, run these commands from a terminal.

```sh
git clone https://github.com/trustcheckdev/trustcheck-go.git
cd trustcheck-go
go build ./...
go run ./cmd/trustcheck stats
```

## Client

Find the ten most recently added catalog entries that list email addresses among the affected data classes.

```go
package main

import (
    "context"
    "fmt"
    "log"

    "github.com/trustcheckdev/trustcheck-go/pkg/trustcheck"
)

func main() {
    client := trustcheck.New()
    ctx := context.Background()
    catalog, err := client.Breaches(ctx, "Email addresses", 10)
    if err != nil {
        log.Fatal(err)
    }
    for _, entry := range catalog.Items {
        fmt.Println(entry.AddedDate, entry.Name)
    }
}
```

| Method | Result |
| --- | --- |
| `Health(ctx)` | Service name, version, status and uptime in seconds |
| `Stats(ctx)` | Catalog totals and counts added this week |
| `Announcements(ctx)` | Public announcements with titles, dates, tags and messages |
| `Breaches(ctx, query, limit)` | Catalog size and matching breach summaries (limit 10–120) |

The filter matches a catalog title, domain or data class. Use an empty string for all categories. The catalog size counts **all** entries before filtering. Each summary describes an incident. Individual account records are excluded.

The default timeout is ten seconds. Use `errors.As` with `*trustcheck.HTTPError` to check the HTTP status. Pass a context with a deadline to limit a single request or use `NewWithHTTP` to supply a custom `http.Client`.

## CLI

Run from the repository root. Each command writes JSON to standard output. Errors go to standard error and return a nonzero exit code.

```sh
go run ./cmd/trustcheck health
go run ./cmd/trustcheck stats
go run ./cmd/trustcheck announcements
go run ./cmd/trustcheck breaches "Email addresses" 10
```

## Development

Run the tests offline with `go test ./...`. For a live example, run `go run ./examples/weekly`.

---

**TrustCheck clients** · [Python](https://github.com/trustcheckdev/trustcheck-py) · [Go](https://github.com/trustcheckdev/trustcheck-go) · [TypeScript](https://github.com/trustcheckdev/trustcheck-js)
