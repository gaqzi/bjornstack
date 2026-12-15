# conv-test-a-builders

Guards for the convention **v-test-a-builders**: shared builders live in
package `test/a`, each with `With*` methods and a `Modify` escape hatch,
and every builder declares its edge cases in one method named
`EdgeCases()`. Three go/analysis analyzers check the two catalog rows
it unlocks, on top of a `builders` analyzer that finds the builders of
a `test/a` package and exports them as a package fact.

Convention: `docs/guards/go-catalog.md`, section "Conventions that
unlock guards", subsection "Conventions already in go.md", entry
**v-test-a-builders** (rank 2). The only new part is the name
`EdgeCases()`. It is a proposal the owner has not decided.

## Rules enforced

| Analyzer | Catalog row | Rule (path, heading) |
|---|---|---|
| `wholevalue` | c-test-whole-value | `languages/go.md` test-whole-value, "Unit tests and coordinators"; `strategies/whole-object-assertion.md` step 2 for the float and func exception |
| `modifyfields` | c-builders-states (the `Modify` half) | `languages/go.md` builders-modify, "Test data builders" |
| `edgecases` | c-builders-states (the edge-case half) | `languages/go.md` builders-states, "Test data builders"; `strategies/test-data-builders.md` step 6 declare-edge-cases |

## What each reports

- `builders` (no reports): in a package whose path is `test/a` or ends
  in `/test/a`, a builder is a named type with a `Build()` method that
  takes nothing and returns one named type. It exports
  `builders(OrderBuilder->example.com/.../order.Order,...)` as a
  package fact, with each builder's method names.
- `edgecases`: a builder in a `test/a` package with no method named
  `EdgeCases`. The method's signature is not checked.
- `wholevalue`, in `_test.go` files: a composite literal, elided ones
  inside a slice included, of a type some imported `test/a` builder
  builds; and `require.Equal` or `assert.Equal` whose expected and
  actual arguments select the same field (`want.Total, got.Total`)
  unless the field is a func or a float.
- `modifyfields`, in `_test.go` files: an assignment `x.F = ...` (or
  `x.F.G = ...`) inside a func literal passed to a builder's `Modify`,
  where `F` is set that way in two or more `Test*` functions of the
  package and the builder has no `WithF` method. Every such assignment
  is reported.

## Protocol handoff

- **Convention:** Build test data only through the builders in package
  `test/a`, and compare whole values built from them. Give every
  builder an `EdgeCases()` method returning each edge case by name, and
  give a field a `With*` method once a second test sets it through
  `Modify`.

  ```go
  // test/a/order.go
  func Order() *OrderBuilder                                  { ... }
  func (b *OrderBuilder) WithNote(note string) *OrderBuilder   { ... }
  func (b *OrderBuilder) Modify(fns ...func(*order.Order)) *OrderBuilder { ... }
  func (b *OrderBuilder) NoLines() *OrderBuilder               { ... }
  func (b *OrderBuilder) EdgeCases() map[string]*OrderBuilder {
  	return map[string]*OrderBuilder{"NoLines": Order().NoLines()}
  }
  func (b *OrderBuilder) Build() order.Order { return b.o }
  ```

- **Rule ids:**
  - c-test-whole-value: `languages/go.md` test-whole-value § Pattern
    mappings > Unit tests and coordinators;
    `strategies/whole-object-assertion.md` (all steps; step 2
    deterministic-fields for the fallback) § Whole-Object Assertion;
    `strategies/test-data-builders.md` builders-for-input-and-expected
    § Test Data Builders.
  - c-builders-states: `languages/go.md` builders-modify and
    builders-states § Pattern mappings > Test data builders;
    `strategies/test-data-builders.md` named-modifiers,
    named-state-methods, declare-edge-cases § Test Data Builders.
- **Guard covers:**
  - c-test-whole-value: struct literals of any type `test/a` builds, in
    test files; `require.Equal`/`assert.Equal` on one field of two
    values, minus func and float fields.
  - c-builders-states: a builder without `EdgeCases()`; a field set
    through `Modify` in two tests of one package with no `With*`.
- **Protocol keeps:**
  - c-test-whole-value: the step 2 fallback (a field `Equal` cannot
    compare is checked alone, then copied into `want`), taken by nolint;
    comparing through locals, other testify functions (`EqualValues`,
    `Exactly`) or suite methods, which the guard does not see; building
    `want` from the same builder as the input (step 3); proving the
    default first (step 4).
  - c-builders-states: which multi-field states recur and get a named
    state method; what the edge cases are and that `EdgeCases()`
    returns them; a field set through `Modify` in tests of two
    different packages, through a named modifier function, or in a
    helper outside `Test*`.

## Commands

```sh
go test ./analyzer/...
go run ./cmd/test-a-builders ./bad/...
go run ./cmd/test-a-builders ./good/...
```

`cmd/test-a-builders` is a multichecker over the four analyzers, so each
row keeps its own analyzer name and, in golangci-lint, its own nolint id
(`../conv-role-directives/README.md` found that nolint matches the
plugin's name, so each analyzer is registered as its own plugin).

Output on `bad/` (verbatim; `go run` exits 1, the checker exits 3):

```
/home/ba/workspace/bjornstack/.claude/worktrees/agent-a483995cfd45d0f98/examples/guards/conv-test-a-builders/bad/test/a/line.go:8:6: builder LineBuilder has no EdgeCases() method: declare what is not the happy path (edgecases)
/home/ba/workspace/bjornstack/.claude/worktrees/agent-a483995cfd45d0f98/examples/guards/conv-test-a-builders/bad/order/order_test.go:15:7: struct literal of order.Order, which test/a builds: use a.Order() or add the With* method it lacks (wholevalue)
/home/ba/workspace/bjornstack/.claude/worktrees/agent-a483995cfd45d0f98/examples/guards/conv-test-a-builders/bad/order/order_test.go:15:54: struct literal of order.Line, which test/a builds: use a.Line() or add the With* method it lacks (wholevalue)
/home/ba/workspace/bjornstack/.claude/worktrees/agent-a483995cfd45d0f98/examples/guards/conv-test-a-builders/bad/order/order_test.go:20:2: Equal compares one field, Cents: compare the whole value built from the same builder (wholevalue)
/home/ba/workspace/bjornstack/.claude/worktrees/agent-a483995cfd45d0f98/examples/guards/conv-test-a-builders/bad/order/order_test.go:32:2: Equal compares one field, Gift: compare the whole value built from the same builder (wholevalue)
/home/ba/workspace/bjornstack/.claude/worktrees/agent-a483995cfd45d0f98/examples/guards/conv-test-a-builders/bad/order/order_test.go:27:47: field Note is set through OrderBuilder.Modify in 2 tests: add WithNote to the builder (modifyfields)
/home/ba/workspace/bjornstack/.claude/worktrees/agent-a483995cfd45d0f98/examples/guards/conv-test-a-builders/bad/order/order_test.go:28:66: field Note is set through OrderBuilder.Modify in 2 tests: add WithNote to the builder (modifyfields)
/home/ba/workspace/bjornstack/.claude/worktrees/agent-a483995cfd45d0f98/examples/guards/conv-test-a-builders/bad/order/order_test.go:36:47: field Note is set through OrderBuilder.Modify in 2 tests: add WithNote to the builder (modifyfields)
exit status 3
```

Output on `good/`: nothing, exit code 0. `good/` builds every value
through `test/a`, adds `WithNote`, compares whole values, and keeps one
`Modify` for a field set in one test only (`Discount`, a float checked
with `require.InDelta`).

`go test ./analyzer/...` prints
`ok  	example.com/guards/conv-test-a-builders/analyzer`. Removing the
`// want` on `testdata/src/modify/modify_test.go:19` made it fail with
"unexpected diagnostic: field Note is set through OrderBuilder.Modify
in 2 tests", so the tests pin the reports; the `builders` test pins the
exported fact.

`go vet -vettool=<binary from cmd/test-a-builders> ./bad/...` printed
the same eight reports, and on `./bad/order/` alone the four
`wholevalue` ones, so the builder fact reaches the test package from
`test/a` without `test/a` being in the run. The golangci-lint module
plugin was not rebuilt for this module; the conv-role-directives trial
showed facts crossing packages inside it.

## Known false positives and negatives

- False negative: `modifyfields` counts tests within one package only.
  go/analysis facts flow from a package to its importers, never between
  sibling test packages, so the same field set through `Modify` in one
  test in each of two packages passes. The catalog's "a script" over
  the whole module would catch it; an analyzer cannot.
- False negative: `modifyfields` sees only func literals passed straight
  to `Modify`; a named modifier function (`Modify(gift)`) is not read.
  Assignments in helpers outside `Test*` functions are not counted
  (`t.Run` callbacks sit inside their `Test*` and do count).
- False positive: `wholevalue` reports every literal of a built type in
  a test, the empty literal included, and a literal a double returns.
  The rule calls such a literal a smell; nolint is the escape where the
  builder really does not fit.
- `wholevalue` judges the field compare by syntax: `want.Total,
  got.Total` is reported, `want.Total, total` (a local holding the
  field) is not. Other testify functions (`EqualValues`, `Exactly`)
  and suite methods (`s.Equal`) are not checked.
- A builder is found by shape: any type in `test/a` with `Build()`
  returning a named type, so a helper there with such a method counts.
  A builder whose `Build` takes `*testing.T` (which b-builders-a
  rejects) is not seen at all.
- `edgecases` asks only for the method's presence; an `EdgeCases()`
  that returns nothing useful passes.

## Tried / didn't work

- Testdata packages shared between analyzers failed on each other's
  `// want` lines (analysistest checks only the analyzer under test),
  so each analyzer has its own testdata package (`facts/test/a`,
  `shop/test/a`, `shop`, `modify`).
- analysistest expects a package fact at the start of the package's
  first file in name order: with the want on `order.go` the test
  reported "unexpected fact" on `line.go:1:1`. The fact's testdata
  package therefore has one file.
- Not tried, ruled out by the go/analysis docs: an object fact on the
  built type. `ExportObjectFact` "panics ... if obj does not belong to
  the package being analyzed" (`go/analysis/analysis.go:149`, x/tools
  v0.53.0), and the built type lives in the domain package, not
  `test/a`. The fact is a package fact on `test/a` keyed by the built
  type's import path and name.
