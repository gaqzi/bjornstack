# conv-external-tests

A script that reports an exported function only tests reach. Catalog
row `c-export-for-test`, unlocked by convention `v-external-tests`
("Conventions that unlock guards", rank 4), in
`docs/guards/go-catalog.md`.

## Convention

`languages/go.md`, rule **test-pkg**, under "Packages and layout":
tests are in `package foo_test`, `export_test.go` included. That rule
is already in go.md and already enforced by `testpackage` (row
`a-test-pkg`, branch `guards/testpackage`). This directory builds only
the row the convention unlocks: with no test inside the package, a
test can call only exports, so an export that only tests call was
exported for them.

## Rule enforced

- `languages/go.md`, rule **pkg-internal**, under "Packages and
  layout": "When a caller or a test needs an unexported detail,
  reshape the boundary or move the detail into an `internal/`
  sub-package; never export it for the test."
- `strategies/intentionally-public.md`, step
  **unexported-need-is-signal**.

## What it reports

`check.sh` builds `deadcode` (golang.org/x/tools v0.53.0, a `tool`
directive in `go.mod`) and runs it twice over the packages given:
once from the module's `main` packages, once with `-test` so tests are
roots too. A function in the first list but not the second is reached
only by a test; it is reported when its name, after the last dot, is
exported (`Discount`, `Cart.Lines`).

## Protocol handoff

- **Convention:** Put every test in `package foo_test`, `export_test.go`
  included, so a test can call only exports, and an export that only
  tests reach was exported for them.

  ```go
  // cart_test.go
  package cart_test
  ```

- **Rule ids:**
  - c-export-for-test: `languages/go.md` pkg-internal § Pattern
    mappings > Packages and layout; `strategies/intentionally-public.md`
    unexported-need-is-signal § Intentionally Public.
- **Guard covers:**
  - c-export-for-test: in an application module, an exported function
    or method that tests reach and the module's `main` packages do not.
- **Protocol keeps:**
  - c-export-for-test: libraries, whose callers are in other modules;
    exported types, variables, constants and fields; an export `main`
    reaches by any path, or through an interface; an export reached
    only by a `<pkg>test` suite or a `test/a` builder before its
    production caller ships.

## Commands

```sh
go test ./...
./check.sh ./bad/...
./check.sh ./good/...
```

Output on `bad/` (verbatim; exit code 1):

```
bad/cart/cart.go:29:16: Cart.Lines is exported, but only tests reach it; reshape the boundary or move it into an internal/ package (pkg-internal)
bad/cart/cart.go:35:6: Discount is exported, but only tests reach it; reshape the boundary or move it into an internal/ package (pkg-internal)
```

Output on `good/`: nothing, exit code 0.

`go test ./...` runs `check_test.go`, which runs the script on both
directories and compares its output and exit code:
`ok  	example.com/guards/conv-external-tests	63.572s`. The script is
slow: one run of `deadcode -test` on `bad/` took 18 s of wall time,
most of it loading the standard library from source.

## Known false positives and negatives

- Application modules only, as the catalog says: a library's exports
  are for callers in other modules, so every one its own `main` (if
  any) does not reach is reported. With no `main` package at all,
  deadcode reports nothing.
- Functions and methods only. An exported type, variable, constant or
  struct field exported for a test is not seen: deadcode reports
  functions.
- False negative: an export that `main` reaches through any path,
  even one a test exercises in a way production never does, passes.
- False negative: an exported function that neither `main` nor a test
  reaches is dead code, in both lists, and passes here.
- False positive: an export called only from a test of another package
  that legitimately builds on it (a `<pkg>test` compliance suite or a
  `test/a` builder) while `main` does not reach it yet. Ship the
  caller first, or move the export.
- An exported method on an unexported type counts as exported.
- deadcode uses Rapid Type Analysis, which (by its documentation)
  over-approximates calls through interfaces: a method reachable only through an interface
  `main` uses is reachable, not reported.

## Tried / didn't work

- The first `deadcode -test` run failed with "missing go.sum entry for
  module providing package go.yaml.in/yaml/v3 (imported by
  github.com/stretchr/testify/assert/yaml)": `-test` loads the test
  files, and so their dependencies, which the run without it never
  needs. `go mod tidy` fixed it; a target module needs a tidy go.sum.
- Not tried: `go run golang.org/x/tools/cmd/deadcode@v0.53.0` from the
  target module. The script builds the tool from this module's `tool`
  directive to a temp dir instead, so it needs no network once this
  module's dependencies are in the cache, and runs it where it was
  called so the patterns stay the caller's.
