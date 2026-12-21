# one-line-enables

Kind: lint
Status: works
Summary: errname, nilerr, errcheck `check-blank`, musttag, embeddedstructfieldcheck, sloglint `static-msg`

Six linters that each need one line or one setting: errname, nilerr,
errcheck with `check-blank`, musttag, embeddedstructfieldcheck with
`forbid-mutex`, sloglint with `static-msg` (catalog build order 11, rows
a-errname, a-nilerr, a-errcheck, a-wire-tags, a-no-mutex-embed,
a-slog-static-msg in `guards/go/catalog.md`). nolintlint is on so
the `_ =` escape hatch must name errcheck and a reason.

## Rules it enforces

| bad/ file | linter | Rule (path, heading, id) |
|---|---|---|
| `errname.go` | errname | `languages/go.md`, "Errors", **err-identity** |
| `nilerr.go` | nilerr | `tenets/fail-early-and-loud.md`, violation **silent-default-substitution** |
| `errcheck.go` | errcheck, `check-blank: true` | `languages/go.md`, "Go pitfalls", **err-check** |
| `musttag.go` | musttag | `languages/go.md`, "Wire formats", **wire-tags**; `strategies/boundary-communication.md` **explicit-contract** |
| `embeddedstructfieldcheck.go` | embeddedstructfieldcheck, `forbid-mutex: true` | `languages/go.md`, "Go pitfalls", **iface-grow** (never embed a `sync.Mutex`) |
| `sloglint.go` | sloglint, `static-msg: true` | `languages/go.md`, "Go style", **log-style** |

## Protocol handoff

- **Rule ids:**
  - a-errname: `languages/go.md` err-identity § Pattern mappings >
    Errors.
  - a-nilerr: `tenets/fail-early-and-loud.md`
    silent-default-substitution § Fail Early and Loud.
  - a-errcheck: `languages/go.md` err-check § Go pitfalls.
  - a-wire-tags: `languages/go.md` wire-tags § Pattern mappings > Wire
    formats; `strategies/boundary-communication.md` explicit-contract §
    Boundary Communication.
  - a-no-mutex-embed: `languages/go.md` iface-grow § Go pitfalls.
  - a-slog-static-msg: `languages/go.md` log-style § Go style.
- **Guard covers:**
  - a-errname: a sentinel not named `Err...` and an error type not
    named `...Error`.
  - a-nilerr: returning nil while a checked error is non-nil.
  - a-errcheck: every unchecked error, and every `_` for one, unless it
    carries `//nolint:errcheck // <why>`; except `_ = x.Close()`, alone,
    as `defer func() { _ = x.Close() }()` or as
    `t.Cleanup(func() { _ = x.Close() })`, which passes without one.
  - a-wire-tags: an untagged exported field of a struct passed to
    `json` (v1 and v2), `yaml` or `xml` Marshal and Unmarshal.
  - a-no-mutex-embed: an embedded `sync.Mutex`.
  - a-slog-static-msg: a log message that is not a literal or constant.
- **Protocol keeps:**
  - a-errname: nothing.
  - a-nilerr: nothing.
  - a-errcheck: whether a `_`'s reason is a real one; a bare
    `_ = x.Close()` (also as `defer func() { _ = x.Close() }()` or
    `t.Cleanup(func() { _ = x.Close() })`) is
    let through by an exclusion on the source line, so a written file
    closed that way is b-defer-close-written's to report.
  - a-wire-tags: structs marshalled through jsontext streams
    (`MarshalEncode`, `UnmarshalDecode`) or any call musttag does not
    list.
  - a-no-mutex-embed: nothing.
  - a-slog-static-msg: nothing.

<!-- generated:run -->
## Run

Catalog rows: [a-errname](../catalog.md#a-installable-today), [a-nilerr](../catalog.md#a-installable-today), [a-errcheck](../catalog.md#a-installable-today), [a-wire-tags](../catalog.md#a-installable-today), [a-no-mutex-embed](../catalog.md#a-installable-today), [a-slog-static-msg](../catalog.md#a-installable-today)

```sh
$ golangci-lint run --allow-parallel-runners ./bad/...
$ golangci-lint run --allow-parallel-runners ./good/...
```
<!-- /generated:run -->

<!-- generated:output-bad -->
## Output on bad/

```
$ golangci-lint run --allow-parallel-runners ./bad/...
bad/embeddedstructfieldcheck.go:10:2: sync.Mutex should not be embedded (embeddedstructfieldcheck)
	sync.Mutex
	^
bad/errcheck.go:11:11: Error return value of `os.Remove` is not checked (errcheck)
	os.Remove(a)
	         ^
bad/errcheck.go:12:2: Error return value of `os.Remove` is not checked (errcheck)
	_ = os.Remove(b)
	^
bad/errcheck.go:22:15: Error return value of `f.Close` is not checked (errcheck)
	defer f.Close()
	             ^
bad/errname.go:9:5: the sentinel error name `NotFound` should conform to the `ErrXxx` format (errname)
var NotFound = errors.New("not found")
    ^
bad/errname.go:12:6: the error type name `Invalid` should conform to the `XxxError` format (errname)
type Invalid struct{ Field string }
     ^
bad/musttag.go:17:59: the given struct should be annotated with the `json` tag (musttag)
func Encode(u User) ([]byte, error) { return json.Marshal(u) }
                                                          ^
bad/nilerr.go:13:3: error is not nil (line 11) but it returns nil (nilerr)
		return 0, nil
		^
bad/sloglint.go:15:23: message should be a string literal or a constant (sloglint)
	log.InfoContext(ctx, fmt.Sprintf("user %s logged in", user))
	                     ^
9 issues:
* embeddedstructfieldcheck: 1
* errcheck: 3
* errname: 2
* musttag: 1
* nilerr: 1
* sloglint: 1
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

### bad/doc.go

```go
// Package bad holds the examples for the one-line enables, one file per
// linter.
package bad
```

### bad/embeddedstructfieldcheck.go

```go
// Rule: embeddedstructfieldcheck forbid-mutex. Catalog a-no-mutex-embed
// (go.md iface-grow:1108): never embed a sync.Mutex.

package bad

import "sync"

// Cache embeds the mutex, so Lock and Unlock become part of its API.
type Cache struct {
	sync.Mutex

	items map[string]string
}
```

### bad/errcheck.go

```go
// Rule: errcheck with check-blank. Catalog a-errcheck (go.md
// err-check:1230): check every returned error; _ only with a stated
// reason.

package bad

import "os"

// Clean drops one error silently and blanks another with no reason.
func Clean(a, b string) {
	os.Remove(a)
	_ = os.Remove(b)
}

// ReadFirstByte reads one byte and drops the read-side Close error with
// a bare defer.
func ReadFirstByte(path string) (byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return 0, err
	}
	defer f.Close()

	b := make([]byte, 1)
	if _, err := f.Read(b); err != nil {
		return 0, err
	}
	return b[0], nil
}
```

### bad/errname.go

```go
// Rule: errname. Catalog a-errname (go.md err-identity:300): a sentinel
// is named Err..., an error type ...Error.

package bad

import "errors"

// NotFound is a sentinel without the Err prefix.
var NotFound = errors.New("not found")

// Invalid is an error type without the Error suffix.
type Invalid struct{ Field string }

func (e *Invalid) Error() string { return "invalid " + e.Field }
```

### bad/musttag.go

```go
// Rule: musttag. Catalog a-wire-tags (go.md wire-tags:469; S:
// boundary-communication.md explicit-contract): every exported field of
// a marshalled struct has a tag. Uses encoding/json/v2 (go.md
// new-stdlib), which needs the functions setting in .golangci.yml.

package bad

import "encoding/json/v2"

// User is marshalled with no field tags.
type User struct {
	Name  string
	Email string
}

// Encode marshals u.
func Encode(u User) ([]byte, error) { return json.Marshal(u) }
```

### bad/nilerr.go

```go
// Rule: nilerr. Catalog a-nilerr (T: fail-early-and-loud.md
// silent-default-substitution): never return nil while holding a non-nil
// error.

package bad

import "os"

// Size hides a stat failure as a zero size.
func Size(path string) (int64, error) {
	fi, err := os.Stat(path)
	if err != nil {
		return 0, nil
	}
	return fi.Size(), nil
}
```

### bad/sloglint.go

```go
// Rule: sloglint static-msg. Catalog a-slog-static-msg (go.md
// log-style:1347): a log message is a fixed string; values go in
// attributes.

package bad

import (
	"context"
	"fmt"
	"log/slog"
)

// Login builds the message from a value.
func Login(ctx context.Context, log *slog.Logger, user string) {
	log.InfoContext(ctx, fmt.Sprintf("user %s logged in", user))
}
```
<!-- /generated:code-bad -->

<!-- generated:code-good -->
## Code: good/

### good/doc.go

```go
// Package good holds the examples for the one-line enables, one file per
// linter.
package good
```

### good/embeddedstructfieldcheck.go

```go
// Rule: embeddedstructfieldcheck forbid-mutex. Catalog a-no-mutex-embed
// (go.md iface-grow:1108).

package good

import "sync"

// Cache keeps its mutex in a named, unexported field.
type Cache struct {
	mu    sync.Mutex
	items map[string]string
}

// Get reads one item under the lock.
func (c *Cache) Get(k string) string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.items[k]
}
```

### good/errcheck.go

```go
// Rule: errcheck with check-blank. Catalog a-errcheck (go.md
// err-check:1230).

package good

import (
	"errors"
	"os"
)

// Clean returns the first error and drops the second with a reason.
func Clean(a, b string) error {
	if err := os.Remove(a); err != nil {
		return err
	}
	_ = os.Remove(b) //nolint:errcheck // b is a lock file another run may already have removed
	return nil
}

// CleanBoth returns both errors.
func CleanBoth(a, b string) error {
	return errors.Join(os.Remove(a), os.Remove(b))
}

// ReadFirstByte reads one byte and discards the read-side Close in so
// many words.
func ReadFirstByte(path string) (byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return 0, err
	}
	defer func() { _ = f.Close() }()

	b := make([]byte, 1)
	if _, err := f.Read(b); err != nil {
		return 0, err
	}
	return b[0], nil
}
```

### good/errcheck_test.go

```go
// Rule: errcheck with check-blank. Catalog a-errcheck (go.md
// err-check:1230).

package good_test

import (
	"os"
	"testing"
)

// openForTest opens a file only for reading and discards the Close in
// so many words when the test ends.
func openForTest(t *testing.T, path string) *os.File {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = f.Close() })
	return f
}
```

### good/errname.go

```go
// Rule: errname. Catalog a-errname (go.md err-identity:300).

package good

import "errors"

// ErrNotFound reports a missing record.
var ErrNotFound = errors.New("not found")

// InvalidError reports a field that failed validation.
type InvalidError struct{ Field string }

func (e *InvalidError) Error() string { return "invalid " + e.Field }
```

### good/musttag.go

```go
// Rule: musttag. Catalog a-wire-tags (go.md wire-tags:469; S:
// boundary-communication.md explicit-contract).

package good

import "encoding/json/v2"

// User is marshalled with every exported field tagged.
type User struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

// Encode marshals u.
func Encode(u User) ([]byte, error) { return json.Marshal(u) }
```

### good/nilerr.go

```go
// Rule: nilerr. Catalog a-nilerr (T: fail-early-and-loud.md
// silent-default-substitution).

package good

import (
	"fmt"
	"os"
)

// Size returns the stat failure.
func Size(path string) (int64, error) {
	fi, err := os.Stat(path)
	if err != nil {
		return 0, fmt.Errorf("size of %s: %w", path, err)
	}
	return fi.Size(), nil
}
```

### good/sloglint.go

```go
// Rule: sloglint static-msg. Catalog a-slog-static-msg (go.md
// log-style:1347).

package good

import (
	"context"
	"log/slog"
)

// Login logs a fixed message with the user as an attribute.
func Login(ctx context.Context, log *slog.Logger, user string) {
	log.InfoContext(ctx, "user logged in", slog.String("user", user))
}
```
<!-- /generated:code-good -->

## Tried / didn't work

- **musttag does not know `encoding/json/v2`.** go.md **new-stdlib**
  wants json/v2 on go ≥ 1.27, and with musttag's defaults an untagged
  struct passed to `json/v2.Marshal` gave "0 issues.". The
  `musttag.functions` setting in `.golangci.yml` adds `Marshal`,
  `MarshalWrite`, `Unmarshal` and `UnmarshalRead` from json/v2; with it
  all three probed calls were reported. `MarshalEncode`/`UnmarshalDecode`
  (jsontext streams) are not listed and stay unchecked.
- **errcheck reports a bare `defer f.Close()` on every file**, read or
  written. There is no setting that tells a read-only file from a
  written one (that is catalog b-defer-close-written). One
  `linters.exclusions.rules` entry with a `source:` regex lets
  `_ = x.Close()`, `defer func() { _ = x.Close() }()` and
  `t.Cleanup(func() { _ = x.Close() })` through
  (golangci-lint v2 matches `source` against the reported line), so a
  read-side close is discarded in so many words; a bare `defer
  f.Close()` and any other `_` are still reported. The v2
  `std-error-handling` exclusion preset would hide them all, so it
  stays off as the catalog row says.
- go.md's own example `n, _ := b.Write(p) // bytes.Buffer.Write never
  fails` passes with `check-blank: true`: errcheck's built-in exclude
  list already covers `bytes.Buffer.Write`. A `_` on a call that can
  fail, with only a plain comment (`n, _ := f.Write(p) // best effort`),
  is reported; the reason has to be a `//nolint:errcheck // <why>`.
- With `forbid-mutex: false` embeddedstructfieldcheck does not report
  the embedded `sync.Mutex` at all. With the setting on it also keeps
  its default check (embedded fields first, then a blank line), which
  is not a go.md rule but did not fire on any example here.
- sloglint `static-msg` reports a message held in a variable
  (`msg := "dynamic"; slog.Info(msg)`) as well as a `fmt.Sprintf`, and
  accepts a `const`.
- nilerr here repeats the core set's nilerr (`guards/golangci-core`) on
  its own catalog row, a-nilerr.
