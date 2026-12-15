# conv-ctx-value-packages

The guard that convention **v-ctx-value-packages** unlocks: rank 12
under "Conventions that unlock guards" in `docs/guards/go-catalog.md`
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
does not contain a directory named `logctx`, `trace` or `auth`. That
list is the one exclusion rule in `.golangci.yml`; a project replaces
it with its own packages.

| File | Row | Shows |
|---|---|---|
| `bad/order/order.go` | c-ctx-scope-data | a business id stored in ctx by an unlisted package |
| `bad/session/session.go` | c-ctx-scope-data | `import stdctx "context"` does not hide the call |
| `good/logctx/logctx.go` | - | the listed package that owns the logger value |
| `good/order/order.go` | - | passes the customer id as an argument, uses `logctx` |

## Protocol handoff

- **Convention:** Call `context.WithValue` only in the packages that
  own a ctx value, listed once in `.golangci.yml`; everything else
  passes data as arguments and reaches ctx values through those
  packages' exported setters and getters.

  ```go
  // in logctx, trace and auth only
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

## Commands

From this directory (`--allow-parallel-runners` only because other
lint runs shared the machine; it changes no result):

```sh
golangci-lint run ./bad/...
golangci-lint run ./good/...
```

Output on `bad/` (verbatim, golangci-lint 2.16.0, exit 1):

```
bad/order/order.go:13:9: use of `context.WithValue` forbidden because "only a package listed in .golangci.yml puts a value in ctx; pass data as an argument (go.md ctx-scope)" (forbidigo)
	return context.WithValue(ctx, customerKey{}, id)
	       ^
bad/session/session.go:14:9: use of `stdctx.WithValue` forbidden because "only a package listed in .golangci.yml puts a value in ctx; pass data as an argument (go.md ctx-scope)" (forbidigo)
	return stdctx.WithValue(ctx, cartKey{}, cart)
	       ^
2 issues:
* forbidigo: 2
```

Output on `good/`: `0 issues.`, exit 0.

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
