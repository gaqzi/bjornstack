# conv-role-directives

Guards for the convention **v-role-directives**: a package says it is
an edge or a domain with `//bs:edge` or `//bs:domain` in its package doc
comment, and a type says it is a coordinator with `//bs:coordinator` (or
`//bs:coordinator handles-failure`) on its declaration. Six go/analysis
analyzers read the directives, one per catalog row the convention
unlocks, plus a `roles` analyzer that reads them and exports them as
facts.

Convention: `docs/guards/go-catalog.md`, section "Conventions that
unlock guards", subsection "v-role-directives" (rank 1). It is a
proposal the owner has not decided.

## Rules enforced

| Analyzer | Catalog row | Rule (path, heading) |
|---|---|---|
| `edgeverb` | c-err-edge-verb | `languages/go.md` err-wrap-verb and err-unwrap, "Go pitfalls" |
| `coordlogic` | c-coord-logic | `languages/go.md` coord-logic, "Unit tests and coordinators"; `tenets/compute-or-coordinate.md` |
| `coorddoubles` | c-coord-doubles (the doubled half) | `languages/go.md` coord-doubles and iface-consumer, "Unit tests and coordinators" / "Interfaces" |
| `coordglobals` | c-coord-globals | `languages/go.md` coord-globals, "Unit tests and coordinators" |
| `testhttp` | c-test-http | `languages/go.md` test-http, "Black-box tests"; `strategies/testing__contract.md` |
| `siblingdomains` | a-sibling-domains, with `//bs:domain` in place of its hand-kept list | `strategies/domain-first-packaging.md` no-sibling-domain-imports |

## What each reports

- `roles`: an unknown directive (`//bs:service`,
  `//bs:coordinator sometimes`), and a `//bs:` line that is in no
  package or type doc comment. A blank line between the directive and
  the declaration detaches it; this catches that.
- `edgeverb`: outside a `//bs:edge` package, `fmt.Errorf` passing an
  `error` to `%v` or `%s`. Inside one, an error passed to `%w` unless it
  is `ctx.Err()`, `context.Canceled` or `context.DeadlineExceeded`, and
  an `Unwrap` method on a type that implements `error`. Test files are
  skipped.
- `coordlogic`: in methods of a coordinator type, an `if` whose
  condition is not `<error> != nil`, `<error> == nil`, `ok` or `!ok`
  (with `handles-failure`: also `errors.Is`, `errors.As` and their
  negation), and every `switch`, type switch, `for` and `range`.
- `coordglobals`: in methods of a coordinator type, a reference to any
  package-level `var`, in any package, except names starting `Err` or
  `err` and values whose type comes from a metrics package (flag
  `-coordglobals.metrics`, default
  `expvar,github.com/prometheus/client_golang/prometheus`).
- `coorddoubles`: a coordinator's field whose type is not an interface,
  a func type or a basic type (a setting such as `string` or
  `time.Duration`). In test files, an argument to a coordinator's
  constructor (a `New*` function whose first result is a coordinator
  type, from this package or an imported one) that is not a func value,
  a value of a type declared in a `_test.go` file or a `test/a` package,
  `t.Context()`, or a basic-typed setting. `nil` is not a setting.
- `testhttp`: in a test package with no `test` path segment, a call to
  `httptest.NewServer`/`NewTLSServer`/`NewUnstartedServer` whose handler
  comes from the package under test. For the tests of a `//bs:edge`
  package: no httptest server or testcontainers call in any of that
  test package's files, and a test type that implements a non-empty
  interface the edge package declares (a hand-written imitation of the
  client it wraps).
- `siblingdomains`: a `//bs:domain` package importing another
  `//bs:domain` package.

## Protocol handoff

- **Convention:** Mark a package that talks to an outside system and
  translates its errors with `//bs:edge` in its package doc comment,
  and a domain package with `//bs:domain`. Mark a coordinator type with
  `//bs:coordinator` on its declaration, or
  `//bs:coordinator handles-failure` for a unit whose job is handling a
  failure; no blank line between the directive and the declaration.

  ```go
  // Package prices fetches prices from the outside price service.
  //
  //bs:edge
  package prices

  // Checkout prices an order.
  //
  //bs:coordinator
  type Checkout struct {
  	prices pricer                                // interface or func type
  	total  func(order.Order, map[string]int) int
  }
  ```

- **Rule ids:**
  - c-err-edge-verb: `languages/go.md` err-wrap-verb and err-unwrap §
    Go pitfalls; `strategies/failure-identity.md` translate-at-entry §
    Failure Identity.
  - c-coord-logic: `languages/go.md` coord-logic § Pattern mappings >
    Unit tests and coordinators; `tenets/compute-or-coordinate.md`
    logic-apart-from-collaborators and mapping-holds-no-business-rules §
    Compute or Coordinate; `strategies/testing__unit.md`
    classify-code-under-test § Unit Testing.
  - c-coord-doubles: `languages/go.md` coord-doubles and coord-inject §
    Pattern mappings > Unit tests and coordinators; iface-consumer §
    Pattern mappings > Interfaces; `strategies/testing__unit.md`
    double-every-collaborator, real-inputs-no-doubles and compare-output
    § Unit Testing.
  - c-coord-globals: `languages/go.md` coord-globals § Pattern mappings
    > Unit tests and coordinators.
  - c-test-http: `languages/go.md` test-http § Pattern mappings >
    Black-box tests; `strategies/testing__contract.md` (all steps) §
    Contract Testing.
  - a-sibling-domains: `languages/go.md` proto-packages § For the
    protocols; `strategies/domain-first-packaging.md`
    no-sibling-domain-imports § Domain-First Packaging (step 5); with
    `//bs:domain` the hand-kept domain list goes away.
- **Guard covers:**
  - c-err-edge-verb: the verb on every `fmt.Errorf` that passes an
    error, on both sides of the edge, the ctx-error exception, and
    `Unwrap` on error types at the edge.
  - c-coord-logic: every branch and loop in a coordinator's methods
    other than `err`/`ok` checks (and `errors.Is`/`As` for
    `handles-failure`).
  - c-coord-doubles: that a coordinator's fields are interfaces, func
    types or settings, and that its tests construct it only with
    doubles.
  - c-coord-globals: every package-level var a coordinator reads, minus
    sentinels and the configured metrics packages.
  - c-test-http: a unit test serving its own package's handler on a
    port; an edge whose tests start no test server or container; a test
    type imitating an interface the edge declares.
  - a-sibling-domains: all of it, for packages carrying the directive.
- **Protocol keeps:**
  - c-err-edge-verb: deciding which package is an edge (placing
    `//bs:edge`), and wrapping a caller-supplied collaborator's error
    with `%w` under a nolint that says why. Unguarded: format strings
    with explicit argument indexes, `*` widths or a non-constant format,
    `errors.Join` and custom wrapper types; an edge that is one function
    in a package that is not an edge, until the owner settles whether
    an edge is a package or a function (CONFLICTS.md C13).
  - c-coord-logic: deciding which type is a coordinator (placing the
    directive), whether it handles failures, and spotting a branch-free
    transform that still needs tests of its own.
  - c-coord-doubles: whether each double checks its arguments, and the
    fake-or-mock choice. Unguarded: a coordinator built in a test with
    a composite literal instead of `New*`.
  - c-coord-globals: placing the directive; nothing else.
  - c-test-http: placing `//bs:edge`; preferring a test server the
    service's authors provide. Unguarded: imitations of third-party
    clients, and an edge whose `foo_test` package does not import
    `foo`.
  - a-sibling-domains: placing `//bs:domain`; how two domains talk
    instead (shared interface or coordinating layer).

## Commands

```sh
go test ./analyzer/...
go run ./cmd/role-directives ./bad/...
go run ./cmd/role-directives ./good/...
```

`cmd/role-directives` is a multichecker over all seven analyzers, not a
singlechecker: the rows are separate analyzers so each has its own
`//nolint` id in golangci-lint (below).

Output on `bad/` (verbatim; `go run` exits 1, the checker exits 3):

```
/home/ba/workspace/bjornstack/.claude/worktrees/agent-a483995cfd45d0f98/examples/guards/conv-role-directives/bad/order/order.go:31:43: error passed with %v outside a //bs:edge package: wrap it with %w (edgeverb)
/home/ba/workspace/bjornstack/.claude/worktrees/agent-a483995cfd45d0f98/examples/guards/conv-role-directives/bad/prices/prices.go:36:45: error wrapped with %w in a //bs:edge package: translate it with %v, unless it is a ctx error or a caller-supplied collaborator's (edgeverb)
/home/ba/workspace/bjornstack/.claude/worktrees/agent-a483995cfd45d0f98/examples/guards/conv-role-directives/bad/prices/prices.go:52:22: error type *PriceError has an Unwrap method in a //bs:edge package: keep the outside message in Error() instead (edgeverb)
/home/ba/workspace/bjornstack/.claude/worktrees/agent-a483995cfd45d0f98/examples/guards/conv-role-directives/bad/checkout/checkout.go:41:2: loop in coordinator method Total: extract the transform into a collaborator (coordlogic)
/home/ba/workspace/bjornstack/.claude/worktrees/agent-a483995cfd45d0f98/examples/guards/conv-role-directives/bad/checkout/checkout.go:48:2: if in coordinator method Total branches on more than err or ok: extract the decision into a collaborator (coordlogic)
/home/ba/workspace/bjornstack/.claude/worktrees/agent-a483995cfd45d0f98/examples/guards/conv-role-directives/bad/checkout/checkout.go:49:20: coordinator method Total reads package-level var checkout.discountPercent: inject it as a collaborator or argument (coordglobals)
/home/ba/workspace/bjornstack/.claude/worktrees/agent-a483995cfd45d0f98/examples/guards/conv-role-directives/bad/checkout/checkout.go:27:2: coordinator Checkout field prices has concrete type *example.com/guards/conv-role-directives/bad/prices.Client: declare an interface or func type so tests can double it (coorddoubles)
/home/ba/workspace/bjornstack/.claude/worktrees/agent-a483995cfd45d0f98/examples/guards/conv-role-directives/bad/checkout/checkout_test.go:15:20: argument to coordinator constructor New is not a double: pass a func literal, a type declared in a _test.go file or test/a, or t.Context() (coorddoubles)
/home/ba/workspace/bjornstack/.claude/worktrees/agent-a483995cfd45d0f98/examples/guards/conv-role-directives/bad/prices/prices_test.go:4:9: tests of //bs:edge package prices start no httptest server or container: test it through the real client against a test server (testhttp)
/home/ba/workspace/bjornstack/.claude/worktrees/agent-a483995cfd45d0f98/examples/guards/conv-role-directives/bad/prices/prices_test.go:16:6: test type fakeDoer imitates prices.doer, the client the edge wraps: test through the real client against a test server (testhttp)
/home/ba/workspace/bjornstack/.claude/worktrees/agent-a483995cfd45d0f98/examples/guards/conv-role-directives/bad/web/web_test.go:15:9: unit test serves web's own handler with httptest: call ServeHTTP with httptest.NewRecorder (testhttp)
/home/ba/workspace/bjornstack/.claude/worktrees/agent-a483995cfd45d0f98/examples/guards/conv-role-directives/bad/checkout/checkout.go:12:2: domain package checkout imports domain package order: siblings never import each other (siblingdomains)
exit status 3
exit status 3
```

Output on `good/`: nothing, exit code 0.

`go test ./analyzer/...` prints
`ok  	example.com/guards/conv-role-directives/analyzer`. Removing the
`// want` on `testdata/src/shop/shop.go:8` made it fail with
"unexpected diagnostic: domain package shop imports domain package
order", so the tests pin the reports. The `roles` test also pins the
facts it exports (`// want Checkout:"coordinator"`,
`// want package:"role\\(edge,domain\\)"`).

`go vet -vettool=$(pwd)/role-directives ./bad/...` (the binary built
from `cmd/role-directives`) printed the same twelve reports with
relative paths, exit 1. That driver runs each package in its own
process and passes facts between them as files.

## Two facts settled by running them

- **The parser keeps `//bs:` lines in `ast.File.Doc`.** A scratch
  program parsing a file with `parser.ParseComments` printed
  `file.Doc.List=["// Package pgstore stores orders." "//" "//bs:edge"]`
  and `file.Doc.Text()="Package pgstore stores orders.\n"`: the
  directive is in `List`, and `Text()` drops it as it drops `//go:`
  lines. The same holds for `GenDecl.Doc` on a type
  (`["// Checkout does things." "//" "//bs:coordinator handles-failure"]`).
  Two traps: a directive followed by a blank line is in no `Doc` at all
  (`Detached: GenDecl.Doc=[]`), and inside a `type ( ... )` group it is
  on `TypeSpec.Doc`, not `GenDecl.Doc`. `roles` reads both and reports
  the detached case.
- **Package and object facts cross packages, standalone and in
  golangci-lint.** `siblingdomains` on `bad/checkout` needs `order`'s
  package fact, and `coorddoubles` on `checkout_test` needs the
  coordinator fact on `checkout.Checkout`. Both reports appear from
  `go run ./cmd/role-directives`, from `go vet -vettool`, and from the
  golangci-lint custom binary, including when it is run on
  `./bad/checkout/` alone (6 issues, the two cross-package ones among
  them), so the facts come from analysing the dependencies, not from
  both packages being in the run. One limit: a pass imports only facts
  of its own analyzer's `FactTypes` (see Tried / didn't work).

## Known false positives and negatives

- False negative, by the rule's own exception: a caller-supplied
  collaborator's error (an `io.Reader` passed in) is wrapped with `%w`
  at the edge; that needs `//nolint:edgeverb // <why>`, which only
  golangci-lint honours. The standalone checker has no suppression.
- False negative: `edgeverb` gives up on format strings with explicit
  argument indexes (`%[1]v`) or `*` widths, and on non-constant
  formats. `errors.Join` and custom wrapper types are not checked.
- False positive: `coordlogic` allows `ok` only under that name; a bool
  from a comma-ok read named `found` is reported. A transform with no
  branch that still needs tests of its own passes (stays judgment).
- False positive: `coordglobals` reports `os.Args`, `os.Stdout` and
  every other package-level var outside the metrics list, the logger in
  `slog.Default` included. A metrics library whose values are not of a
  named type from its own package is not recognised.
- `coorddoubles` treats any interface, func or basic-typed field as
  fine, so a `[]string` setting is reported (false positive) and an
  interface field filled with a production type at construction passes
  unless that happens in a test. A coordinator built with a composite
  literal instead of `New*` is not checked in tests.
- `coorddoubles` judges an argument by its static type: a variable of
  an interface type declared in production code is reported even when
  it holds a test double.
- `testhttp` finds the package under test of `foo_test` only when
  `foo_test` imports `foo`; otherwise neither edge check runs. The
  "starts a server" check is per test package: an edge whose external
  tests start a server but whose in-package tests do not is reported on
  the in-package ones. The imitation check covers only interfaces the
  edge package declares; an imitation of a third-party client
  interface, or of a concrete client by embedding, passes.
- The black-box path is any package path with a `test` segment, not
  only the module's root `test/`, because an analyzer does not know the
  module root; `.../cmd/test/...` would be treated as black-box.
- `siblingdomains` does not see a domain import reached through a
  non-domain package (that is allowed by the strategy too).

## Plugging into golangci-lint (module plugin system)

Tried, and it works, with one plugin per analyzer. The registration
package was added in a scratch copy (as on `guards/no-test-logic`) so
this example's layout matches the others:

```go
// Package plugin registers each v-role-directives analyzer as its own
// golangci-lint module plugin, so each has its own //nolint id.
package plugin

import (
	"github.com/golangci/plugin-module-register/register"
	"golang.org/x/tools/go/analysis"

	"example.com/guards/conv-role-directives/analyzer"
)

func init() {
	for _, a := range analyzer.All[1:] {
		register.Plugin(a.Name, func(any) (register.LinterPlugin, error) {
			return linter{a}, nil
		})
	}
}

type linter struct{ a *analysis.Analyzer }

func (l linter) BuildAnalyzers() ([]*analysis.Analyzer, error) {
	return []*analysis.Analyzer{l.a}, nil
}

func (linter) GetLoadMode() string {
	return register.LoadModeTypesInfo
}
```

`.custom-gcl.yml` (after `go get github.com/golangci/plugin-module-register@v0.1.2`):

```yaml
version: v2.16.0
name: gcl-custom
destination: ./bin
plugins:
  - module: example.com/guards/conv-role-directives
    import: example.com/guards/conv-role-directives/plugin
    path: .
```

`.golangci.yml`:

```yaml
version: "2"
linters:
  default: none
  enable: [edgeverb, coordlogic, coordglobals, coorddoubles, testhttp, siblingdomains]
  settings:
    custom:
      edgeverb: {type: module, description: c-err-edge-verb}
      coordlogic: {type: module, description: c-coord-logic}
      coordglobals: {type: module, description: c-coord-globals}
      coorddoubles: {type: module, description: c-coord-doubles}
      testhttp: {type: module, description: c-test-http}
      siblingdomains: {type: module, description: a-sibling-domains}
issues:
  max-same-issues: 0
  max-issues-per-linter: 0
```

`golangci-lint custom -v` built `bin/gcl-custom` in 53 seconds.
`bin/gcl-custom run --allow-parallel-runners ./bad/...` printed
(verbatim, exit 1):

```
bad/checkout/checkout.go:27:2: coordinator Checkout field prices has concrete type *example.com/guards/conv-role-directives/bad/prices.Client: declare an interface or func type so tests can double it (coorddoubles) (coorddoubles)
	prices *prices.Client
	^
bad/checkout/checkout_test.go:15:20: argument to coordinator constructor New is not a double: pass a func literal, a type declared in a _test.go file or test/a, or t.Context() (coorddoubles) (coorddoubles)
	c := checkout.New(prices.New(http.DefaultClient, "http://localhost:1"))
	                  ^
bad/checkout/checkout.go:49:20: coordinator method Total reads package-level var checkout.discountPercent: inject it as a collaborator or argument (coordglobals) (coordglobals)
		total -= total * discountPercent / 100
		                 ^
bad/checkout/checkout.go:41:2: loop in coordinator method Total: extract the transform into a collaborator (coordlogic) (coordlogic)
	for _, l := range o.Lines {
	^
bad/checkout/checkout.go:48:2: if in coordinator method Total branches on more than err or ok: extract the decision into a collaborator (coordlogic) (coordlogic)
	if total > 10000 {
	^
bad/order/order.go:31:43: error passed with %v outside a //bs:edge package: wrap it with %w (edgeverb) (edgeverb)
		return fmt.Errorf("order %s: %v", o.ID, ErrEmpty)
		                                        ^
bad/prices/prices.go:36:45: error wrapped with %w in a //bs:edge package: translate it with %v, unless it is a ctx error or a caller-supplied collaborator's (edgeverb) (edgeverb)
		return 0, fmt.Errorf("price %s: %w", sku, err)
		                                          ^
bad/prices/prices.go:52:22: error type *PriceError has an Unwrap method in a //bs:edge package: keep the outside message in Error() instead (edgeverb) (edgeverb)
func (e *PriceError) Unwrap() error { return e.cause }
                     ^
bad/checkout/checkout.go:12:2: domain package checkout imports domain package order: siblings never import each other (siblingdomains) (siblingdomains)
	"example.com/guards/conv-role-directives/bad/order"
	^
bad/prices/prices_test.go:4:9: tests of //bs:edge package prices start no httptest server or container: test it through the real client against a test server (testhttp) (testhttp)
package prices_test
        ^
bad/prices/prices_test.go:16:6: test type fakeDoer imitates prices.doer, the client the edge wraps: test through the real client against a test server (testhttp) (testhttp)
type fakeDoer struct{ price string }
     ^
bad/web/web_test.go:15:9: unit test serves web's own handler with httptest: call ServeHTTP with httptest.NewRecorder (testhttp) (testhttp)
	srv := httptest.NewServer(web.Handler{})
	       ^
12 issues:
* coorddoubles: 2
* coordglobals: 1
* coordlogic: 2
* edgeverb: 3
* siblingdomains: 1
* testhttp: 3
```

and on `./good/...`: `0 issues.`, exit 0. `--allow-parallel-runners`
was needed only because another golangci-lint run held the lock on this
machine at the time.

Adding `//nolint:edgeverb // trial` to `bad/order/order.go:31` dropped
that report (11 issues). Required analyzers (`roles`) need no
registration: golangci-lint runs them from `Requires`.

## Tried / didn't work

- Importing `roles`' facts from the check analyzers with
  `pass.ImportPackageFact` returned nothing: the first analysistest run
  reported every same-package diagnostic but neither cross-package one
  (`checkout.go:12` and `checkout_test.go:19` of the testdata as it was then missing). A pass only sees
  facts of its own analyzer's `FactTypes`. Fixed by having `roles` copy
  `pass.AllPackageFacts()` and `pass.AllObjectFacts()` into its result,
  which the other analyzers read through `ResultOf`.
- One plugin returning all seven analyzers (`register.Plugin("roledirectives", ...)`)
  also printed the twelve reports, but `//nolint:edgeverb` did not
  suppress anything: golangci-lint matches nolint ids against the
  plugin's linter name, so only `//nolint:roledirectives` worked, which
  silences every row at once. Registering each analyzer as its own
  plugin gives each its own id.
- The catalog's nolint id `edge-verb` cannot be used: an analyzer name
  must be a Go identifier, so it is `edgeverb`.
- analysistest checks each analyzer's `// want` lines against that
  analyzer only, so testdata packages shared between analyzers failed
  on the other analyzers' expectations; each analyzer has its own
  testdata packages.
