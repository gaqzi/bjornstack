# conv-ctx-value-packages

Kind: lint
Status: works
Summary: only listed packages call `context.WithValue`

The guard that convention **v-ctx-value-packages** unlocks: rank 12
under "Conventions that unlock guards" in `guards/go/catalog.md`
(branch `guards/catalog-conventions`), catalog row `c-ctx-scope-data`.
Result: **works**. Mechanism: forbidigo, as the catalog names, reusing
the setup of `guards/forbidigo`.

## The convention

`context.WithValue` is called only in the packages that own a ctx
value, listed once in `.golangci.yml`. Everything else passes data as
arguments and reaches ctx values through those packages' exported
setters and getters.

## Rule enforced

- `languages/go.md`, rule **ctx-scope**, under `### Context`: "ctx
  carries cancellation and the per-goroutine settings the whole program
  needs, such as the logger and the trace ID. It does not carry data
  because it is easy to reach".

## What it reports

Any use of `context.WithValue` (a call, or the function as a value),
resolved by type so an aliased import is caught, in a file whose path
does not contain a directory named `logctx`, `trace`, `auth` or
`flags`. That list is the one exclusion rule in `.golangci.yml`, and it
ships with the guards.

| File | Row | Shows |
|---|---|---|
| `bad/order/order.go` | c-ctx-scope-data | a business id stored in ctx by an unlisted package |
| `bad/session/session.go` | c-ctx-scope-data | `import stdctx "context"` does not hide the call |
| `good/flags/flags.go` | - | the listed package that owns the rollout flags value |
| `good/logctx/logctx.go` | - | the listed package that owns the logger value |
| `good/order/order.go` | - | passes the customer id as an argument, uses `logctx` |

## Protocol handoff

- **Convention:** Call `context.WithValue` only in the packages that
  own a ctx value, listed once in `.golangci.yml`; everything else
  passes data as arguments and reaches ctx values through those
  packages' exported setters and getters.

  ```go
  // in logctx, trace, auth and flags only
  func With(ctx context.Context, l *slog.Logger) context.Context {
  	return context.WithValue(ctx, loggerKey{}, l)
  }
  ```

- **Rule ids:**
  - c-ctx-scope-data: `languages/go.md` ctx-scope § Pattern mappings >
    Context.
- **Guard covers:**
  - c-ctx-scope-data: any use of `context.WithValue`, resolved by type,
    outside the listed packages' paths.
- **Protocol keeps:**
  - c-ctx-scope-data: adding a package to the list (whether its value
    is a setting the whole program needs); a listed package that
    exports a generic `Put` for any value; a type implementing
    `context.Context` with its own `Value`; packages below a listed
    directory, which the path exclusion lets through unless anchored.

<!-- generated:run -->
## Run

Catalog rows: [c-ctx-scope-data](../catalog.md#c-not-mechanically-checkable)

```sh
$ golangci-lint run --allow-parallel-runners ./bad/...
$ golangci-lint run --allow-parallel-runners ./good/...
```
<!-- /generated:run -->

<!-- generated:output-bad -->
## Output on bad/

```
$ golangci-lint run --allow-parallel-runners ./bad/...
bad/order/order.go:13:9: use of `context.WithValue` forbidden because "only a package listed in .golangci.yml puts a value in ctx; pass data as an argument (go.md ctx-scope)" (forbidigo)
	return context.WithValue(ctx, customerKey{}, id)
	       ^
bad/session/session.go:14:9: use of `stdctx.WithValue` forbidden because "only a package listed in .golangci.yml puts a value in ctx; pass data as an argument (go.md ctx-scope)" (forbidigo)
	return stdctx.WithValue(ctx, cartKey{}, cart)
	       ^
2 issues:
* forbidigo: 2
(exit status 1)
```
<!-- /generated:output-bad -->

<!-- generated:output-good -->
## Output on good/

```
$ golangci-lint run --allow-parallel-runners ./good/...
0 issues.
(exit status 0)
```
<!-- /generated:output-good -->

<!-- generated:code-bad -->
## Code: bad/

### bad/order/order.go

```go
// Breaks c-ctx-scope-data (guards/go/catalog.md, v-ctx-value-packages):
// order is not a listed package, and it carries business data in ctx.
// Source: go.md ctx-scope.

package order

import "context"

type customerKey struct{}

// WithCustomer stashes the customer id for code further down.
func WithCustomer(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, customerKey{}, id)
}

// Customer reads the id back.
func Customer(ctx context.Context) string {
	id, _ := ctx.Value(customerKey{}).(string)
	return id
}
```

### bad/session/session.go

```go
// Breaks c-ctx-scope-data (guards/go/catalog.md, v-ctx-value-packages):
// an aliased import of context does not hide the call, since forbidigo
// matches the resolved package (analyze-types).
// Source: go.md ctx-scope.

package session

import stdctx "context"

type cartKey struct{}

// WithCart carries the cart in ctx instead of passing it.
func WithCart(ctx stdctx.Context, cart []string) stdctx.Context {
	return stdctx.WithValue(ctx, cartKey{}, cart)
}
```
<!-- /generated:code-bad -->

<!-- generated:code-good -->
## Code: good/

### good/flags/flags.go

```go
// Package flags owns the rollout flags ctx value; it is on the list in
// .golangci.yml, so its context.WithValue passes (v-ctx-value-packages).
package flags

import "context"

// Flag names a rollout flag.
type Flag string

type key struct{}

// With returns a ctx with the given flags on; every other flag is off.
func With(ctx context.Context, on ...Flag) context.Context {
	set := map[Flag]bool{}
	for _, f := range on {
		set[f] = true
	}
	return context.WithValue(ctx, key{}, set)
}

// On reports whether f is on in ctx.
func On(ctx context.Context, f Flag) bool {
	set, _ := ctx.Value(key{}).(map[Flag]bool)
	return set[f]
}
```

### good/logctx/logctx.go

```go
// Package logctx owns the logger ctx value; it is on the list in
// .golangci.yml, so its context.WithValue passes (v-ctx-value-packages).
package logctx

import (
	"context"
	"log/slog"
)

type loggerKey struct{}

// With returns a ctx that carries l.
func With(ctx context.Context, l *slog.Logger) context.Context {
	return context.WithValue(ctx, loggerKey{}, l)
}

// From returns the logger in ctx, or a discarding one.
func From(ctx context.Context) *slog.Logger {
	if l, ok := ctx.Value(loggerKey{}).(*slog.Logger); ok {
		return l
	}
	return slog.New(slog.DiscardHandler)
}
```

### good/order/order.go

```go
// Package order passes the customer id as an argument and reaches ctx
// only through logctx (v-ctx-value-packages).
package order

import (
	"context"
	"log/slog"

	"github.com/gaqzi/bjornstack/guards/go/conv-ctx-value-packages/good/logctx"
)

// Place places an order for the customer.
func Place(ctx context.Context, customerID string, items []string) error {
	ctx = logctx.With(ctx, logctx.From(ctx).With(slog.String("customer", customerID)))
	logctx.From(ctx).InfoContext(ctx, "placing order", slog.Int("items", len(items)))
	return ctx.Err()
}
```
<!-- /generated:code-good -->

## How long the list gets

Measured on the Go 1.27.5 standard library (non-test, non-testdata
files): nine packages call `context.WithValue`: `context`, `net`,
`net/http`, `net/http/fcgi`, `net/http/httptrace`, `runtime/pprof`,
`runtime/trace`, `cmd/go/internal/cfg`, `cmd/go/internal/trace`. Each
owns its value (server, trace hooks, pprof labels), so a list of that
size is what a large codebase would keep.

## Known false positives and negatives

- False negative: the exclusion is by path, so any package below a
  listed directory passes too. Checked in a scratch copy:
  `internal/auth/session/s.go` calling `context.WithValue` was not
  reported. Anchor the regex (`^internal/auth/[^/]+\.go$`) when that
  matters.
- False negative: a listed package that exports a generic
  `Put(ctx, key, val any)` turns the list into a formality; review
  sees that change.
- False negative: a type implementing `context.Context` with its own
  `Value` method stores data without calling `WithValue`.
- False positive: none seen. A use as a value
  (`var put = context.WithValue`) is reported, which is right: it is
  the same call made later (checked in the scratch copy).

## Tried / didn't work

- The first `golangci-lint run` failed with "parallel golangci-lint is
  running" (exit 3) while other workers linted; `--allow-parallel-runners`
  fixed it.
