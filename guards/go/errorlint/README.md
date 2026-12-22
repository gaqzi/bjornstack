# errorlint

Kind: lint
Status: works
Summary: compare and assert errors with `errors.Is` and `errors.As`

errorlint reports error checks that break once the error is wrapped:
`==`, a type assertion, a type switch (catalog build order 6, row
a-errorlint in `guards/go/catalog.md`).

## Rule it enforces

- `languages/go.md`, heading "Go pitfalls", rule **err-compare**:
  compare errors with `errors.Is`/`errors.As`, never `==`, a type
  assertion or a type switch.
- `strategies/failure-identity.md`, step **compare-identity-not-text**.

Settings: `comparison: true`, `asserts: true`, `errorf: false`.
`errorf` stays off because go.md **err-wrap-verb** wants `%v` at the
edge of a unit, and errorf would demand `%w` everywhere.

## Protocol handoff

- **Rule ids:**
  - a-errorlint: `languages/go.md` err-compare § Go pitfalls;
    `strategies/failure-identity.md` compare-identity-not-text §
    Failure Identity.
- **Guard covers:**
  - a-errorlint: comparing an error with `==`, a type assertion on an
    error and a type switch on one.
- **Protocol keeps:**
  - a-errorlint: a sentinel a project's own function documents as
    returned unwrapped, taken by `//nolint:errorlint // <why>`.

<!-- generated:run -->
## Run

Catalog rows: [a-errorlint](../catalog.md#a-installable-today)

```sh
$ golangci-lint run --allow-parallel-runners ./bad/...
$ golangci-lint run --allow-parallel-runners ./good/...
```
<!-- /generated:run -->

<!-- generated:output-bad -->
## Output on bad/

```
$ golangci-lint run --allow-parallel-runners ./bad/...
bad/asserts.go:10:15: type assertion on error will fail on wrapped errors. Use errors.As to check for specific errors (errorlint)
	if pe, ok := lookup().(*fs.PathError); ok {
	             ^
bad/comparison.go:9:9: comparing with == will fail on wrapped errors. Use errors.Is to check for a specific error (errorlint)
	return lookup() == ErrNotFound
	       ^
bad/typeswitch.go:10:9: type switch on error will fail on wrapped errors. Use errors.As to check for specific errors (errorlint)
	switch lookup().(type) {
	       ^
3 issues:
* errorlint: 3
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

### bad/asserts.go

```go
// Rule: errorlint asserts (type assertion). Catalog a-errorlint (go.md
// err-compare:1215): use errors.As, never a type assertion on an error.

package bad

import "io/fs"

// Path misses a *fs.PathError once it is wrapped.
func Path() string {
	if pe, ok := lookup().(*fs.PathError); ok {
		return pe.Path
	}
	return ""
}
```

### bad/comparison.go

```go
// Rule: errorlint comparison. Catalog a-errorlint (go.md err-compare:1215;
// S: failure-identity.md compare-identity-not-text): compare with
// errors.Is, never ==.

package bad

// Missing misses ErrNotFound once it is wrapped.
func Missing() bool {
	return lookup() == ErrNotFound
}
```

### bad/errors.go

```go
// Shared declarations for the examples in this package.

package bad

import (
	"errors"
	"io/fs"
)

// ErrNotFound reports a missing record.
var ErrNotFound = errors.New("not found")

// lookup stands in for a call that returns a wrapped error.
func lookup() error { return &fs.PathError{Op: "open", Path: "x", Err: ErrNotFound} }
```

### bad/typeswitch.go

```go
// Rule: errorlint asserts (type switch). Catalog a-errorlint (go.md
// err-compare:1215): use errors.As, never a type switch on an error.

package bad

import "io/fs"

// Kind misses a *fs.PathError once it is wrapped.
func Kind() string {
	switch lookup().(type) {
	case *fs.PathError:
		return "path"
	default:
		return "other"
	}
}
```
<!-- /generated:code-bad -->

<!-- generated:code-good -->
## Code: good/

### good/compare.go

```go
// Rule: errorlint comparison and asserts. Catalog a-errorlint (go.md
// err-compare:1215).

// Package good compares and asserts errors the way errorlint wants.
package good

import (
	"errors"
	"io/fs"
)

// Missing matches ErrNotFound anywhere in the chain.
func Missing() bool {
	return errors.Is(lookup(), ErrNotFound)
}

// Path finds a *fs.PathError anywhere in the chain.
func Path() string {
	if pe, ok := errors.AsType[*fs.PathError](lookup()); ok {
		return pe.Path
	}
	return ""
}

// Kind classifies with errors.AsType instead of a type switch.
func Kind() string {
	if _, ok := errors.AsType[*fs.PathError](lookup()); ok {
		return "path"
	}
	return "other"
}
```

### good/errors.go

```go
// Shared declarations for the examples in this package.

package good

import (
	"errors"
	"io/fs"
)

// ErrNotFound reports a missing record.
var ErrNotFound = errors.New("not found")

// lookup stands in for a call that returns a wrapped error.
func lookup() error { return &fs.PathError{Op: "open", Path: "x", Err: ErrNotFound} }
```

### good/store/store.go

```go
// Package store reads settings from disk. It is the edge to the file
// system.
//
//bs:edge
package store

import (
	"fmt"
	"os"
)

// AtEdge formats with %v on purpose (go.md err-wrap-verb); errorf: false
// leaves it alone.
func AtEdge(path string) error {
	if _, err := os.ReadFile(path); err != nil {
		return fmt.Errorf("load: %v", err)
	}
	return nil
}
```
<!-- /generated:code-good -->

## Run notes

`errors.go` in each package holds the shared sentinel and a function
returning a wrapped error; it is not an example itself.

## Tried / didn't work

- With `errorf: true` the deliberate edge `fmt.Errorf("load: %v", err)`
  in `good/store/store.go` is reported as "non-wrapping format verb for
  fmt.Errorf. Use `%w` to format errors", which contradicts
  err-wrap-verb; that is why the setting is off.
- `err == io.EOF` is reported too, unless the error comes straight from
  an `io.Reader.Read`-style call errorlint knows about (it carries an
  allow-list of stdlib functions that return bare sentinels). A
  project's own "returns the sentinel unwrapped" contract is not known
  to it and takes `//nolint:errorlint // <why>`.
- `errors.AsType` (Go 1.26) in `good/` is accepted; errorlint does not
  ask for the older `errors.As(err, &target)` form.
