# conv-errors-is-as

A whole-module script that reports an exported error identity no
caller handles. Catalog row `c-err-identity`, unlocked by convention
`v-errors-is-as` ("Conventions that unlock guards", rank 3), in
`docs/guards/go-catalog.md`.

## Convention

`languages/go.md`, rule **err-compare**, under "Go pitfalls": errors
are compared only through `errors.Is`, `errors.As` and
`errors.AsType`. That rule is already in go.md and already enforced
by `errorlint` (row `a-errorlint`, branch `guards/errorlint`), which
fails `==`, type assertions and type switches on errors. This
directory builds only the row the convention unlocks.

## Rule enforced

- `languages/go.md`, rule **err-identity**, under "Errors": a failure
  gets an identity (a sentinel or an `...Error` type) only when a
  caller handles it differently; "a test wanting to tell failures
  apart is not a reason", so test files do not count.
- `strategies/failure-identity.md`, step **give-failure-identity**.

## What it reports

Over every package the run loads, test files left out:

- an exported package-level `var Err...` whose type implements
  `error`, that no `errors.Is(err, X)` names as its target;
- an exported type named `...Error` that implements `error` (itself or
  through its pointer), that no `errors.As` target (`&v`, any depth of
  pointer) or `errors.AsType[T]` type argument names.

It is a script, not an analyzer: the callers live in packages that
import the one declaring the identity, and go/analysis facts flow only
from a package to its importers, never back. So `check.sh` runs a
go/packages program over the whole module at once.

## Protocol handoff

- **Convention:** Compare errors only through `errors.Is`, `errors.As`
  and `errors.AsType`, and name identities `Err...` and `...Error`, so
  that an exported identity no non-test caller names is one no caller
  handles.

  ```go
  var ErrNotFound = errors.New("not found") // in store

  if errors.Is(err, store.ErrNotFound) { ... } // in app, not a test
  ```

- **Rule ids:**
  - c-err-identity: `languages/go.md` err-identity § Pattern mappings >
    Errors; `strategies/failure-identity.md` give-failure-identity §
    Failure Identity.
- **Guard covers:**
  - c-err-identity: in an application module, an exported `Err...`
    sentinel or `...Error` type that no non-test `errors.Is`,
    `errors.As` or `errors.AsType` names.
- **Protocol keeps:**
  - c-err-identity: whether the caller that names an identity really
    handles it differently (one `errors.Is` anywhere clears it);
    libraries, whose callers are in other modules; identities named
    outside the `Err...`/`...Error` pattern; running it over the whole
    module, since it judges only what it loads.

## Commands

```sh
go test ./...
./check.sh ./bad/...
./check.sh ./good/...
```

Output on `bad/` (verbatim; exit code 1 from `check.sh`):

```
/home/ba/workspace/bjornstack/.claude/worktrees/agent-a289fac3d0e5bbf15/examples/guards/conv-errors-is-as/bad/store/store.go:18:5: store.ErrOutOfStock is an error identity that no errors.Is, errors.As or errors.AsType outside tests names; return it inline or handle it (err-identity)
/home/ba/workspace/bjornstack/.claude/worktrees/agent-a289fac3d0e5bbf15/examples/guards/conv-errors-is-as/bad/store/store.go:25:6: store.LimitError is an error identity that no errors.Is, errors.As or errors.AsType outside tests names; return it inline or handle it (err-identity)
exit status 1
```

`bad/store.ErrNotFound` passes: `bad/app` handles it with
`errors.Is`. `ErrOutOfStock` is named only by `require.ErrorIs` in a
test, which does not count.

Output on `good/`: nothing, exit code 0.

`go test ./...` prints `ok  	example.com/guards/conv-errors-is-as/identities`.
Renaming the `"AsType"` case in `identities/identities.go` made the
test fail with `store.QuotaError` as an extra finding, so the fixture
pins each of the three calls.

## Known false positives and negatives

- Application modules only, as the catalog says. A library's callers
  are in other modules, so every identity they handle is reported.
- The run judges only what it loads: `./check.sh ./store/...` without
  the callers reports every identity. Run it on `./...`.
- False positive: an identity handled only by a `==` comparison or a
  type switch is reported. errorlint fails those calls anyway, so the
  two guards together point at the same fix.
- False positive: an identity handled through a helper that wraps
  `errors.Is` (`isNotFound(err)` passing a variable, not the
  sentinel) is reported unless the sentinel itself is the argument
  somewhere.
- False negative: one `errors.Is` anywhere in non-test code clears the
  identity, even in the package that declares it, and even when that
  code does nothing different. Whether the caller really handles it
  differently stays judgment.
- False negative: an exported identity with another name
  (`var NotFound = errors.New(...)`, `type Failure struct`) is not
  seen. go.md's naming (`Err...`, `...Error`) is what makes the set
  findable.

## Tried / didn't work

- A go/analysis analyzer: it sees one package and its dependencies,
  but the uses of `store.ErrNotFound` are in `app`, which imports
  `store`. Facts cannot carry them back, so no analyzer can decide
  this; the check needs the whole module in one run.
- Matching objects by pointer across packages was avoided: the tool
  keys an identity by `pkgpath.Name`, so it does not depend on
  go/packages sharing one `types.Object` between a package and its
  importers.
