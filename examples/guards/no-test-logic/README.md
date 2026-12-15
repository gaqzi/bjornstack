# no-test-logic

A go/analysis analyzer that reports control flow in Go test bodies.
Catalog row `b-no-test-logic`, build order 12, in
`docs/guards/go-catalog.md`.

## Rule enforced

- `languages/go.md`, rule **no-test-logic**, under "Unit tests and
  coordinators": a test body's only loop is the `for` over a table's
  cases that calls `t.Run`; its `if` and `switch` move into an
  assertion function, and a `select` into a helper.
- `strategies/testing.md`, step 7 **no-test-logic**.
- `strategies/parameterized-test-structure.md`, step 4
  **one-test-body**.
- `tenets/fail-early-and-loud.md`, violation
  **hidden-test-control-flow**.

## What it reports

In `_test.go` files, inside `TestXxx(*testing.T)` and
`FuzzXxx(*testing.F)` bodies and inside every func literal passed to
`t.Run` from them (nested subtests too):

- `if`, `switch`, type `switch`, `select`;
- a `for` or `range` loop whose body does not call `t.Run` (or, in a
  fuzz test, `f.Add`).

It leaves alone: any other func literal (assertion functions stored in
a table case, doubles, the `f.Fuzz` property callback), named helpers,
`TestMain`, benchmarks (`for b.Loop()`), names such as `Testlowercase`
that `go test` does not run, and non-test files.

## Protocol handoff

- **Rule ids:**
  - b-no-test-logic: `languages/go.md` no-test-logic § Pattern mappings
    > Unit tests and coordinators; `strategies/testing.md` no-test-logic
    § Test Layer Selection; `strategies/parameterized-test-structure.md`
    one-test-body § Parameterized Test Structure;
    `tenets/fail-early-and-loud.md` hidden-test-control-flow § Fail
    Early and Loud.
- **Guard covers:**
  - b-no-test-logic: every `if`, `switch`, type `switch`, `select`, and
    every loop that does not call `t.Run` (or `f.Add`), in `TestXxx` and
    `FuzzXxx` bodies and the func literals passed to `t.Run`.
- **Protocol keeps:**
  - b-no-test-logic: branches hidden in named helpers or in func
    literals not passed to `t.Run` (`check := func() { if ... }`);
    subtests run through a wrapper such as a suite's `s.Run`, and suite
    methods, which are not checked; extra statements beside `t.Run` in a
    table loop; short circuits and map-index tricks that branch without
    a statement.

## Commands

```sh
go test ./analyzer/...
go run ./cmd/no-test-logic ./bad/...
go run ./cmd/no-test-logic ./good/...
```

Output on `bad/` (verbatim; exit code 1 from `go run`, the analyzer
exits 3):

```
/home/ba/workspace/bjornstack/.claude/worktrees/agent-ac354aefa6cb61250/examples/guards/no-test-logic/bad/price_test.go:25:4: if in a test body: move it into an assertion function (no-test-logic)
/home/ba/workspace/bjornstack/.claude/worktrees/agent-ac354aefa6cb61250/examples/guards/no-test-logic/bad/price_test.go:26:5: if in a test body: move it into an assertion function (no-test-logic)
/home/ba/workspace/bjornstack/.claude/worktrees/agent-ac354aefa6cb61250/examples/guards/no-test-logic/bad/price_test.go:31:4: if in a test body: move it into an assertion function (no-test-logic)
/home/ba/workspace/bjornstack/.claude/worktrees/agent-ac354aefa6cb61250/examples/guards/no-test-logic/bad/price_test.go:39:2: loop in a test body that does not call t.Run: only the table loop may loop (no-test-logic)
/home/ba/workspace/bjornstack/.claude/worktrees/agent-ac354aefa6cb61250/examples/guards/no-test-logic/bad/price_test.go:41:3: if in a test body: move it into an assertion function (no-test-logic)
/home/ba/workspace/bjornstack/.claude/worktrees/agent-ac354aefa6cb61250/examples/guards/no-test-logic/bad/price_test.go:44:3: switch in a test body: move it into an assertion function (no-test-logic)
exit status 3
```

Output on `good/`: nothing, exit code 0.

`go test ./analyzer/...` prints `ok  	example.com/guards/no-test-logic/analyzer`.
Removing one `// want` comment from `analyzer/testdata/src/a/a_test.go`
made it fail with "unexpected diagnostic", so the test does pin the
reports.

## Known false positives and negatives

- False positive by design: `if err != nil { t.Fatal(err) }` in a test
  body is reported. The rule wants `require.NoError`.
- False positive: a test that is not table-driven and loops for a real
  reason (a retry around an eventually-consistent read) is reported;
  the rule sends that loop to a helper such as `require.Eventually`.
- False negative: logic in a named helper or in any func literal not
  passed to `t.Run` is never checked, so a test can hide its branch in
  `check := func() { if ... }` and call it. go.md treats helpers as
  infrastructure, so this is the rule's line, but a reviewer still
  has to look at such literals.
- False negative: `t.Run` called through a wrapper (`s.Run` on a
  testify suite, a project's `run(t, ...)`) is not recognised as a
  subtest, so its body is not checked. Suite methods (`func (s *S)
  TestX()`) are not checked at all.
- A table loop passes if its body calls `t.Run` anywhere, even with
  other statements around the call.
- Ternary-like expressions (`map[bool]string{...}[cond]`) and short
  circuits (`ok && t.Fail()`) are not control flow statements and pass.

## Plugging into golangci-lint (module plugin system)

Tried, and it works. Add a registration package to this module (kept
out of this example so its layout matches the other guards; the trial
added it in a scratch copy):

```go
// plugin/plugin.go
package plugin

import (
	"github.com/golangci/plugin-module-register/register"
	"golang.org/x/tools/go/analysis"

	"example.com/guards/no-test-logic/analyzer"
)

func init() {
	register.Plugin("notestlogic", New)
}

func New(any) (register.LinterPlugin, error) {
	return linter{}, nil
}

type linter struct{}

func (linter) BuildAnalyzers() ([]*analysis.Analyzer, error) {
	return []*analysis.Analyzer{analyzer.Analyzer}, nil
}

func (linter) GetLoadMode() string {
	return register.LoadModeTypesInfo
}
```

`.custom-gcl.yml` next to it (`go get
github.com/golangci/plugin-module-register@v0.1.2` first):

```yaml
version: v2.16.0
name: gcl-custom
destination: ./bin
plugins:
  - module: example.com/guards/no-test-logic
    import: example.com/guards/no-test-logic/plugin
    path: .
```

`.golangci.yml`:

```yaml
version: "2"
linters:
  default: none
  enable:
    - notestlogic
  settings:
    custom:
      notestlogic:
        type: module
        description: Reports control flow in test bodies (languages/go.md no-test-logic)
```

`golangci-lint custom -v` cloned golangci-lint v2.16.0, added the
import and a replace directive, and built `bin/gcl-custom` in about
40 seconds. `bin/gcl-custom run ./bad/...` then printed (verbatim,
exit 1):

```
bad/price_test.go:25:4: if in a test body: move it into an assertion function (no-test-logic) (notestlogic)
			if tc.wantErr {
			^
bad/price_test.go:26:5: if in a test body: move it into an assertion function (no-test-logic) (notestlogic)
				if !errors.Is(err, bad.ErrNegative) {
				^
bad/price_test.go:31:4: if in a test body: move it into an assertion function (no-test-logic) (notestlogic)
			if got != tc.want {
			^
bad/price_test.go:39:2: loop in a test body that does not call t.Run: only the table loop may loop (no-test-logic) (notestlogic)
	for cents := range 100 {
	^
bad/price_test.go:44:3: switch in a test body: move it into an assertion function (no-test-logic) (notestlogic)
		switch {
		^
5 issues:
* notestlogic: 5
```

and on `./good/...`: `0 issues.`, exit 0.

Five, not six: golangci-lint's default `issues.max-same-issues: 3`
hides the fourth report with the same text (`bad/price_test.go:41`).
Set `max-same-issues: 0` to see every one.

## Tried / didn't work

- A separate plugin module that requires this one through a `replace`
  directive does not build: `golangci-lint custom` adds a replace only
  for the module named in `.custom-gcl.yml`, and a dependency's own
  replace directives are ignored, so `go mod tidy` tried to fetch
  `example.com/guards/no-test-logic` and got a 404. The registration
  package has to live in the analyzer's own module (or the analyzer
  module has to be fetchable).
- The analyzer's `Name` cannot be `no-test-logic`: go/analysis requires
  a Go identifier, so it is `notestlogic`, and so is the golangci-lint
  linter name and the `//nolint:notestlogic` id.
- `golangci-lint custom` failed at first under asdf with "No version is
  set for command go" when run in a directory with no `.tool-versions`;
  a `.tool-versions` holding `golang 1.27.5` fixed it.
