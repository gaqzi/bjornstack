# test-names

A go/analysis analyzer that reports an outer test not named
`Test<Type>_<Method>` and a case name holding `/` or a non-printing
character. Catalog row `b-test-names`, build order 27, in
`docs/guards/go-catalog.md`.

## Rule enforced

`languages/go.md`, rule **test-names**, under "Unit tests and
coordinators": name the outer test `Test<Type>_<Method>`, name each
`t.Run` case as a sentence, and keep `/`, which splits a `-run` filter,
and non-printing characters out of case names.

## What it reports

In `_test.go` files only:

- A top-level `func TestXxx(t *testing.T)` whose name does not match
  `^Test[A-Z][A-Za-z0-9]*(_[A-Z][A-Za-z0-9]*)?$` (the catalog row's
  pattern). `TestMain`, benchmarks and fuzz tests are not judged.
- A constant string passed as the first argument to `Run` on a
  `*testing.T`, or set as the `name` field of a composite literal (the
  table-case convention), that holds `/` or a rune for which
  `unicode.IsPrint` is false. Named constants count; a name built at
  run time is not judged.

## Protocol handoff

- **Rule ids:**
  - b-test-names: `languages/go.md` test-names § Pattern mappings > Unit
    tests and coordinators.
- **Guard covers:**
  - b-test-names: an outer test name that does not match
    `Test<Type>_<Method>` or `Test<Name>`; a constant `t.Run` name or
    table `name` field holding `/` or a non-printing character.
- **Protocol keeps:**
  - b-test-names: whether a `TestTotal` tests a plain function or a
    method whose type was left out; tests of unexported methods, by
    nolint; case names built at run time and `b.Run` names; whether a
    case name is a sentence (c-test-case-names).

## Commands

```sh
go test ./analyzer/...
go run ./cmd/test-names ./bad/...
go run ./cmd/test-names ./good/...
```

Output on `bad/` (verbatim; exit code 1 from `go run`, the analyzer
exits 3):

```
/home/ba/workspace/bjornstack/.claude/worktrees/agent-a483e042216e36fd9/examples/guards/test-names/bad/cart_test.go:35:6: test TestCart_total is not named Test<Type>_<Method> (test-names)
/home/ba/workspace/bjornstack/.claude/worktrees/agent-a483e042216e36fd9/examples/guards/test-names/bad/cart_test.go:22:10: case name "one item/no discount" holds '/', which splits a -run filter (test-names)
/home/ba/workspace/bjornstack/.claude/worktrees/agent-a483e042216e36fd9/examples/guards/test-names/bad/cart_test.go:36:8: case name "sum 1+1/2" holds '/', which splits a -run filter (test-names)
exit status 3
```

Output on `good/`: nothing, exit code 0.

`go test ./analyzer/...` prints `ok  	example.com/guards/test-names/analyzer`.

Why `/` matters, seen on `bad/`: `go test -run 'TestTotal/^one_item$' -v`
runs `TestTotal/one_item/no_discount`, because `-run` reads the `/` in
the case name as a nesting level.

On the standard library (`go build -o testnames ./cmd/test-names &&
./testnames net/http`) it reports 22 outer tests and no case names:
a lower-case suffix (`TestClientRedirectEatsBody_h1`), a digit starting
a name part (`TestH2_204NoBody`, `Test304Responses`), or more than
one underscore (`TestAutomaticHTTP2_Serve_NoTLSConfig`). On `strings`, `sort` and `encoding/json`
(about 300 test functions) it reports nothing: they use `TestXxx`
without an underscore, which the pattern accepts.

## Known false positives and negatives

- False negative: `TestTotal` passes. The pattern cannot tell a test
  of a type's method left unnamed from a test of a plain function
  `Total`, which the rule's `Test<Type>_<Method>` form does not cover
  (catalog "med"). `bad/cart_test.go` keeps such a test to show it.
- False positive: a test of an unexported method, `TestCart_total`,
  is reported; the pattern requires an upper-case method. In an
  `internal/` package that tests unexported code, this needs a
  `//nolint:testnames // <why>` once plugged into golangci-lint.
- False positive: a `name` field in any composite literal in a test
  file is judged, not only a table case, so test data such as
  `User{name: "a/b"}` is reported.
- Not seen: case names built at run time (`fmt.Sprintf`), and
  `b.Run`/`f.Fuzz` names.
- The analyzer does not judge whether a case name is a sentence; that
  half stays with review.

## Plugging into golangci-lint (module plugin system)

Same as the trial recorded on branch `guards/no-test-logic`
(`examples/guards/no-test-logic/README.md`): add `plugin/plugin.go`
calling `register.Plugin("testnames", New)`, list the module in
`.custom-gcl.yml`, enable `testnames` under `linters.settings.custom`.
Not run for this analyzer.

## Tried / didn't work

- A `TestHelperNotATest(t *testing.T, n int)` in the analysistest data
  to prove the signature check: the package then fails to type-check
  as a test (`wrong signature for TestHelperNotATest`), so analysistest
  skips it. Such a function cannot exist in a test file at all; the
  case was dropped.
- Resolving `TestX_Y` against the package (X a type, Y its method)
  would catch `TestTotal` and misnamed types, but reports every
  scenario test such as `TestCheckout_EndToEnd` and the `net/http` tests
  above; kept to the catalog's pattern.
