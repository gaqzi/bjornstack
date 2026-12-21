# conv-err-attr

Kind: analyzer
Status: works
Summary: an error logged under `err` is not also returned

A go/analysis analyzer that reports an error a function both logs
under the `err` attribute and returns. Catalog row `c-log-once` (its
handle-once half), unlocked by convention `v-err-attr` ("Conventions
that unlock guards", rank 5), in `guards/go/catalog.md`.

## Convention

`languages/go.md`, rule **log-style**, under "Go style": "an error
goes under an `err` attribute". The convention is already in go.md;
no other guard branch checks it. It makes the logged error findable
by key.

## Rule enforced

`languages/go.md`, rule **log-style**, under "Go style": "Handle an
error once: the unit that handles it logs it, and a unit that returns
it does not also log it."

## What it reports

In every function body (a func literal counts as its own function):
a `return` whose result is an error variable, or a `fmt.Errorf` with
`%w` in a constant format and that variable among its arguments, when
the same function passed that variable to a `log/slog` logging call
(`slog.Error`, `Warn`, `Info`, `Debug`, `Log`, `LogAttrs`, their
`...Context` forms, or the same methods on `*slog.Logger`) under the
key `"err"`, either as a `"err", err` pair or as
`slog.Any("err", err)`.

## Protocol handoff

- **Convention:** Log an error under the `err` attribute, and either
  log it or return it, never both in one function.

  ```go
  if err := s.save(ctx, o); err != nil {
  	return fmt.Errorf("save order: %w", err) // the caller logs it
  }
  ```

- **Rule ids:**
  - c-log-once: `languages/go.md` log-style § Go style.
- **Guard covers:**
  - c-log-once: the handle-once half, within one function: an error
    passed to a `log/slog` call under `"err"` and also returned, or
    wrapped with `%w` and returned.
- **Protocol keeps:**
  - c-log-once: the middleware half (a server logs each request through
    middleware); logging and returning across functions, or in a func
    literal and its outer function; an error logged under another key,
    through `logger.With` or a wrapper around slog; one returned
    through `%v`, `errors.Join` or an error type holding it.

<!-- generated:run -->
## Run

Catalog rows: [c-log-once](../catalog.md#c-not-mechanically-checkable)

```sh
$ go test ./analyzer/...
$ go build -o bin/conv-err-attr ./cmd/conv-err-attr
$ bin/conv-err-attr ./bad/...
$ bin/conv-err-attr ./good/...
```
<!-- /generated:run -->

<!-- generated:output-bad -->
## Output on bad/

```
$ bin/conv-err-attr ./bad/...
./bad/orders.go:24:10: err is logged under the err attribute at line 23 and also returned: handle it once, log it or return it (log-style)
./bad/orders.go:38:9: err is logged under the err attribute at line 37 and also returned: handle it once, log it or return it (log-style)
(exit status 3)
```
<!-- /generated:output-bad -->

<!-- generated:output-good -->
## Output on good/

```
$ go test ./analyzer/...
ok  	github.com/gaqzi/bjornstack/guards/go/conv-err-attr/analyzer
(exit status 0)
```

```
$ bin/conv-err-attr ./good/...
(exit status 0)
```
<!-- /generated:output-good -->

<!-- generated:code-bad -->
## Code: bad/

### bad/orders.go

```go
// Package bad saves orders and logs the failure twice.
package bad

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
)

// Store saves an order.
type Store interface {
	Save(ctx context.Context, id string) error
}

// Place saves the order and returns the store's failure, wrapped.
//
// Flagged: log-style ("a unit that returns it does not also log it"),
// catalog row c-log-once (convention v-err-attr). The caller logs the
// returned error again, so one failure shows up twice.
func Place(ctx context.Context, log *slog.Logger, s Store, id string) error {
	if err := s.Save(ctx, id); err != nil {
		log.ErrorContext(ctx, "save order", "order_id", id, "err", err)
		return fmt.Errorf("place order %s: %w", id, err)
	}
	return nil
}

// Cancel returns the store's failure as it is.
//
// Flagged: log-style, catalog row c-log-once.
func Cancel(ctx context.Context, s Store, id string) error {
	err := s.Save(ctx, id)
	if errors.Is(err, context.Canceled) {
		return nil
	}
	slog.Warn("cancel order", slog.String("order_id", id), slog.Any("err", err))
	return err
}
```
<!-- /generated:code-bad -->

<!-- generated:code-good -->
## Code: good/

### good/orders.go

```go
// Package good saves orders and handles each failure once.
package good

import (
	"context"
	"fmt"
	"log/slog"
)

// Store saves an order.
type Store interface {
	Save(ctx context.Context, id string) error
}

// Place saves the order and returns the store's failure, wrapped; the
// caller decides whether to log it.
func Place(ctx context.Context, s Store, id string) error {
	if err := s.Save(ctx, id); err != nil {
		return fmt.Errorf("place order %s: %w", id, err)
	}
	return nil
}

// Handle places the order and handles its failure by logging it,
// returning nothing.
func Handle(ctx context.Context, log *slog.Logger, s Store, id string) {
	if err := Place(ctx, s, id); err != nil {
		log.ErrorContext(ctx, "place order", "order_id", id, "err", err)
	}
}
```
<!-- /generated:code-good -->

## Run notes

`go test ./analyzer/...` prints `ok  	github.com/gaqzi/bjornstack/guards/go/conv-err-attr/analyzer`.
Renaming the `slog.Any` match in `analyzer/analyzer.go` made it fail
with "no diagnostic was reported matching", so the test pins it.

## Known false positives and negatives

- False negative: an error logged under another key (`"error"`,
  `"cause"`) is not seen. That is the convention's point: log-style
  names `err`, and a second guard could fail any other key.
- False negative: only the variable itself and a `%w` wrap count.
  `fmt.Errorf("...: %v", err)`, `errors.Join(err, ...)`, an error type
  that holds `err`, and a log through `logger.With("err", err)` or a
  wrapper around slog pass.
- False negative: logging in one function and returning from its
  caller is not seen; only one function body at a time is judged. A
  func literal that logs while the outer function returns the same
  variable passes.
- False positive: a function that logs at Debug for tracing and still
  returns the error is reported; the rule allows no such exception,
  so the fix is to drop the log or add a `//nolint:errattr // <why>`.
- The middleware half of c-log-once (a server logs each request
  through middleware) stays judgment.

## Tried / didn't work

Nothing failed on the way: the analyzer passed its tests and flagged
`bad/` on the first run. Two choices, not trials:

- The callee must be in `log/slog`, with no receiver or a
  `*log/slog.Logger` one, so a project's own logger wrapper is a false
  negative rather than a match on a method name.
- The analyzer's `Name` cannot hold a dash (go/analysis wants an
  identifier), so it is `errattr`, which is also the `//nolint` id.
