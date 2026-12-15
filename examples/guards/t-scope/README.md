# t-scope

A go/analysis analyzer for a `*testing.T` used outside the scope it
belongs to: the parent's `t` inside a subtest, and `t.Context()` inside
cleanup. Catalog rows `b-parent-t-in-subtest` and
`b-t-context-in-cleanup`, build order 21, in
`docs/guards/go-catalog.md`.

## Rules enforced

Both in `languages/go.md`, under "Go pitfalls":

- **testify-traps**: inside `t.Run`, assert with the subtest's `t`; an
  `assert.New` or `require.New` built from the parent's `t` reports a
  subtest's failure against the parent, and the failing subtest prints
  PASS.
- **t-context-cleanup**: `t.Context()` is cancelled before the test's
  `t.Cleanup` functions run; cleanup that needs a context uses
  `context.WithoutCancel(ctx)`.

## What it reports

Inside the func literal passed to `Run` on a `testing` type:

- a testify `require.*` or `assert.*` call whose first argument is a
  `*testing.T` variable declared outside the callback;
- a method call on a `require.Assertions` or `assert.Assertions` value
  declared outside the callback (`is := require.New(t)` above
  `t.Run`);
- `Error`, `Errorf`, `Fatal`, `Fatalf`, `Fail` or `FailNow` on a
  `*testing.T` declared outside the callback.

Each nested `t.Run` is checked against what is declared outside it, so
the middle subtest's `t` used in an inner subtest is reported too.

Inside the func literal passed to `Cleanup` on a `testing` type:

- a call to `Context()` on a `testing` type;
- a variable assigned with `ctx := t.Context()` anywhere in the file;

unless it sits inside `context.WithoutCancel(...)`.

## Protocol handoff

- **Rule ids:**
  - b-parent-t-in-subtest: `languages/go.md` testify-traps § Go
    pitfalls.
  - b-t-context-in-cleanup: `languages/go.md` t-context-cleanup § Go
    pitfalls.
- **Guard covers:**
  - b-parent-t-in-subtest: inside a `t.Run` callback, testify calls,
    `assert.New`/`require.New` values and `t.Error`/`Fatal`/`Fail`
    calls on a `t` declared outside it, at every nesting level.
  - b-t-context-in-cleanup: inside a `t.Cleanup` func literal,
    `t.Context()` or a variable assigned straight from it, unless
    wrapped in `context.WithoutCancel`.
- **Protocol keeps:**
  - b-parent-t-in-subtest: a parent `t` passed through a helper; a
    callback that fails the whole test on purpose, by nolint.
  - b-t-context-in-cleanup: a ctx derived from `t.Context()` and passed
    on; a cleanup registered as a named function.

## Commands

```sh
go test ./analyzer/...
go run ./cmd/t-scope ./bad/...
go run ./cmd/t-scope ./good/...
```

Output on `bad/` (verbatim; exit code 1 from `go run`, the analyzer
exits 3):

```
/home/ba/workspace/bjornstack/.claude/worktrees/agent-ac354aefa6cb61250/examples/guards/t-scope/bad/store_test.go:20:20: ctx comes from t.Context(), which is cancelled before cleanup runs: use context.WithoutCancel(ctx) (t-context-cleanup)
/home/ba/workspace/bjornstack/.claude/worktrees/agent-ac354aefa6cb61250/examples/guards/t-scope/bad/store_test.go:26:3: is.NoError inside t.Run uses assertions built from the parent's t: a failure is reported against the parent (testify-traps)
exit status 3
```

Output on `good/`: nothing, exit code 0.

`go test ./analyzer/...` prints `ok  	example.com/guards/t-scope/analyzer`.

### Both traps at run time

To check the rules' claims, a scratch copy of `bad/` got a test whose
subtest fails through `is := assert.New(t)` built from the parent, and
whose cleanup logs the result of `store.Remove(ctx, ...)` with `ctx :=
t.Context()`. `go test -run TestDemo -v ./bad/` printed (verbatim but
for the scratch directory removed from the trace path):

```
=== RUN   TestDemo
=== RUN   TestDemo/fails
=== NAME  TestDemo
    demo_test.go:22: 
        	Error Trace:	bad/demo_test.go:22
        	Error:      	Not equal: 
        	            	expected: 1
        	            	actual  : 2
        	Test:       	TestDemo
    demo_test.go:17: cleanup Remove: context canceled
--- FAIL: TestDemo (0.00s)
    --- PASS: TestDemo/fails (0.00s)
FAIL
FAIL	example.com/guards/t-scope/bad	0.006s
FAIL
```

The failing subtest prints PASS and the cleanup's call fails with
`context canceled`, as the rules say. With `require.New(t)` instead,
Go 1.27 catches it at run time: the subtest prints FAIL with
`test executed panic(nil) or runtime.Goexit: subtest may have called
FailNow on a parent test`, so the silent case is the `assert` and
`t.Error` form.

## Known false positives and negatives

- False negative: a parent `t` passed through a helper
  (`check(t, got)` where `check` calls `require` on it) is not seen;
  only direct uses inside the callback are.
- False negative: a `ctx` taken from `t.Context()` and passed on
  (`ctx2, cancel := context.WithTimeout(ctx, ...)`) and then used in
  cleanup is not traced; only the variable assigned straight from
  `t.Context()` is.
- False negative: a cleanup registered as a named function
  (`t.Cleanup(store.Close)` where `Close` builds `t.Context()`
  somewhere) is not followed.
- False positive: a callback that captures the parent's `t` on
  purpose, to fail the whole test, is reported; that use needs
  `//nolint:tscope // <why>`.
- The `require.New(t)` form is caught at run time by Go itself (see
  above), so the analyzer's value is mostly the `assert` and `t.Error`
  forms, and reporting earlier.

## Plugging into golangci-lint (module plugin system)

Same as the trial recorded on branch `guards/no-test-logic`
(`examples/guards/no-test-logic/README.md`), which built a custom
golangci-lint v2.16.0 with `golangci-lint custom` and ran it. For this
analyzer: add `plugin/plugin.go` to this module calling
`register.Plugin("tscope", New)` with `BuildAnalyzers` returning
`analyzer.Analyzer` and `GetLoadMode` returning
`register.LoadModeTypesInfo`; list
`example.com/guards/t-scope/plugin` in `.custom-gcl.yml`; enable
`tscope` under `linters.settings.custom` with `type: module`. Not run
for this analyzer.

## Tried / didn't work

- The catalog row for `b-t-context-in-cleanup` notes that a ctx
  captured before the cleanup is not seen. That is the common form
  (`ctx := t.Context()` at the top of the test), so the analyzer
  tracks variables assigned straight from `t.Context()` and reports
  their use in cleanup, and accepts them inside
  `context.WithoutCancel`, the fix go.md names.
- One analyzer for both rows: both are "a test's `t` used where it no
  longer applies", and share the walk over `Run` and `Cleanup` calls.
- The analyzer's `Name` is `tscope`: go/analysis needs a Go
  identifier.
