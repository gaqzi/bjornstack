# conv-double-names

The guard that convention **v-double-names** unlocks: a go/analysis
analyzer that reports a test double exported from production code, and
a `<pkg>test` package that exports more than its compliance suite and
the helpers it publishes. Convention rank 22 in "Conventions that
unlock guards", `docs/guards/go-catalog.md`; it unlocks row
`c-doubles-home`, the half "No production package exports a test
double".

## The convention

A test double's type name starts `fake`, `stub`, `spy` or `mock`
(capitalised only under `test/a`).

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
  does not end in `/test/a`. `Faker`, `Mockingbird` and `Spyglass` do
  not match.
- In a package whose name ends in `test` (`ledgertest`), any exported
  top-level name other than a function named `<Iface>Test` whose first
  parameter is `*testing.T`, and the names given to
  `-helpers=Name,Name` (the helpers published for outside modules).

## Protocol handoff

- **Convention:** Start a test double's type name with `fake`, `stub`,
  `spy` or `mock`, capitalised only for a shared double under
  `test/a`. A `<pkg>test` package exports only its `<Iface>Test`
  suites and the helpers it publishes for outside modules.

  ```go
  // billing_test.go
  type stubLedger struct{ post func(Entry) error }

  // test/a/ledger.go
  type FakeLedger struct{ entries []Entry }
  ```

- **Rule ids:**
  - c-doubles-home: `languages/go.md` doubles-home § Pattern mappings >
    Unit tests and coordinators.
- **Guard covers:**
  - c-doubles-home: the half "No production package exports a test
    double": an exported name with a double's prefix in a non-test
    file outside `test/a`, and any export of a `<pkg>test` package but
    its suites and the listed helpers.
- **Protocol keeps:**
  - c-doubles-home: where a stateful double lives and when it moves to
    `test/a`; naming a double as one (a double named `InMemoryLedger`
    passes); which helpers a `<pkg>test` package publishes, kept in
    `-helpers`, one list for the whole run.

## Commands

Run from this directory:

```sh
go test ./analyzer/...
go run ./cmd/double-names ./bad/...
go run ./cmd/double-names ./good/...
go test -count=1 ./...
```

Output on `bad/` (verbatim; exit code 1 from `go run`, the analyzer
exits 3):

```
/home/ba/workspace/bjornstack/.claude/worktrees/agent-af9cff42238e9da21/examples/guards/conv-double-names/bad/ledger/ledger.go:17:6: FakeLedger is a test double exported from production code: keep it unexported in the test file that uses it, or move it to test/a (v-double-names)
/home/ba/workspace/bjornstack/.claude/worktrees/agent-af9cff42238e9da21/examples/guards/conv-double-names/bad/ledger/ledgertest/ledgertest.go:21:6: StubLedger is a test double exported from production code: keep it unexported in the test file that uses it, or move it to test/a (v-double-names)
/home/ba/workspace/bjornstack/.claude/worktrees/agent-af9cff42238e9da21/examples/guards/conv-double-names/bad/ledger/ledgertest/ledgertest.go:29:6: Seed exported from ledgertest: a <pkg>test package exports only <Iface>Test suites and listed helpers (v-double-names)
exit status 3
```

With `go run ./cmd/double-names -helpers=Seed ./bad/...` the `Seed`
line goes and the two double lines stay.

Output on `good/`: nothing, exit code 0. In `good/`, `FakeLedger`
lives under `good/test/a` and passes `ledgertest.LedgerTest`, and the
stateless `stubLedger` stays unexported in `billing_test.go`.

`go test -count=1 ./...` passes every package, the analyzer's included
(`ok  	example.com/guards/conv-double-names/analyzer`). The test data
covers the prefixes, near-miss names, `test/a`, a `<pkg>test` package
with a suite, a listed helper, an unlisted helper, a const, a `Test`
function with no `*testing.T`, and a bare `Test`.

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
