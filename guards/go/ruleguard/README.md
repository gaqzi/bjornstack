# ruleguard: error wrapping, error text and test times

Kind: analyzer
Status: works
Summary: one `%w` at the end, no "failed to", no `err.Error()` compare, UTC test times

Catalog build-order entry 15 (`guards/go/catalog.md`, list b): one
go/analysis analyzer, `errwrap`, built into the multichecker
(`guards/go/cmd/bs-guards-go`) and runnable alone from `cmd/errwrap`.

It was ported from a gocritic ruleguard rules file: gocritic's
ruleguard cost about two minutes per edit on a real repository. The
analyzer keeps the old rules' behaviour: a format is judged by the
type checker's constant value and by the regexes on its source text.

## Rules enforced

| Rule | Enforces | Source |
|---|---|---|
| b-errorf-one-w | at most one `%w` per `fmt.Errorf` | `languages/go.md` err-wrap-verb, under "Go pitfalls"; `languages/go.md` scrub-collect, under "Validation" |
| b-errorf-w-position | `%w` at the end of the format, or first for a category sentinel | `languages/go.md` err-wrap-where, under "Errors" |
| b-errmsg-no-failed-to | no "failed to", "couldn't", "could not", "unable to" in `fmt.Errorf` or `errors.New` text | `languages/go.md` err-wrap-where, under "Errors" |
| b-err-text-compare | no `require.Equal`/`assert.Equal` against `err.Error()` | `languages/go.md` err-test-identity, under "Errors"; `strategies/failure-identity.md` (Failure Identity step 6) |
| b-test-time-utc | in `_test.go` files and `internal/testsetup/a`, `time.Date` takes `time.UTC`, and `time.Local` is not passed to `time.Date`, `In` or `ParseInLocation` or compared with `==` or `!=` | `languages/go.md` test-time, under "Time" |

Files:

- `errwrap/errwrap.go`: the analyzer, with its analysistest tests and
  `errwrap/testdata/`.
- `cmd/errwrap/`: the analyzer as a command.
- `bad/`: one violation per rule, each with a comment naming the rule
  and its catalog source.
- `good/`: the same code written the way the rules want.

## Protocol handoff

- **Rule ids:**
  - b-errorf-one-w: `languages/go.md` err-wrap-verb § Go pitfalls;
    scrub-collect § Pattern mappings > Validation.
  - b-errorf-w-position: `languages/go.md` err-wrap-where § Pattern
    mappings > Errors.
  - b-errmsg-no-failed-to: `languages/go.md` err-wrap-where § Pattern
    mappings > Errors.
  - b-err-text-compare: `languages/go.md` err-test-identity § Pattern
    mappings > Errors.
  - b-test-time-utc: `languages/go.md` test-time § Go pitfalls.
- **Guard covers:**
  - b-errorf-one-w: more than one `%w` in a constant `fmt.Errorf` format.
  - b-errorf-w-position: a `%w` neither at the end nor at the start of a
    constant format.
  - b-errmsg-no-failed-to: "failed to", "couldn't", "could not" and
    "unable to" in a constant `fmt.Errorf` or `errors.New` text.
  - b-err-text-compare: `require.Equal` or `assert.Equal` with
    `err.Error()` as an argument.
  - b-test-time-utc: `time.Date` without `time.UTC`, and
    `time.Local` as an argument to `time.Date`, `In` or
    `ParseInLocation` or as an operand of `==` or `!=`, in test files
    and `internal/testsetup/a`.
- **Protocol keeps:**
  - b-errorf-one-w: formats that are not constants: variables,
    concatenations with a variable, `fmt.Sprintf`, calls; a format held in
    a named constant.
  - b-errorf-w-position: that a leading `%w` wraps a category sentinel;
    formats that are not constants.
  - b-errmsg-no-failed-to: that the text names the action, beyond the
    four phrases; formats that are not constants; quoting another
    system's text.
  - b-err-text-compare: `err.Error()` compared through a local, or with
    `EqualValues`, `Contains` or `strings.Contains`.
  - b-test-time-utc: `time.Unix` (which returns Local) and `t.In(loc)`.

<!-- generated:run -->
## Run

Catalog rows: [b-errorf-one-w](../catalog.md#b-implementable-ourselves), [b-errorf-w-position](../catalog.md#b-implementable-ourselves), [b-errmsg-no-failed-to](../catalog.md#b-implementable-ourselves), [b-err-text-compare](../catalog.md#b-implementable-ourselves), [b-test-time-utc](../catalog.md#b-implementable-ourselves)

```sh
$ go test ./errwrap/...
$ go build -o bin/errwrap ./cmd/errwrap
$ bin/errwrap ./bad/...
$ bin/errwrap ./bad/...
$ bin/errwrap ./bad/...
$ bin/errwrap ./bad/...
$ bin/errwrap ./bad/...
$ bin/errwrap ./good/...
```
<!-- /generated:run -->

<!-- generated:output-bad -->
## Output on bad/

```
$ bin/errwrap ./bad/...
./bad/settings.go:18:9: b-errorf-one-w: more than one %w in fmt.Errorf; wrap one cause, format the rest with %v (go.md err-wrap-verb)
./bad/settings.go:25:9: b-errorf-w-position: %w goes at the end of the format, or first for a category sentinel (go.md err-wrap-where)
./bad/settings.go:32:20: b-errmsg-no-failed-to: name the action that failed, without "failed to", "couldn't" or "unable to" (go.md err-wrap-where)
./bad/settings.go:37:28: b-errmsg-no-failed-to: name the action that failed, without "failed to", "couldn't" or "unable to" (go.md err-wrap-where)
./bad/settings_test.go:17:2: b-err-text-compare: compare which failure came back with require.ErrorIs or require.ErrorAs, not err.Error() (go.md err-test-identity)
./bad/settings_test.go:26:47: b-test-time-utc: build test times in time.UTC or from the injected clock, not time.Local (go.md test-time)
./bad/settings_test.go:27:48: b-test-time-utc: build test times with time.Date(..., time.UTC), not stockholm (go.md test-time)
./bad/settings_test.go:35:20: b-test-time-utc: build test times in time.UTC or from the injected clock, not time.Local (go.md test-time)
(exit status 3)
```

```
$ bin/errwrap ./bad/...
./bad/settings.go:18:9: b-errorf-one-w: more than one %w in fmt.Errorf; wrap one cause, format the rest with %v (go.md err-wrap-verb)
./bad/settings.go:25:9: b-errorf-w-position: %w goes at the end of the format, or first for a category sentinel (go.md err-wrap-where)
./bad/settings.go:32:20: b-errmsg-no-failed-to: name the action that failed, without "failed to", "couldn't" or "unable to" (go.md err-wrap-where)
./bad/settings.go:37:28: b-errmsg-no-failed-to: name the action that failed, without "failed to", "couldn't" or "unable to" (go.md err-wrap-where)
./bad/settings_test.go:17:2: b-err-text-compare: compare which failure came back with require.ErrorIs or require.ErrorAs, not err.Error() (go.md err-test-identity)
./bad/settings_test.go:26:47: b-test-time-utc: build test times in time.UTC or from the injected clock, not time.Local (go.md test-time)
./bad/settings_test.go:27:48: b-test-time-utc: build test times with time.Date(..., time.UTC), not stockholm (go.md test-time)
./bad/settings_test.go:35:20: b-test-time-utc: build test times in time.UTC or from the injected clock, not time.Local (go.md test-time)
(exit status 3)
```

```
$ bin/errwrap ./bad/...
./bad/settings.go:18:9: b-errorf-one-w: more than one %w in fmt.Errorf; wrap one cause, format the rest with %v (go.md err-wrap-verb)
./bad/settings.go:25:9: b-errorf-w-position: %w goes at the end of the format, or first for a category sentinel (go.md err-wrap-where)
./bad/settings.go:32:20: b-errmsg-no-failed-to: name the action that failed, without "failed to", "couldn't" or "unable to" (go.md err-wrap-where)
./bad/settings.go:37:28: b-errmsg-no-failed-to: name the action that failed, without "failed to", "couldn't" or "unable to" (go.md err-wrap-where)
./bad/settings_test.go:17:2: b-err-text-compare: compare which failure came back with require.ErrorIs or require.ErrorAs, not err.Error() (go.md err-test-identity)
./bad/settings_test.go:26:47: b-test-time-utc: build test times in time.UTC or from the injected clock, not time.Local (go.md test-time)
./bad/settings_test.go:27:48: b-test-time-utc: build test times with time.Date(..., time.UTC), not stockholm (go.md test-time)
./bad/settings_test.go:35:20: b-test-time-utc: build test times in time.UTC or from the injected clock, not time.Local (go.md test-time)
(exit status 3)
```

```
$ bin/errwrap ./bad/...
./bad/settings.go:18:9: b-errorf-one-w: more than one %w in fmt.Errorf; wrap one cause, format the rest with %v (go.md err-wrap-verb)
./bad/settings.go:25:9: b-errorf-w-position: %w goes at the end of the format, or first for a category sentinel (go.md err-wrap-where)
./bad/settings.go:32:20: b-errmsg-no-failed-to: name the action that failed, without "failed to", "couldn't" or "unable to" (go.md err-wrap-where)
./bad/settings.go:37:28: b-errmsg-no-failed-to: name the action that failed, without "failed to", "couldn't" or "unable to" (go.md err-wrap-where)
./bad/settings_test.go:17:2: b-err-text-compare: compare which failure came back with require.ErrorIs or require.ErrorAs, not err.Error() (go.md err-test-identity)
./bad/settings_test.go:26:47: b-test-time-utc: build test times in time.UTC or from the injected clock, not time.Local (go.md test-time)
./bad/settings_test.go:27:48: b-test-time-utc: build test times with time.Date(..., time.UTC), not stockholm (go.md test-time)
./bad/settings_test.go:35:20: b-test-time-utc: build test times in time.UTC or from the injected clock, not time.Local (go.md test-time)
(exit status 3)
```

```
$ bin/errwrap ./bad/...
./bad/settings.go:18:9: b-errorf-one-w: more than one %w in fmt.Errorf; wrap one cause, format the rest with %v (go.md err-wrap-verb)
./bad/settings.go:25:9: b-errorf-w-position: %w goes at the end of the format, or first for a category sentinel (go.md err-wrap-where)
./bad/settings.go:32:20: b-errmsg-no-failed-to: name the action that failed, without "failed to", "couldn't" or "unable to" (go.md err-wrap-where)
./bad/settings.go:37:28: b-errmsg-no-failed-to: name the action that failed, without "failed to", "couldn't" or "unable to" (go.md err-wrap-where)
./bad/settings_test.go:17:2: b-err-text-compare: compare which failure came back with require.ErrorIs or require.ErrorAs, not err.Error() (go.md err-test-identity)
./bad/settings_test.go:26:47: b-test-time-utc: build test times in time.UTC or from the injected clock, not time.Local (go.md test-time)
./bad/settings_test.go:27:48: b-test-time-utc: build test times with time.Date(..., time.UTC), not stockholm (go.md test-time)
./bad/settings_test.go:35:20: b-test-time-utc: build test times in time.UTC or from the injected clock, not time.Local (go.md test-time)
(exit status 3)
```
<!-- /generated:output-bad -->

<!-- generated:output-good -->
## Output on good/

```
$ go test ./errwrap/...
ok  	github.com/gaqzi/bjornstack/guards/go/ruleguard/errwrap
(exit status 0)
```

```
$ bin/errwrap ./good/...
(exit status 0)
```
<!-- /generated:output-good -->

<!-- generated:code-bad -->
## Code: bad/

### bad/settings.go

```go
// Package bad holds code the errwrap analyzer flags, one case per rule.
// Each violation names its rule and its catalog source.
package bad

import (
	"errors"
	"fmt"
	"os"
)

var ErrBadHeader = errors.New("bad header")

// LoadBoth wraps two causes.
// b-errorf-one-w, guards/go/catalog.md; languages/go.md err-wrap-verb.
func LoadBoth(path string) error {
	_, errOpen := os.Open(path)
	_, errStat := os.Stat(path)
	return fmt.Errorf("load settings %w and %w", errOpen, errStat)
}

// LoadMiddle puts %w before the text that follows it.
// b-errorf-w-position, guards/go/catalog.md; languages/go.md err-wrap-where.
func LoadMiddle(path string) error {
	_, err := os.Open(path)
	return fmt.Errorf("load settings: %w, for %s", err, path)
}

// LoadFailedTo says "failed to" instead of naming the action.
// b-errmsg-no-failed-to, guards/go/catalog.md; languages/go.md err-wrap-where.
func LoadFailedTo(path string) error {
	_, err := os.Open(path)
	return fmt.Errorf("failed to load settings for %s: %w", path, err)
}

// ErrUnable says "unable to" in a sentinel.
// b-errmsg-no-failed-to, guards/go/catalog.md; languages/go.md err-wrap-where.
var ErrUnable = errors.New("unable to reach the store")

// ParseHeader returns a header error.
func ParseHeader(raw string) error {
	if raw == "" {
		return fmt.Errorf("%w: empty", ErrBadHeader)
	}
	return nil
}
```

### bad/settings_test.go

```go
package bad_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/guards/go/ruleguard/bad"
)

// b-err-text-compare, guards/go/catalog.md; languages/go.md
// err-test-identity: compares the error's text.
func TestParseHeader_Empty(t *testing.T) {
	err := bad.ParseHeader("")

	require.Equal(t, "bad header: empty", err.Error())
}

// b-test-time-utc, guards/go/catalog.md; languages/go.md test-time:
// a zone other than UTC, and time.Local.
func TestDeadline_Zones(t *testing.T) {
	stockholm, err := time.LoadLocation("Europe/Stockholm")
	require.NoError(t, err)

	local := time.Date(2026, 12, 15, 9, 0, 0, 0, time.Local)
	inZone := time.Date(2026, 12, 15, 9, 0, 0, 0, stockholm)

	require.Equal(t, local.Hour(), inZone.Hour())
}

// b-test-time-utc, guards/go/catalog.md; languages/go.md test-time:
// time.Local read as a zone.
func TestDeadline_NowInLocal(t *testing.T) {
	_ = time.Now().In(time.Local)
}
```
<!-- /generated:code-bad -->

<!-- generated:code-good -->
## Code: good/

### good/settings.go

```go
// Package good holds code the errwrap analyzer passes.
package good

import (
	"errors"
	"fmt"
	"os"
)

// ErrBadHeader is returned when a settings header is empty.
var ErrBadHeader = errors.New("bad header")

// Load wraps one cause, at the end, naming the action.
func Load(path string) error {
	_, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("load settings for %s: %w", path, err)
	}
	return nil
}

// ParseHeader puts the category sentinel first, which err-wrap-where
// allows. An empty header fails with ErrBadHeader.
func ParseHeader(raw string) error {
	if raw == "" {
		return fmt.Errorf("%w: empty", ErrBadHeader)
	}
	return nil
}
```

### good/settings_test.go

```go
package good_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/guards/go/ruleguard/good"
)

func TestParseHeader_Empty(t *testing.T) {
	err := good.ParseHeader("")

	require.ErrorIs(t, err, good.ErrBadHeader)
}

func TestDeadline_UTC(t *testing.T) {
	deadline := time.Date(2026, 12, 15, 9, 0, 0, 0, time.UTC)

	require.Equal(t, time.Date(2026, 12, 15, 9, 0, 0, 0, time.UTC), deadline)
}

func TestDeadline_PinnedZone(t *testing.T) {
	zone := time.Local
	time.Local = time.FixedZone("far", -8*3600)
	t.Cleanup(func() { time.Local = zone })

	require.Equal(t, "far", time.Local.String())
}
```

### good/store/store.go

```go
// Package store closes a settings store. It is the edge to the file
// system.
//
//bs:edge
package store

import (
	"errors"
	"fmt"
	"os"
)

// ErrNotClosed means the store did not close.
var ErrNotClosed = errors.New("store not closed")

// Describe formats the file system's error with %v and wraps this
// module's own ErrNotClosed with the one %w.
func Describe(cause error) error {
	return fmt.Errorf("close store: %v: %w", cause, ErrNotClosed)
}

// Close closes f, or returns ErrNotClosed.
func Close(f *os.File) error {
	if err := f.Close(); err != nil {
		return Describe(err)
	}
	return nil
}

// StillOpen reports whether err left the store open.
func StillOpen(err error) bool { return errors.Is(err, ErrNotClosed) }
```
<!-- /generated:code-good -->

## Run notes

The multichecker runs it too: `go vet -vettool=guards/go/bin/bs-guards-go ./...`.

Recorded with go 1.27.5.

## False positives and negatives

- Constants: a format the type checker knows as a constant is checked:
  a literal, a named constant, or a concatenation of constants
  (`"a: %w"+" b: %w"`). The `%w` and "failed to" tests then read the
  source text of the whole expression, as the old rules did, so a named
  constant (`const f = "a %w b %w"`; `fmt.Errorf(f, a, b)`) is flagged
  by none of them: its text is `f`. Parentheses count as text:
  `("load: %w")` is flagged by b-errorf-w-position.
- False negative, all three `fmt.Errorf` rules: a format that is not a
  constant (a variable, `"could not "+msg+": %w"`, `fmt.Sprintf(...)`,
  any call) is not flagged; the testdata holds these cases.
- False positive, b-errorf-w-position: the exempt `%w` positions are
  read from the source text: it must start `"%w` or end `%w"` or
  `` %w` ``. A backtick format starting with `%w` (`` `%w: sentinel` ``)
  is therefore flagged.
- False positive, b-errmsg-no-failed-to: an error that quotes another
  system's text verbatim (`errors.New("upstream said: unable to
  connect")`) is flagged. The analyzer has no per-line suppression.
- False negative, b-err-text-compare: only `Equal` with `err.Error()`
  directly as an argument; `msg := err.Error()` then `require.Equal(t,
  want, msg)` passes, as do `EqualValues`, `Contains`, and
  `strings.Contains`. `require.EqualError` is a-no-equalerror's job
  (forbidigo), not this file's.
- False positive, b-test-time-utc: `time.Date(..., loc)` is flagged unless the last
  argument is written `time.UTC` (or `time.Local`, reported on its
  own), even if `loc` holds
  `time.UTC`.
- False negative, b-test-time-utc: `time.Unix(...)` (which returns
  Local) and `t.In(loc)` are not checked. The `internal/testsetup/a` scope matches a
  package path ending in `/testsetup/a` (checked with a scratch builder
  calling `time.Local`: flagged).
- Overlap: `time.Date(..., time.Local)` reports once, with the
  `time.Local` message; the `time.Date` rule does not add a second.
- False negative, b-test-time-utc: `time.Local` read or assigned
  elsewhere (`zone := time.Local`, `time.Local = ...`) is not reported.
