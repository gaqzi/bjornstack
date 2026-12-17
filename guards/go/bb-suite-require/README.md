# bb-suite-require

A go/analysis analyzer, `bbsuiterequire`, that reports a testify suite
assertion not made through `s.Require()`: `s.Equal(...)`,
`s.NoError(...)` and the rest, and `s.Assert().X(...)`. Catalog row
`b-bb-suite-require`, build order 27, in `guards/go/catalog.md`. It is
built into the multichecker (`guards/go/multichecker`) and runnable
alone from `cmd/bb-suite-require`.

It was ported from a gocritic ruleguard rules file: gocritic's
ruleguard cost about two minutes per edit on a real repository. Report
texts and the rule id are unchanged.

Files:

- `bbsuiterequire/bbsuiterequire.go`: the analyzer, with its
  analysistest tests and `bbsuiterequire/testdata/`.
- `cmd/bb-suite-require/`: the analyzer as a command.
- `bad/`, `good/`: the examples.

## Rule enforced

`languages/go.md`, rule **bb-infra**, under "Black-box tests": a
testify suite is used only for shared infrastructure, and "its
assertions go through `s.Require()`, since `s.Equal` and the like
behave like `assert`".

## What it reports

On any value whose type implements `suite.TestingSuite` (so any
`*XxxSuite` embedding `suite.Suite`), in any file:

- `$s.Assert().$m(...)`;
- `$s.$m(...)` where `$m` is one of the 76 methods `suite.Suite`
  promotes from `*assert.Assertions` in testify v1.12.1 (`Equal`,
  `NoError`, `Len`, ...), or its `f` form (`Equalf`).

`s.Require().Equal(...)`, `s.T()`, `s.Run(...)` and the suite's own
helpers are not reported (`good/store_test.go` calls `s.writeNote`).

## Protocol handoff

- **Rule ids:**
  - b-bb-suite-require: `languages/go.md` bb-infra § Pattern mappings >
    Black-box tests.
- **Guard covers:**
  - b-bb-suite-require: on any value implementing
    `suite.TestingSuite`, `s.Assert().X(...)` and every assertion
    method `suite.Suite` promotes from `*assert.Assertions` (testify
    v1.12.1), `f` forms included.
- **Protocol keeps:**
  - b-bb-suite-require: assertions through a saved `s.Assert()` value
    or `assert.X(s.T(), ...)` (testifylint `require-error` catches the
    error ones); assertions added after testify v1.12.1 until the list
    is updated; that the suite holds only shared infrastructure, the
    rest of bb-infra.

## Commands

From this directory:

```sh
go build -o bb-suite-require ./cmd/bb-suite-require
./bb-suite-require ./bad/...
./bb-suite-require ./good/...
```

The multichecker runs it too: `go vet -vettool=guards/go/bin/guards ./...`.

Output on `bad/` (the absolute path prefix is shortened to `bad/`):

```text
bad/store_test.go:28:2: b-bb-suite-require: assert through s.Require().NoError, since s.NoError behaves like assert (go.md bb-infra)
bad/store_test.go:31:2: b-bb-suite-require: assert through s.Require().NoError, not s.Assert() (go.md bb-infra)
bad/store_test.go:32:2: b-bb-suite-require: assert through s.Require().Equal, since s.Equal behaves like assert (go.md bb-infra)
bad/store_test.go:33:2: b-bb-suite-require: assert through s.Require().Lenf, since s.Lenf behaves like assert (go.md bb-infra)
exit=3
```

Output on `good/`:

```text
exit=0
```

## Known false positives and negatives

- False positive: a suite's own method that shares a name with an
  assertion (a helper named `Contains` or `Empty`) is reported.
- False negative: an assertion made through a value saved earlier,
  `a := s.Assert(); a.Equal(...)`, or through `assert.Equal(s.T(),
  ...)`, is not matched. testifylint `require-error` catches the
  error assertions of the latter form.
- False negative: a value (not pointer) receiver is checked as is, so a
  suite held by value is not reported: only `*XxxSuite` implements
  `suite.TestingSuite`.
- A receiver that is a call (`get().Equal(...)`, `s.child().Equal(...)`)
  is matched like any expression; the message uses its source text.
- The method list is copied from testify v1.12.1; an assertion added
  in a later testify is not reported until the list is updated.
- The analyzer has no per-line suppression; the rule id is at the
  start of each message.
- The suite interface is found among the package's imports of
  `github.com/stretchr/testify/suite`; a package that does not import
  it is not checked.

## Tried / didn't work

- testifylint `suite-extra-assert-call` with `mode: require`, which
  the catalog row says may already cover the rule: it does the
  opposite of what the rule wants. It asks for an explicit
  `s.Assert()`, and passes `s.Assert().NoError(err)`. Its output on
  this `bad/` with only that checker enabled (config passed with `-c`
  from outside the module; the `../../..` path prefix is shortened to
  `bad/`):

  ```text
  bad/store_test.go:28:2: suite-extra-assert-call: use an explicit s.Assert().NoError (testifylint)
  	s.NoError(err)
  	^
  bad/store_test.go:32:2: suite-extra-assert-call: use an explicit s.Assert().Equal (testifylint)
  	s.Equal("hello", string(got))
  	^
  bad/store_test.go:33:2: suite-extra-assert-call: use an explicit s.Assert().Lenf (testifylint)
  	s.Lenf(got, 5, "expected %d bytes", 5)
  	^
  3 issues:
  * testifylint: 3
  exit 1
  ```

- testifylint `require-error` alone reports `s.NoError(err)` and
  `s.Assert().NoError(err)` ("for error assertions use require"), but
  not `s.Equal` or `s.Lenf`: it covers only error assertions.
- Reporting every method call on a suite except a deny-list (`T`,
  `Require`, `Run`, setup and teardown hooks): not tried, chosen
  against, since every suite helper call would be reported.
