# t-scope

Kind: analyzer
Status: works
Summary: no parent `t` in a subtest, no `t.Context()` in cleanup

A go/analysis analyzer for a `*testing.T` used outside the scope it
belongs to: the parent's `t` inside a subtest, and `t.Context()` inside
cleanup. Catalog rows `b-parent-t-in-subtest` and
`b-t-context-in-cleanup`, build order 21, in
`guards/go/catalog.md`.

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

<!-- generated:run -->
## Run

Catalog rows: [b-parent-t-in-subtest](../catalog.md#b-implementable-ourselves), [b-t-context-in-cleanup](../catalog.md#b-implementable-ourselves)

```sh
$ go test ./analyzer/...
$ go build -o bin/t-scope ./cmd/t-scope
$ bin/t-scope ./bad/...
$ bin/t-scope ./good/...
```
<!-- /generated:run -->

<!-- generated:output-bad -->
## Output on bad/

```
$ bin/t-scope ./bad/...
./bad/store_test.go:20:20: ctx comes from t.Context(), which is cancelled before cleanup runs: use context.WithoutCancel(ctx) (t-context-cleanup)
./bad/store_test.go:26:3: is.NoError inside t.Run uses assertions built from the parent's t: a failure is reported against the parent (testify-traps)
(exit status 3)
```
<!-- /generated:output-bad -->

<!-- generated:output-good -->
## Output on good/

```
$ go test ./analyzer/...
ok  	github.com/gaqzi/bjornstack/guards/go/t-scope/analyzer
(exit status 0)
```

```
$ bin/t-scope ./good/...
(exit status 0)
```
<!-- /generated:output-good -->

<!-- generated:code-bad -->
## Code: bad/

### bad/store.go

```go
// Package bad holds a store whose test breaks languages/go.md
// testify-traps and t-context-cleanup (catalog rows
// b-parent-t-in-subtest and b-t-context-in-cleanup,
// guards/go/catalog.md).
package bad

import (
	"context"
	"sync"
)

// Store holds names in memory.
type Store struct {
	mu    sync.Mutex
	names map[string]bool
}

// NewStore returns an empty store.
func NewStore() *Store {
	return &Store{names: map[string]bool{}}
}

// Add stores name. It fails if ctx is done.
func (s *Store) Add(ctx context.Context, name string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.names[name] = true
	return nil
}

// Remove deletes name. It fails if ctx is done.
func (s *Store) Remove(ctx context.Context, name string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.names, name)
	return nil
}
```

### bad/store_test.go

```go
package bad_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/guards/go/t-scope/bad"
)

// The subtest asserts through is, built from the parent's t, so its
// failure would be reported against TestStore_Add while the subtest
// prints PASS. The cleanup removes the name with the test's ctx, which
// is cancelled by then, so Remove always fails and the error is lost.
func TestStore_Add(t *testing.T) {
	is := require.New(t)
	ctx := t.Context()
	store := bad.NewStore()
	t.Cleanup(func() {
		_ = store.Remove(ctx, "ada")
	})

	t.Run("a new name is stored", func(t *testing.T) {
		err := store.Add(t.Context(), "ada")

		is.NoError(err, "expected the name to be stored")
	})
}
```
<!-- /generated:code-bad -->

<!-- generated:code-good -->
## Code: good/

### good/store.go

```go
// Package good holds a store whose test keeps languages/go.md
// testify-traps and t-context-cleanup (catalog rows
// b-parent-t-in-subtest and b-t-context-in-cleanup,
// guards/go/catalog.md).
package good

import (
	"context"
	"sync"
)

// Store holds names in memory.
type Store struct {
	mu    sync.Mutex
	names map[string]bool
}

// NewStore returns an empty store.
func NewStore() *Store {
	return &Store{names: map[string]bool{}}
}

// Add stores name. It fails if ctx is done.
func (s *Store) Add(ctx context.Context, name string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.names[name] = true
	return nil
}

// Remove deletes name. It fails if ctx is done.
func (s *Store) Remove(ctx context.Context, name string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.names, name)
	return nil
}
```

### good/store_test.go

```go
package good_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/guards/go/t-scope/good"
)

// The subtest asserts with its own t, and the cleanup detaches its ctx
// from the test's with context.WithoutCancel, so Remove still runs.
func TestStore_Add(t *testing.T) {
	ctx := t.Context()
	store := good.NewStore()
	t.Cleanup(func() {
		require.NoError(t, store.Remove(context.WithoutCancel(ctx), "ada"), "expected cleanup to remove the name")
	})

	t.Run("a new name is stored", func(t *testing.T) {
		err := store.Add(t.Context(), "ada")

		require.NoError(t, err, "expected the name to be stored")
	})
}
```
<!-- /generated:code-good -->

## Run notes

`go test ./analyzer/...` prints `ok  	github.com/gaqzi/bjornstack/guards/go/t-scope/analyzer`.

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
FAIL	github.com/gaqzi/bjornstack/guards/go/t-scope/bad	0.006s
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
(`guards/go/no-test-logic/README.md`), which built a custom
golangci-lint v2.16.0 with `golangci-lint custom` and ran it. For this
analyzer: add `plugin/plugin.go` to this module calling
`register.Plugin("tscope", New)` with `BuildAnalyzers` returning
`analyzer.Analyzer` and `GetLoadMode` returning
`register.LoadModeTypesInfo`; list
`github.com/gaqzi/bjornstack/guards/go/t-scope/plugin` in `.custom-gcl.yml`; enable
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
