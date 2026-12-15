# conv-compliance-names

A whole-module script that reports an interface needing a compliance
suite that has none, and an implementation whose package tests never
run the suite. Catalog row `c-compliance-suite`, unlocked by
convention `v-compliance-names` ("Conventions that unlock guards",
rank 8), in `docs/guards/go-catalog.md`.

## Convention

`languages/go.md`, rule **compliance-suite**, under "Compliance
suites": the suite is `<Interface>Test(t, factory)` in the test-only
package `<pkg>test`; and rule **doubles-home**, under "Unit tests
and coordinators": a stateful double lives under `test/a`. Both are
already in go.md; no other guard branch checks them. The fixed names
make the suite and the doubles findable.

## Rule enforced

`languages/go.md`, rule **compliance-suite**: "When an interface has
two implementations, or one plus a stateful test double, write one
exported `<Interface>Test` ..." and "Each implementation wires its
factory in a thin test." (`strategies/compliance-test-suites.md`.)

## What it reports

Over every package the run loads, with tests:

- an exported interface with at least one method, declared outside a
  `<pkg>test` package and `test/a`, that has two implementations, or
  one and a type under `test/a`, when no package named
  `<pkg>test` (`<pkg>` being the interface's package name) declares
  `<Iface>Test`;
- when that suite exists, each implementation (the `test/a` double
  included) whose package's `_test.go` files, internal or external,
  never reference it.

An implementation is a named non-interface type, in any loaded package
but a `<pkg>test` one, whose value or pointer has the interface's
method set. A package counts as `<pkg>test` only when a loaded
package is named `<pkg>`, so `latest` is not one (fixture package
`latest`).

It is a script, not an analyzer, for the reason
`conv-errors-is-as` gives: the implementations import the
interface's package, and go/analysis facts flow only towards
importers.

## Protocol handoff

- **Convention:** When an interface has two implementations, or one
  and a stateful double under `test/a`, write its suite as
  `<Iface>Test(t, factory)` in the test-only package `<pkg>test`, and
  call it from a test in each implementation's package.

  ```go
  // ordertest/repository.go
  func RepositoryTest(t *testing.T, newRepo func(*testing.T) order.Repository)

  // file/file_test.go
  func TestRepository(t *testing.T) {
  	ordertest.RepositoryTest(t, newFileRepo)
  }
  ```

- **Rule ids:**
  - c-compliance-suite: `languages/go.md` compliance-suite § Pattern
    mappings > Compliance suites; `strategies/compliance-test-suites.md`
    (all steps) § Compliance Test Suites.
- **Guard covers:**
  - c-compliance-suite: an exported interface of the module with two
    implementations, or one and a `test/a` type, and no
    `<pkg>test.<Iface>Test`; an implementation whose package's tests
    never reference the suite.
- **Protocol keeps:**
  - c-compliance-suite: the scenarios and whether they cover the
    contract; implementation-specific tests apart from the suite;
    whether a type that only happens to have the method set, or a thin
    adapter, is an implementation; that the suite is called with the
    implementation's own factory (any reference passes); a double still
    in a `_test.go` file; interfaces from outside the module, such as
    `slog.Handler` with `testing/slogtest`.

## Commands

```sh
go test ./...
./check.sh ./bad/...
./check.sh ./good/...
```

Output on `bad/` (verbatim; exit code 1 from `check.sh`):

```
/home/ba/workspace/bjornstack/.claude/worktrees/agent-a289fac3d0e5bbf15/examples/guards/conv-compliance-names/bad/file/file.go:16:6: file.Repository implements order.Repository, but no test of package file calls ordertest.RepositoryTest (compliance-suite)
/home/ba/workspace/bjornstack/.claude/worktrees/agent-a289fac3d0e5bbf15/examples/guards/conv-compliance-names/bad/order/order.go:29:6: order.Notifier has 2 implementations (file.Notifier, memory.Notifier) but no ordertest.NotifierTest (compliance-suite)
exit status 1
```

Output on `good/`: nothing, exit code 0.

`go test ./...` prints `ok  	example.com/guards/conv-compliance-names/suites`.
Emptying the fixture's `test/a/a_test.go` made it fail with an extra
"a.Store implements store.Store, but no test of package a calls
storetest.StoreTest", so the double half is pinned.

## Known false positives and negatives

- False positive: structural typing counts every type that happens to
  have the method set. A one-method interface (`Notify(Order) error`,
  `String() string`) picks up unrelated types; the more methods, the
  fewer accidents.
- False positive: an implementation that is a thin adapter (a
  middleware wrapping another implementation) is held to the suite
  too. go.md does not exempt it, but a reader might.
- False positive: a double whose package (`test/a`) runs the suite
  from a test elsewhere, say in `<pkg>test`'s own tests, is reported;
  the check wants the call in the double's package's tests. go.md
  says a double moves to `test/a` "only after it passes that
  interface's compliance suite" without saying where that test lives,
  so this is this guard's reading.
- False negative: any reference to the suite in a test file counts,
  even one that passes another type's factory.
- False negative: a stateful double kept in a `_test.go` file (before
  it moves to `test/a`) is not loaded as a declaration, so "one
  implementation plus a double" is not seen until the double moves.
- False negative: interfaces from outside the module (`io.Reader`,
  `slog.Handler`) are not judged; go.md's `testing/slogtest` rule is
  not checked.
- Whether a suite's scenarios cover the contract stays judgment, as
  the catalog row says.

## Tried / didn't work

- The first fixture run failed on order alone: the test expected
  `a.Lonely, mem.Ticker`, and the tool listed implementations in
  go/packages' load order, which is not promised. The tool now sorts
  packages by import path first (so `mem.Ticker, a.Lonely`, as
  `.../mem` sorts before `.../test/a`), and the test expects that.
- The first draft, before any run, treated every package whose name
  ends in `test` as a suite package, which would drop `latest.Version`
  as an implementation. The check now asks for a loaded package named
  the prefix; the fixture's `latest` package pins it.
