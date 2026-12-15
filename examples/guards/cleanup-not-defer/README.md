# cleanup-not-defer

A go/analysis analyzer that reports a `defer` in a test setup helper,
which should register its teardown with `t.Cleanup`. Catalog row
`b-cleanup-not-defer`, build order 29, in `docs/guards/go-catalog.md`.

## Rule enforced

`languages/go.md`, rule **test-helper**, under "Unit tests and
coordinators": a setup helper "registers its teardown with
`t.Cleanup`, not `defer`". A deferred call runs when the helper
returns, so the test gets something already torn down.

## What it reports

In `_test.go` files, a top-level function that is not a `Test`,
`Benchmark`, `Fuzz` or `Example` function, takes a `*testing.T`,
`*testing.B` or `testing.TB`, and calls `Helper()` on it: every
`defer` in its own body (not inside a function literal, such as the
one passed to `t.Cleanup`), except a deferred `Unlock` or `RUnlock`.

## Protocol handoff

- **Rule ids:**
  - b-cleanup-not-defer: `languages/go.md` test-helper § Pattern
    mappings > Unit tests and coordinators.
- **Guard covers:**
  - b-cleanup-not-defer: a `defer` in the body of a test-file helper
    that takes a `*testing.T`, `*testing.B` or `testing.TB` and calls
    `Helper()` on it, except a deferred `Unlock` or `RUnlock`.
- **Protocol keeps:**
  - b-cleanup-not-defer: helpers that do not call `t.Helper()` or take
    no testing value (`func newDB() (*DB, func())`), which the guard
    does not judge; a `defer` that is right when the helper returns,
    such as closing a response body it read, taken by nolint.

## Commands

```sh
go test ./analyzer/...
go run ./cmd/cleanup-not-defer ./bad/...
go run ./cmd/cleanup-not-defer ./good/...
```

Output on `bad/` (verbatim; exit code 1 from `go run`, the analyzer
exits 3):

```
/home/ba/workspace/bjornstack/.claude/worktrees/agent-a483e042216e36fd9/examples/guards/cleanup-not-defer/bad/greeter_test.go:20:2: defer in test helper startServer runs when the helper returns, before the test uses what it set up: register teardown with t.Cleanup (test-helper)
exit status 3
```

Output on `good/`: nothing, exit code 0. In `good/` the code under
test is a client of a greeting service, and the helper stubs that
service with `httptest.NewServer` (languages/go.md test-http) and
registers its `Close` with `t.Cleanup`.

`go test ./analyzer/...` prints `ok  	example.com/guards/cleanup-not-defer/analyzer`.

## What the flagged code does

`go test ./bad/` fails: the helper's deferred `srv.Close()` has
already run when the test sends its request.

```
--- FAIL: TestGreeter_ServeHTTP (0.00s)
    greeter_test.go:28: 
        	Error Trace:	.../bad/greeter_test.go:28
        	Error:      	Received unexpected error:
        	            	Get "http://127.0.0.1:29429/?name=ada": dial tcp 127.0.0.1:29429: connect: connection refused
```

(path shortened; the port changes per run). `go test ./good/`, whose
helper registers `srv.Close` with `t.Cleanup`, passes.

## Known false positives and negatives

- False negative: a helper that does not call `t.Helper()` is not
  judged, so a helper that breaks both halves of test-helper passes
  this check.
- False negative: a helper that takes no testing value (a plain
  `func newDB() (*DB, func())`) is out of scope.
- False positive: a `defer` that is correct when the helper returns,
  other than `Unlock`/`RUnlock`, such as `defer resp.Body.Close()` in a
  helper that reads a response and returns its body, or a deferred
  `recover`. Those take `//nolint:cleanupnotdefer // <why>` once
  plugged into golangci-lint.

## Plugging into golangci-lint (module plugin system)

Same as the trial recorded on branch `guards/no-test-logic`
(`examples/guards/no-test-logic/README.md`): add `plugin/plugin.go`
calling `register.Plugin("cleanupnotdefer", New)`, list the module in
`.custom-gcl.yml`, enable `cleanupnotdefer` under
`linters.settings.custom`. Not run for this analyzer.

## Tried / didn't work

- The catalog row reports any `DeferStmt` in the helper and lists a
  deferred unlock as the known false positive. `Unlock` and `RUnlock`
  are skipped by name instead, since releasing a lock when the helper
  returns is the right thing; other correct defers stay reported.
- Defers inside function literals are not counted: the analysistest
  case `cleanedUp` defers inside the `t.Cleanup` callback, which runs
  at the right time.
