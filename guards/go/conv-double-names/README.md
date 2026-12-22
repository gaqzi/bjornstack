# conv-double-names

Kind: analyzer
Status: works
Summary: no test double exported from production code; `<pkg>test` exports only its suite and helpers

The guard that convention **v-double-names** unlocks: a go/analysis
analyzer that reports a test double exported from production code, and
a `<pkg>test` package that exports more than its compliance suite and
the helpers it publishes. Convention rank 22 in "Conventions that
unlock guards", `guards/go/catalog.md`; it unlocks row
`c-doubles-home`, the half "No production package exports a test
double".

## The convention

A test double's type name starts `fake`, `stub`, `spy` or `mock`
(capitalised only under `internal/testsetup/a`).

## Rule enforced

- `languages/go.md`, rule **doubles-home**, under "Unit tests and
  coordinators": "A package `<pkg>test` holds only that package's
  compliance suite and helpers published for tests outside this module,
  not doubles. No production package exports a test double". Where a
  stateful double moves, and when, stays judgment.

## What it reports

In non-test files only:

- An exported top-level name (type, func, var, const) matching
  `^(Fake|Stub|Spy|Mock)([A-Z0-9_]|$)`, in any package whose import path
  does not end in `/testsetup/a`. `Faker`, `Mockingbird` and `Spyglass` do
  not match.
- In a package whose name ends in `test` (`ledgertest`), any exported
  top-level name other than a function named `<Iface>Test` whose first
  parameter is `*testing.T`, and the names given to
  `-helpers=Name,Name` (the helpers published for outside modules).

## Protocol handoff

- **Convention:** Start a test double's type name with `fake`, `stub`,
  `spy` or `mock`, capitalised only for a shared double under
  `internal/testsetup/a`. A `<pkg>test` package exports only its `<Iface>Test`
  suites and the helpers it publishes for outside modules.

  ```go
  // billing_test.go
  type stubLedger struct{ post func(Entry) error }

  // internal/testsetup/a/ledger.go
  type FakeLedger struct{ entries []Entry }
  ```

- **Rule ids:**
  - c-doubles-home: `languages/go.md` doubles-home § Pattern mappings >
    Unit tests and coordinators.
- **Guard covers:**
  - c-doubles-home: the half "No production package exports a test
    double": an exported name with a double's prefix in a non-test
    file outside `internal/testsetup/a`, and any export of a `<pkg>test` package but
    its suites and the listed helpers.
- **Protocol keeps:**
  - c-doubles-home: where a stateful double lives and when it moves to
    `internal/testsetup/a`; naming a double as one (a double named `InMemoryLedger`
    passes); which helpers a `<pkg>test` package publishes, kept in
    `-helpers`, one list for the whole run.

<!-- generated:run -->
## Run

Catalog rows: [c-doubles-home](../catalog.md#c-not-mechanically-checkable)

```sh
$ go test ./analyzer/...
$ go build -o bin/double-names ./cmd/double-names
$ bin/double-names ./bad/...
$ bin/double-names ./good/...
$ go test ./...
```
<!-- /generated:run -->

<!-- generated:output-bad -->
## Output on bad/

```
$ bin/double-names ./bad/...
./bad/ledger/ledger.go:17:6: FakeLedger is a test double exported from production code: keep it unexported in the test file that uses it, or move it to testsetup/a (v-double-names)
./bad/ledger/ledgertest/ledgertest.go:21:6: StubLedger is a test double exported from production code: keep it unexported in the test file that uses it, or move it to testsetup/a (v-double-names)
./bad/ledger/ledgertest/ledgertest.go:29:6: Seed exported from ledgertest: a <pkg>test package exports only <Iface>Test suites and listed helpers (v-double-names)
(exit status 3)
```
<!-- /generated:output-bad -->

<!-- generated:output-good -->
## Output on good/

```
$ go test ./analyzer/...
ok  	github.com/gaqzi/bjornstack/guards/go/conv-double-names/analyzer
(exit status 0)
```

```
$ bin/double-names ./good/...
(exit status 0)
```

```
$ go test ./...
ok  	github.com/gaqzi/bjornstack/guards/go/conv-double-names/analyzer
ok  	github.com/gaqzi/bjornstack/guards/go/conv-double-names/bad/ledger
?   	github.com/gaqzi/bjornstack/guards/go/conv-double-names/bad/ledger/ledgertest	[no test files]
?   	github.com/gaqzi/bjornstack/guards/go/conv-double-names/cmd/double-names	[no test files]
ok  	github.com/gaqzi/bjornstack/guards/go/conv-double-names/good/billing
ok  	github.com/gaqzi/bjornstack/guards/go/conv-double-names/good/internal/testsetup/a
?   	github.com/gaqzi/bjornstack/guards/go/conv-double-names/good/ledger	[no test files]
?   	github.com/gaqzi/bjornstack/guards/go/conv-double-names/good/ledger/ledgertest	[no test files]
(exit status 0)
```
<!-- /generated:output-good -->

<!-- generated:code-bad -->
## Code: bad/

### bad/ledger/ledger.go

```go
// Package ledger records postings.
package ledger

import "errors"

// Ledger posts an amount in cents.
type Ledger interface {
	Post(cents int64) error
}

// ErrClosed is returned by a closed ledger.
var ErrClosed = errors.New("ledger closed")

// FakeLedger records postings in memory. Breaks v-double-names
// (guards/go/catalog.md, "Conventions that unlock guards"; row
// c-doubles-home): a production package exports a test double.
type FakeLedger struct {
	Posted []int64
}

// Post records cents.
func (f *FakeLedger) Post(cents int64) error {
	f.Posted = append(f.Posted, cents)
	return nil
}
```

### bad/ledger/ledger_test.go

```go
package ledger_test

import (
	"testing"

	"github.com/gaqzi/bjornstack/guards/go/conv-double-names/bad/ledger"
	"github.com/gaqzi/bjornstack/guards/go/conv-double-names/bad/ledger/ledgertest"
)

func TestFakeLedger(t *testing.T) {
	ledgertest.LedgerTest(t, func() ledger.Ledger { return &ledger.FakeLedger{} })
}
```

### bad/ledger/ledgertest/ledgertest.go

```go
// Package ledgertest holds the Ledger compliance suite.
package ledgertest

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/guards/go/conv-double-names/bad/ledger"
)

// LedgerTest runs the compliance suite against newLedger.
func LedgerTest(t *testing.T, newLedger func() ledger.Ledger) {
	t.Run("accepts a posting", func(t *testing.T) {
		require.NoError(t, newLedger().Post(100), "expected the posting to be accepted")
	})
}

// StubLedger fails every posting. Breaks v-double-names (row
// c-doubles-home): a <pkg>test package holds a double.
type StubLedger struct{ Err error }

// Post returns s.Err.
func (s StubLedger) Post(int64) error { return s.Err }

// Seed posts one fixed amount. Breaks v-double-names (row
// c-doubles-home): a <pkg>test package exports a helper that is not in
// the -helpers list of helpers published for outside modules.
func Seed(l ledger.Ledger) error {
	return l.Post(1)
}
```
<!-- /generated:code-bad -->

<!-- generated:code-good -->
## Code: good/

### good/billing/billing.go

```go
// Package billing charges an order to a ledger.
package billing

import (
	"fmt"

	"github.com/gaqzi/bjornstack/guards/go/conv-double-names/good/ledger"
)

// Charge posts cents to l.
func Charge(l ledger.Ledger, cents int64) error {
	if err := l.Post(cents); err != nil {
		return fmt.Errorf("charge %d: %w", cents, err)
	}
	return nil
}
```

### good/billing/billing_test.go

```go
package billing_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/guards/go/conv-double-names/good/billing"
	"github.com/gaqzi/bjornstack/guards/go/conv-double-names/good/ledger"
)

// stubLedger fails every posting; a stateless double stays in the test
// file that uses it, unexported.
type stubLedger struct{ err error }

func (s stubLedger) Post(int64) error { return s.err }

func TestCharge(t *testing.T) {
	err := billing.Charge(stubLedger{err: ledger.ErrClosed}, 100)

	require.ErrorIs(t, err, ledger.ErrClosed, "expected the ledger's error to be wrapped")
}
```

### good/internal/testsetup/a/ledger.go

```go
// Package a holds the builders and the shared stateful doubles.
package a

// FakeLedger records postings in memory; it passes
// ledgertest.LedgerTest. Capitalised because it lives under testsetup/a.
type FakeLedger struct {
	Posted []int64
}

// Post records cents.
func (f *FakeLedger) Post(cents int64) error {
	f.Posted = append(f.Posted, cents)
	return nil
}
```

### good/internal/testsetup/a/ledger_test.go

```go
package a_test

import (
	"testing"

	"github.com/gaqzi/bjornstack/guards/go/conv-double-names/good/internal/testsetup/a"
	"github.com/gaqzi/bjornstack/guards/go/conv-double-names/good/ledger"
	"github.com/gaqzi/bjornstack/guards/go/conv-double-names/good/ledger/ledgertest"
)

func TestFakeLedger(t *testing.T) {
	ledgertest.LedgerTest(t, func() ledger.Ledger { return &a.FakeLedger{} })
}
```

### good/ledger/ledger.go

```go
// Package ledger records postings.
package ledger

import "errors"

// Ledger posts an amount in cents.
type Ledger interface {
	Post(cents int64) error
}

// ErrClosed is returned by a closed ledger.
var ErrClosed = errors.New("ledger closed")
```

### good/ledger/ledgertest/ledgertest.go

```go
// Package ledgertest holds the Ledger compliance suite, published for
// implementations in other modules.
package ledgertest

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/guards/go/conv-double-names/good/ledger"
)

// LedgerTest runs the compliance suite against newLedger.
func LedgerTest(t *testing.T, newLedger func() ledger.Ledger) {
	t.Helper()
	t.Run("accepts a posting", func(t *testing.T) {
		require.NoError(t, newLedger().Post(100), "expected the posting to be accepted")
	})
}
```
<!-- /generated:code-good -->

## Run notes

With `go run ./cmd/double-names -helpers=Seed ./bad/...` the `Seed`
line goes and the two double lines stay.

`go test -count=1 ./...` passes every package, the analyzer's included
(`ok  	github.com/gaqzi/bjornstack/guards/go/conv-double-names/analyzer`). The test data
covers the prefixes, near-miss names, `internal/testsetup/a`, a `<pkg>test` package
with a suite, a listed helper, an unlisted helper, a const, a `Test`
function with no `*testing.T`, and a bare `Test`.

In `good/`, `FakeLedger`
lives under `good/internal/testsetup/a` and passes `ledgertest.LedgerTest`, and the
stateless `stubLedger` stays unexported in `billing_test.go`.

## False positives and negatives

From `./double-names -test=false std` (after `go build -o
double-names ./cmd/double-names`), 117 reports, exit 3:

- False positive: `FakeP` in `internal/trace` is a domain name (a fake
  processor id in a trace), not a double; two reports. A production
  type whose real name starts with one of the four words is reported.
- The other 115 are the standard library's own `<pkg>test` packages,
  which publish helpers by design: `httptest` (10, `NewServer` among
  them), `iotest` (10), `fstest` (3), `synctest` (15) and others. Under
  the rule each is a helper for outside modules and goes in
  `-helpers`; the list grows with every such package.
- False negative: a double whose name does not say so
  (`InMemoryLedger`, `NopLedger`) passes. The convention is what makes
  the name carry the fact; nothing checks that a type is a double.
- False negative: an exported double in a `_test.go` file is not
  reported; go.md allows a double in the test file that uses it, and a
  test file's names are not importable by other packages anyway, apart
  from an external test package's.
- False negative: `-helpers` is one list for the whole run, so a name
  listed for one `<pkg>test` package is allowed in all of them.

## Cost and conflict

Cost: low, renames. Conflict: none.

## Tried / didn't work

- The first test data put the `Ledger` interface inside `ledgertest`,
  and the analyzer reported it ("Ledger exported from ledgertest"). That
  is the rule working: the interface belongs in the `ledger` package,
  and the test data was moved to match.
