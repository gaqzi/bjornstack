# conv-err-attr

A go/analysis analyzer that reports an error a function both logs
under the `err` attribute and returns. Catalog row `c-log-once` (its
handle-once half), unlocked by convention `v-err-attr` ("Conventions
that unlock guards", rank 5), in `docs/guards/go-catalog.md`.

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

## Commands

```sh
go test ./analyzer/...
go run ./cmd/conv-err-attr ./bad/...
go run ./cmd/conv-err-attr ./good/...
```

Output on `bad/` (verbatim; exit code 1 from `go run`, the analyzer
exits 3):

```
/home/ba/workspace/bjornstack/.claude/worktrees/agent-a289fac3d0e5bbf15/examples/guards/conv-err-attr/bad/orders.go:24:10: err is logged under the err attribute at line 23 and also returned: handle it once, log it or return it (log-style)
/home/ba/workspace/bjornstack/.claude/worktrees/agent-a289fac3d0e5bbf15/examples/guards/conv-err-attr/bad/orders.go:38:9: err is logged under the err attribute at line 37 and also returned: handle it once, log it or return it (log-style)
exit status 3
```

Output on `good/`: nothing, exit code 0.

`go test ./analyzer/...` prints `ok  	example.com/guards/conv-err-attr/analyzer`.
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
