# Go guard catalog

Epic: bs-n8et. This catalog sorts every rule in `tenets/`, `strategies/`
and `languages/go.md` (with the go-red, go-green and go-review skills,
which cite go.md rule ids) that a Go guard could enforce, into three
lists:

- **(a) install**: an existing tool does it today; the row names the
  linter and the setting.
- **(b) build**: we write it; the row names the mechanism and how it
  detects a violation.
- **(c) not mechanical**: one line on why.

Each (a) and (b) row is meant to brief one worker, who designs the guard
with the guard-designer skill (`guards/go/<name>.md`) and builds it on
its own branch with Go code that triggers it. Guard names are
lowercase-hyphenated so they double as `//nolint:<name>` ids.

Source column: `go.md` is `languages/go.md`, cited as rule id and line,
under the heading in brackets; `T:` is a tenet file under `tenets/`,
`S:` a strategy under `strategies/`, cited by step id or violation id.

Confidence: **high** means the mechanism matches the rule with rare false
positives; **med** means it matches most of the rule or needs project
config (package lists, paths); **low** means the option name or the fit
is unverified, or false positives are occasional.

Ground rules every row assumes:

- golangci-lint v2, one `.golangci.yml` at the module root (go.md
  tool-guards:68). Custom analyzers are written with `go/analysis` so
  they can be loaded as golangci-lint module plugins and later
  upstreamed (owner, bs-1y3 comment 2026-11-17).
- Black-box tests live in one known directory (root `test/`, bs-o3yj);
  several rows scope by that path.
- Linter names and options were checked on 2026-12-15 against the
  golangci-lint linter settings page and the testifylint, sloglint and
  usetesting READMEs, unless the row says "unverified". golangci-lint is
  not installed on this machine, so no row was run.

## (a) Installable today

| ID | Rule | Source | List | Mechanism and setting | Confidence |
|---|---|---|---|---|---|
| a-baseline | Finish criteria: gofmt clean, vet clean, tests pass, `-race` in CI | go.md tool-finish:61 [Tooling] | a | CI steps `test -z "$(gofmt -l .)"`, `go vet ./...`, `go test ./... -count=1`, `go test -race ./...` | high |
| a-golangci-core | The tool-guards set: errcheck, forcetypeassert, nilerr, govet, staticcheck, thelper, paralleltest, testifylint, revive, goimports | go.md tool-guards:68 [Tooling] | a | `.golangci.yml` `linters.enable` with those; goimports goes under `formatters.enable` in v2 | high |
| a-nolint-reason | A deviation from a rule names its reason and is scoped | T: practicality-beats-purity.md undocumented-deviation; guard-designer escape-hatch check | a | `nolintlint` with `require-explanation: true`, `require-specific: true`, `allow-unused: false` | high |
| a-stdversion | Use only the stdlib of the `go` directive's version | go.md go-version:54 [Tooling] | a | vet `stdversion` analyzer (`go vet ./...`; `go test` runs it from 1.27) | high |
| a-go-fix | New code uses the forms `go fix` modernizers write, minus `atomictypes` | go.md tool-guards:78, modern-forms:1307 [Go style] | a | `go fix -diff ./...` fails on any diff (bs-1y3), `-atomictypes=false`; alternative host: golangci-lint `modernize` linter | med (bs-1y3 settles the host) |
| a-testifylint | testify idioms: `(expected, actual)` order, `ErrorIs`/`ErrorAs`, require for errors, no require on another goroutine or in an HTTP handler | go.md testify-traps:1272, err-test-identity:339, test-require:98 [Go pitfalls] | a | `testifylint` with `enable-all: true`; `go-require` (goroutines and handlers), `expected-actual`, `error-is-as`, `error-nil`, `require-error`, `encoded-compare`, `suite-extra-assert-call` with `mode: require` (bb-infra:1032) | high (bs-nz3) |
| a-errorlint | Compare errors with `errors.Is`/`errors.As`, never `==`, type assertion or type switch | go.md err-compare:1215 [Go pitfalls]; S: failure-identity.md compare-identity-not-text | a | `errorlint` with `comparison: true`, `asserts: true`, `errorf: false` (errorf would demand `%w` at the edge, against err-wrap-verb) | high |
| a-errname | Sentinel named `Err...`, error type named `...Error` | go.md err-identity:300 [Errors] | a | `errname` (no settings) | high |
| a-wrapcheck | Wrap an error returned by another unit's public function | go.md err-wrap-where:324 [Errors] | a | `wrapcheck`; it flags unwrapped errors from other packages and interface methods, and leaves same-package helpers alone, as the rule does. `ignore-sigs` for `errors.Join` and the like (option names unverified) | med |
| a-errcheck | Check every returned error; `_` only with a stated reason | go.md err-check:1230 [Go pitfalls] | a | `errcheck` with `check-blank: true`; the reason goes in `//nolint:errcheck // <why>` (a-nolint-reason); do not enable the v2 `std-error-handling` exclusion preset, which hides `Close` | med (the bare `defer f.Close()` part is b-defer-close-written) |
| a-nilerr | Never return nil while holding a non-nil error | T: fail-early-and-loud.md silent-default-substitution | a | `nilerr` | high |
| a-forcetypeassert | No unchecked type assertion (a panic instead of a visible failure) | go.md tool-guards:68; T: fail-early-and-loud.md | a | `forcetypeassert` | high |
| a-deep-exit | Only `main` calls `os.Exit` or `log.Fatal`; library code never ends the program | go.md layout-cmd:162 [Packages and layout], fail-loud:853 | a | revive rule `deep-exit` | high |
| a-dot-import | No `import .`, test files included | go.md no-dot-import:1387 [Go style] | a | revive `dot-imports` with no `allowed-packages`, or staticcheck ST1001 with an empty `dot-import-whitelist` | high |
| a-ctx-first | ctx is the first parameter | go.md ctx-per-call:229 [Context] | a | revive `context-as-argument` | high |
| a-ctx-not-stored | ctx is never stored in a struct | go.md ctx-per-call:229 [Context] | a | `containedctx`; the one allowed case (a per-call adapter) takes `//nolint:containedctx // <why>` | high |
| a-ctx-key-type | A ctx value's key is not a built-in type | go.md ctx-scope:246 [Context] | a | staticcheck SA1029 and revive `context-keys-type`; the "unexported key type" half is b-ctx-key-unexported | high |
| a-ctx-todo | `context.TODO()` never ships | go.md ctx-sources:266 [Context] | a | `forbidigo` pattern `^context\.TODO$` with `analyze-types: true` | high |
| a-test-ctx | Tests take ctx from `t.Context()`, not `Background`/`TODO` | go.md test-ctx:614 [Unit tests and coordinators], ctx-sources:266 | a | `usetesting` with `context-background: true`, `context-todo: true` (defaults disagree between README and CLI help: set them explicitly) | high |
| a-handler-req-ctx | Handler tests build requests with `httptest.NewRequestWithContext(t.Context(), ...)` | go.md test-ctx:614, test-http:1045 | a | `forbidigo` `^httptest\.NewRequest$` | high |
| a-no-os-chdir | No test calls `os.Chdir`; process-wide changes go through `t.Setenv`/`t.Chdir` | go.md test-isolation:627 | a | `usetesting` `os-chdir: true`, `os-setenv: true`; plus `forbidigo` `^os\.Chdir$` scoped to `_test.go` | high |
| a-no-real-clock | No code under test calls `time.Now`, `time.Since`, `time.Until`; only the clock implementation does | go.md clock-inject:411 [Time]; S: time-in-tests.md clock-in-coordination-only | a | `forbidigo` `^time\.(Now|Since|Until)$` with `analyze-types: true`, excluded for the clock package by path in `linters.exclusions.rules` | high (one path exclusion per project) |
| a-no-sleep-in-tests | No test waits with `time.Sleep` | go.md clock-inject:411, test-eventually:667 | a | `forbidigo` `^time\.Sleep$`, exclusion rule so it applies only to `_test.go` | high |
| a-no-testing-testing | Production code never branches on `testing.Testing()` | go.md bb-setup:1022 [Black-box tests] | a | `forbidigo` `^testing\.Testing$` excluded for `_test.go` | high |
| a-slog-only | Log through slog from ctx, never `fmt.Println`, `log.Printf` or the global slog logger | go.md log-style:1347 [Go style], ctx-scope:246 | a | `forbidigo` `^fmt\.Print`, `^log\.(Print|Fatal|Panic)`, `^slog\.Default$`; `sloglint` `no-global: all`, `context: all` | high |
| a-slog-static-msg | A log message is a fixed string; values go in attributes | go.md log-style:1347 | a | `sloglint` `static-msg: true`, `no-raw-keys` optional | high |
| a-no-errors-unwrap | Don't inspect a chain with `errors.Unwrap` | go.md err-compare:1215 | a | `forbidigo` `^errors\.Unwrap$` | high |
| a-no-equalerror | Tests never compare an error's whole text | go.md err-test-identity:339 [Errors] | a | `forbidigo` `^(require|assert)\.EqualError(f)?$`; the `require.Equal(t, ..., err.Error())` form is b-err-text-compare | high |
| a-test-pkg | Tests are in `package foo_test`, `export_test.go` included | go.md test-pkg:184 [Packages and layout]; S: public-api-surface-testing.md tests-outside-package | a | `testpackage` with `skip-regexp: '^$'` so `export_test.go` and `internal_test.go` are not skipped (default skips them) | high (option name from memory) |
| a-thelper | `t.Helper()` first in a helper | go.md test-helper:568 | a | `thelper` with `t: {first: true, begin: true, name: true}`; also `suite-thelper` in testifylint | med (thelper fires on any func taking `*testing.T`, which go.md also wants: a helper that cannot fail takes no `t`) |
| a-paralleltest-bb | Black-box tests and their subtests call `t.Parallel()` | go.md test-isolation:627; S: isolated-test-execution.md validate-parallel-safety | a | `paralleltest` and `tparallel`, enabled only for the black-box test path via exclusion rules (bs-o3yj) | med (waits on bs-o3yj) |
| a-shuffle | Tests pass in any order and in parallel | S: isolated-test-execution.md validate-parallel-safety; T: no-shared-fate.md shared-state-between-tests | a | CI `go test -race -shuffle=on -count=2 ./...` | high |
| a-no-test-init | Test files have no `init` | go.md test-isolation:627 | a | `gochecknoinits`, exclusion rule limiting it to `_test.go` (or project-wide, which go.md goroutines:1334 also wants) | high |
| a-test-globals | No package-level setup in test files outside `TestMain` | go.md test-isolation:627 | a | `gochecknoglobals` on `_test.go` only; it already allows `errX = errors.New` vars such as `errUnexpectedCall` | low (fires on literal tables kept at package level) |
| a-no-gocmp-prod | Production code never imports go-cmp; tests use it only for protobuf | go.md test-protobuf:109 [Tooling], err-equate-errors:1210 | a | `depguard` rule `files: ["!$test"]`, `deny: github.com/google/go-cmp`; also deny `github.com/google/go-cmp/cmp/cmpopts` in tests | high |
| a-new-stdlib | On go ≥1.27 new code uses `encoding/json/v2` and stdlib `uuid`; recorded old forms stay | go.md new-stdlib:125, old-forms:1072 [Old forms]; S: recorded-old-forms.md old-form-follows-record | a | `depguard` deny `encoding/json`, `github.com/google/uuid`, `github.com/gofrs/uuid`, with `files` allow-lists for the packages `.bjornstack/conventions.md` records | med (the allow-list is kept by hand; b-old-forms-sync generates it) |
| a-typed-atomics | New code uses typed atomics, not untyped `sync/atomic` functions | go.md old-forms:1072 | a | `forbidigo` `^atomic\.(Add|Load|Store|Swap|CompareAndSwap)` with `analyze-types: true`, path exclusions for recorded old forms | med |
| a-bb-no-prod-import | Black-box tests import no production package | go.md bb-package:1006 [Black-box tests]; S: testing__black-box-integration.md enter-through-public-interface | a | `depguard` rule with `files: ["**/test/**"]`, `deny: <module path>` (allowing the black-box helpers' own package) | high once bs-o3yj fixes the path |
| a-sibling-domains | Sibling domain packages never import each other | go.md proto-packages:1396 [For the protocols]; S: domain-first-packaging.md no-sibling-domain-imports | a | `depguard` one rule per domain package denying the others (or `go-arch-lint`, unverified) | med (per-project list of domains) |
| a-wire-tags | Every exported field of a marshalled struct has a tag | go.md wire-tags:469 [Wire formats]; S: boundary-communication.md explicit-contract | a | `musttag` (checks structs passed to `json`/`yaml`/`xml` Marshal/Unmarshal) | high |
| a-omitzero | `omitzero` where zero means absent | go.md wire-tags:469 | a | modernize `omitzero` analyzer, via a-go-fix | med (it rewrites only struct-typed fields) |
| a-doc-exported | Every exported name has a doc comment | go.md doc-comments:919 [Pattern mappings]; S: say-it-once.md leave-documented-names | a | revive `exported` (keep the stutter check on) | high (content is c-doc-content) |
| a-stutter | Exports extend the package name, `mail.Message` not `mail.Mail` | go.md pkg-naming:143; S: domain-first-packaging.md exports-extend-package-name | a | revive `exported` stutter check (do not set `disable-stuttering-check`) | high |
| a-no-mutex-embed | Never embed a `sync.Mutex` | go.md iface-grow:1108 [Go pitfalls] | a | `embeddedstructfieldcheck` `forbid-mutex: true` | high |
| a-mode-flags | No boolean mode parameter that switches behaviour | T: earned-abstraction.md mode-flags | a | revive `flag-parameter` | low (fires on any bool used in a branch; options such as `WithFailFast(enable bool)`, go.md func-options:810, need nolint) |
| a-apidiff | Changing a public contract is additive or goes alongside the old one | S: grow-dont-break.md classify-additive-or-subtractive; go.md iface-grow:1108, ctx-retrofit:281 | a | CI `gorelease` or `apidiff` (golang.org/x/exp) against the last release tag, for non-`internal/` packages | med (a library or a module others import only) |
| a-unused-exports | An export with no caller is demoted | S: intentionally-public.md demote-unused-exports | a | CI `deadcode` (golang.org/x/tools/cmd/deadcode) for an application module; `unused` for unexported code | low (a library's exports have callers outside the module) |
| a-godox | Plans and what is left to do live in the tracker, not comments | S: say-it-once.md history-to-commit-or-tracker | a | `godox` keywords `TODO`, `FIXME`, `HACK`, `XXX` | low (stops the marker, not prose history) |
| a-goleak | No goroutine outlives its test | go.md tool-guards:75, goroutines:1334 [Go style] | a | `go.uber.org/goleak`: `goleak.VerifyTestMain(m)`; presence is enforced by b-goleak-present | high (runtime check) |

## (b) Implementable ourselves

| ID | Rule | Source | List | Mechanism and detection | Confidence |
|---|---|---|---|---|---|
| b-no-test-logic | A test body's only loop is the table `for` that calls `t.Run`; no `if`, `switch`, `select` in it | go.md no-test-logic:536 [Unit tests and coordinators]; S: testing.md no-test-logic, parameterized-test-structure.md one-test-body; T: fail-early-and-loud.md hidden-test-control-flow | b | go/analysis analyzer `no-test-logic`: in `TestXxx` bodies and func literals passed to `t.Run`, report `IfStmt`, `SwitchStmt`, `TypeSwitchStmt`, `SelectStmt`, and any `ForStmt`/`RangeStmt` that is not a range whose body calls `t.Run`. Accept: `for b.Loop()`, loops in `FuzzXxx` that only call `f.Add`, any code inside named helpers and assertion functions (go.md lists them as infrastructure) | high (WORKFLOW.md:12 already names this as the example guard, "testnoifs") |
| b-test-sections | No `// Arrange`/`Act`/`Assert`/`Given`/`When`/`Then` comments in tests | go.md test-body-sections:560 | b | analyzer or `grep -nEi '^\s*//\s*(arrange|act|assert|given|when|then)\b'` over `_test.go` in CI | high |
| b-chan-size | A channel is unbuffered or size one, else it carries a comment on the size | go.md chan-size:1360 [Go style] | b | analyzer: `make(chan T, n)` where `n` is not the constant 0 or 1 and no comment group ends on the line above or the same line | high |
| b-goleak-present | Every package whose code starts goroutines runs goleak in its tests | go.md tool-guards:75, goroutines:1334 | b | CI script over `go list`: a package whose non-test files contain a `go` statement (AST `GoStmt`) and whose test files never call `goleak.VerifyTestMain` or `goleak.VerifyNone` fails | high |
| b-tz-matrix | Tests of code that turns time into dates pass in a zone east and west of UTC | S: utc-computation.md run-tests-in-other-zones, test-east-and-west; go.md test-time:1134 | b | CI job running `go test ./...` under `TZ=Pacific/Auckland` and `TZ=America/Los_Angeles` (plus the default) | high |
| b-errorf-one-w | At most one `%w` per `fmt.Errorf` | go.md err-wrap-verb:1154 [Go pitfalls], scrub-collect:378 [Validation] | b | ruleguard rule via gocritic's `ruleguard` checker: `fmt.Errorf($f, $*_)` where `$f` is a const string with more than one `%w` (or a 20-line analyzer) | high |
| b-errorf-w-position | `%w` goes at the end, or first for a category sentinel | go.md err-wrap-where:324 | b | same ruleguard file: `%w` neither at the end nor at the start of the format | high |
| b-errmsg-no-failed-to | Wrap text names the action; no "failed to", "couldn't", "unable to" | go.md err-wrap-where:324 | b | ruleguard: `fmt.Errorf($f, ...)` / `errors.New($f)` where `$f` matches `(?i)\b(failed to|couldn't|could not|unable to)\b` | high |
| b-err-is-fresh-pointer | `errors.Is(err, &T{})` matches only with an `Is` method | go.md err-is-fresh-pointer:1192 | b | analyzer: second argument of `errors.Is`, `require.ErrorIs`, `assert.ErrorIs` is `&CompositeLit` (or `new(T)`) and `T` has no `Is(error) bool` method | high |
| b-err-text-compare | Tests never compare `err.Error()` with `require.Equal` | go.md err-test-identity:339 | b | ruleguard: `require.Equal($t, $_, $e.Error(), $*_)` or with sides swapped, `$e` of type `error` | high |
| b-err-return-pointer | An error identity is returned as `error`, never as `*XxxError` | go.md err-identity:300 | b | analyzer: an exported function result type is a pointer to a type that implements `error` | high |
| b-testify-in-doubles | A double reports with `assert` or `t.Errorf`, never `require` or `t.Fatal` | go.md coord-doubles:684, testify-traps:1272 | b | analyzer: in `_test.go`, a func literal stored in a struct field, assigned to a var, or passed as an argument other than to `t.Run`/`require.Eventually`/assertion helpers, that calls `require.*`, `t.Fatal*` or `t.FailNow` | med (shares the test-body walker with b-no-test-logic) |
| b-require-in-tests | Assert with `require`; `assert` only in doubles or deliberate collection | go.md test-require:98 | b | analyzer `require-in-tests`: `assert.*` called directly in a `TestXxx` body or a `t.Run` callback; accepts `assert.*` inside double func literals and in `EventuallyWithT` callbacks on `*assert.CollectT` (guard-designer's own example) | high |
| b-parent-t-in-subtest | Inside `t.Run`, assert with the subtest's `t` | go.md testify-traps:1272 | b | analyzer: inside a `t.Run` callback, a call to `require.New(x)`/`assert.New(x)` result built outside it, or any `require.*(x, ...)` where `x` is the outer `*testing.T` rather than the callback's parameter | high |
| b-cleanup-not-defer | A setup helper registers teardown with `t.Cleanup`, not `defer` | go.md test-helper:568 | b | analyzer: a non-Test function in `_test.go` that takes `*testing.T`, calls `t.Helper()`, and contains a `DeferStmt` | med (a helper may defer a lock unlock) |
| b-t-context-in-cleanup | Cleanup does not use `t.Context()`, which is already cancelled | go.md t-context-cleanup:1266 | b | analyzer: a func literal passed to `t.Cleanup` that calls `t.Context()` or `b.Context()` | high (a ctx captured from before is not seen) |
| b-test-names | Outer test is `Test<Type>_<Method>`; `t.Run` names have no `/` or non-printing characters | go.md test-names:484 | b | analyzer: `TestXxx` function names must match `^Test[A-Z][A-Za-z0-9]*(_[A-Z][A-Za-z0-9]*)?$`; string-literal first args to `t.Run` and table `name` fields must not contain `/` or `unicode.IsPrint == false` runes | med (a plain function is `TestFunc`; the rule names only types) |
| b-test-messages | Every `require` assertion carries a message; it does not start with "should" | go.md test-messages:580 | b | analyzer: `require.Equal`, `require.ErrorIs` and the like called with no `msgAndArgs`; or a message literal matching `(?i)^should` | med (the rule's wording does not say every assertion; owner to confirm) |
| b-test-time-utc | Builder defaults and expected times use `time.Date(..., time.UTC)` | go.md test-time:1134 | b | ruleguard over `_test.go` and `test/a`: `time.Date($*_, $loc)` where `$loc` is not `time.UTC`, and any `time.Local` | high |
| b-proto-compare | Protobuf messages compare with `cmp.Diff(..., protocmp.Transform())`, never `require.Equal` | go.md test-protobuf:109 | b | analyzer: `require.Equal`/`assert.Equal` whose argument type implements `proto.Message`; and `cmp.Diff` without a `protocmp.Transform()` argument | high |
| b-mock-test-t | A testify mock calls `.Test(t)` before use | go.md coord-doubles:684 | b | analyzer: in a test function, a value of a type embedding `mock.Mock` on which `.On(` is called with no `.Test(` call on it in the same function or in a `Build(t)` it came from | med |
| b-builders-a | `test/a` builders: `Build()` takes no `*testing.T`, returns a value, methods carry no doc comments | go.md builders-a:941 [Test data builders] | b | analyzer limited to package path `*/test/a`: method `Build` with parameters or a pointer result; any method with a doc comment | high |
| b-builders-static-ids | A builder sets a static UUID, never a random one | go.md builders-ids:969; S: isolated-test-execution.md realistic-deterministic-defaults | b | `forbidigo` `^uuid\.(New|NewV7|NewRandom)` scoped to `test/a` by path (an install once the path is known; listed here as it needs project layout) | high |
| b-flag-names | Command-line flag names are kebab-case | go.md flag-names:1381 | b | analyzer: first string argument of `flag.String`/`Int`/`Bool`/`Duration`/`Var` and the `pflag`/cobra `Flags().X` forms must match `^[a-z0-9]+(-[a-z0-9]+)*$` | high |
| b-flags-in-main | Only `package main` defines flags | go.md coord-globals:795 | b | analyzer: a call to `flag.String` and the like (or `flag.CommandLine`) in a package not named `main` | high |
| b-cmd-layout | Each `package main` is in `cmd/<name>/`; no `pkg/` directory | go.md layout-cmd:162, pkg-internal:149 | b | CI script over `go list -f '{{.Name}} {{.Dir}}' ./...`: a `main` package outside `cmd/*/` (unless `.bjornstack/conventions.md` records the root exception), or any `pkg/` directory | high |
| b-grab-bag-pkg | No package named for a technical role | go.md proto-packages:1396; T: structure-is-intent.md no-grab-bag-packages, be-your-name.md overloaded-names; S: domain-first-packaging.md name-for-domain | b | CI script or analyzer: package name in `utils, util, helpers, common, misc, shared, models, types, base, lib` (revive `var-naming` may cover some names; unverified) | high |
| b-ctx-background | `context.Background()` only in `main`, `init`, `TestMain` and the `XxxContext` shim | go.md ctx-sources:266 | b | analyzer: a `context.Background()` call whose enclosing function is not `main`/`init`/`TestMain` and that is not the body of a deprecated wrapper; `contextcheck` covers the "has a ctx but makes a new one" half (an install) | med |
| b-ctx-key-unexported | Each ctx value has an unexported key type | go.md ctx-scope:246 | b | analyzer: the key argument of `context.WithValue` has an exported named type or a type from another package | high |
| b-defer-close-written | No bare `defer f.Close()` on a file that was written | go.md err-check:1230 | b | analyzer: `defer x.Close()` where `x` came from `os.Create` or `os.OpenFile` with a write flag in the same function | med (files opened elsewhere are not traced) |
| b-share-backing | An exported method returning a slice or map the type holds returns a copy | go.md share-backing:1253 [Go pitfalls] | b | analyzer: in an exported method, `return r.f` where `f` is a slice or map field of the receiver; and `r.f = p` where `p` is a slice or map parameter | low (rule allows a documented "do not modify"; nolint for those) |
| b-enum-start | An `iota` enum starts at one | go.md enum-start:1371 | b | analyzer: a const block whose first spec is a bare `iota` (not `iota + 1`) and whose type is a named integer type | med (zero-as-default cases take nolint) |
| b-bb-file-header | A black-box test file starts with a comment, then a blank line, then `package` | go.md bb-file-header:1014 | b | analyzer or script over the black-box path: the file's first comment group must end at least two lines before the `package` clause | high |
| b-bb-suite-require | Suite assertions go through `s.Require()` | go.md bb-infra:1032 | b | ruleguard: on a receiver embedding `suite.Suite`, calls `s.Equal`, `s.NoError` and other assertion methods; testifylint `suite-extra-assert-call` `mode: require` may already cover it (check first) | med |
| b-scrub-domain-tags | Domain types carry no wire or validation tags | go.md scrub-boundary:356, scrub-validate:363; S: scrub-on-entry.md construct-domain-object | b | analyzer: struct fields with `json`, `yaml`, `xml` or `validate` tags in packages the project lists as domain packages | med (needs the domain list) |
| b-external-types-in-domain | Third-party types do not appear in domain signatures | S: domain-first-packaging.md wrap-external-at-boundary | b | analyzer: exported function or method signatures in listed domain packages mention a type from a package outside the stdlib and the module | med |
| b-coord-ctor-sets-all | A coordinator's constructor sets every field | go.md coord-inject:677 | b | analyzer: in `func New<T>(...) *T`/`T`, the returned composite literal of `T` names every field; or `exhaustruct_v5` with `enforce-patterns` limited to those types (an install, needs the list) | med |
| b-table-every-field | Each table case names and sets every field | go.md test-table:501; S: parameterized-test-structure.md define-every-field | b | `exhaustruct_v5` on `_test.go` for anonymous case structs, or an analyzer: a composite literal element of a `[]struct{...}` ranged with `t.Run` sets every field by name | med |
| b-old-forms-sync | Recorded old forms drive the depguard allow-lists | S: recorded-old-forms.md keep-conventions-record; go.md old-forms:1072 | b | CI script: parse `.bjornstack/conventions.md` entries and fail when `.golangci.yml`'s depguard/forbidigo exceptions name a package no entry records | low (entry format is prose today) |
| b-flag-expiry | A rollout flag carries a dated expiry marker; CI escalates past the date | go.md proto-flag-expiry:1411; S: flag-your-changes.md name-and-classify-flag, remove-rollout-flags | b | CI script: grep markers `// flag-expiry: YYYY-MM-DD <flag>`; fail on a past date; a flag registration call with no marker beside it fails | low (needs a flag-system convention: what a registration looks like) |
| b-tidy-commits | A structural commit keeps the same tests, each checking what it checked before | go.md proto-tidy:1416; S: tidy-or-change.md tests-pass-unmodified; T: many-more-much-smaller-steps.md mixed-structural-behavioral | b | CI script over the branch: a commit marked structural (a trailer such as `Change: structural`) that adds or removes a test or table case (a moved or renamed one counts as the same), or changes an assertion other than by identifier renames or in how it calls the code, fails; a changed call, as `Sum(a, b)` to `Sum(ctx, a, b)`, is left to judgment, as a setup edit is | low (needs the marker and a rename and move detector; whether the code's new shape requires a setup edit or a changed call is judgment) |
| b-bb-budget | One happy and one unhappy black-box test per feature file; a third states why | go.md proto-bb-budget:1403; S: testing.md budget-each-layer, testing__black-box-integration.md one-happy-one-unhappy | b | script: count `TestXxx` per black-box file; more than two needs `//nolint:bb-budget // <why no unit test catches it>` | low |
| b-fuzz-parsers | A function parsing untrusted input has a fuzz test | go.md test-fuzz:661 | b | script: exported `Parse*`/`Decode*`/`Unmarshal*` functions in packages with no `FuzzXxx` | low (names are a proxy for "untrusted input") |

## (c) Not mechanically checkable

| ID | Rule | Source | List | Why |
|---|---|---|---|---|
| c-go-conventions | Follow standard Go conventions | go.md go-conventions:38 | c | an umbrella; its checkable parts are the (a) linters |
| c-tool-coverage | Coverage flags | go.md tool-coverage:88 | c | a how-to for a coverage run, nothing to reject |
| c-bb-infra-real | Black-box tests run real infrastructure | go.md tool-bb-infra:119, bb-infra:1032 | c | "real" vs an imitation needs judgment; `TestMain` contents too |
| c-test-artifacts | Inspection files go in `t.ArtifactDir()` | go.md test-artifacts:133 | c | whether a written file is for a person to inspect is intent |
| c-pkg-naming | Package named for the domain it owns | go.md pkg-naming:143; S: domain-first-packaging.md identify-domains | c | "domain noun" is judgment; only the deny-list half is b-grab-bag-pkg |
| c-export-for-test | Never export a detail for a test | go.md pkg-internal:149; S: intentionally-public.md unexported-need-is-signal | c | why a name was exported is intent |
| c-iface-consumer | Interface declared by its consumer, only methods it calls; implementer returns concrete | go.md iface-consumer:196 | c | the allowed exceptions (product interface, runtime choice) need judgment; `ireturn` would fire on each of them |
| c-ctx-scope-data | ctx carries no business data | go.md ctx-scope:246 | c | which values are "settings the whole program needs" is judgment |
| c-ctx-retrofit | `XxxContext` beside an exported function | go.md ctx-retrofit:281 | c | depends on who calls it; a-apidiff catches the break itself |
| c-err-identity | A failure gets an identity only if a caller handles it differently | go.md err-identity:300; S: failure-identity.md give-failure-identity | c | needs knowledge of every caller's handling |
| c-err-edge-verb | `%v` at the edge, `%w` above it | go.md err-wrap-verb:1154, err-unwrap:1170; S: failure-identity.md translate-at-entry | c | which unit is the edge is a design fact no code marks |
| c-scrub-validate | Validate every acted-on field at the boundary, list every violation | go.md scrub-validate:363; S: scrub-on-entry.md (all steps) | c | "acted-on" and "valid" are domain facts; gosec G115 would fire past the boundary too |
| c-scrub-collect | Typed rejection at the boundary, Join inside | go.md scrub-collect:378 | c | whether a caller branches on the result is not in the code at hand |
| c-time-external | Instants as `time.Time`, periods as `Duration`, local times with zone | go.md time-external:448; S: utc-computation.md utc-unless-one-zone-matters, convert-to-utc-on-entry, compute-in-its-zone, local-time-only-for-people | c | whether an int is a period, or a time is "set by a clock", is meaning |
| c-time-add | `AddDate` vs `Add` by intent | go.md time-add:1146 | c | intent |
| c-test-case-names | Case names are sentences without the type and method | go.md test-names:484, test-case-names:493; T: be-your-name.md vague-test-names; S: parameterized-test-structure.md every-test-named-branch-free | c | sentence quality is judgment (the character rules are b-test-names) |
| c-test-table-shape | Cases needing different setup are separate tests; 3+ cases become a table | go.md test-table:501; S: parameterized-test-structure.md individual-tests-for-few, encode-assertion-difference | c | "fundamentally different setup" is judgment |
| c-test-whole-value | Compare the whole value, `want` from the same builder | go.md test-whole-value:590; S: whole-object-assertion.md (all steps), test-data-builders.md builders-for-input-and-expected | c | a field-by-field detector fires on legitimate fallbacks (step 2); testifylint `encoded-compare` covers only JSON strings |
| c-test-sut-options | Options function for the code under test | go.md test-sut-options:608 | c | "more than the type needs" is judgment |
| c-test-isolation-identity | Each black-box test works under its own identity | go.md test-isolation:627; S: isolated-test-execution.md unique-identity-per-test, factories-not-fixtures | c | needs runtime data flow; a-shuffle catches the failures it causes |
| c-test-eventually | Wait with `require.Eventually` | go.md test-eventually:667 | c | beyond a-no-sleep-in-tests, "asynchronous outcome" is judgment |
| c-coord-doubles | Every direct collaborator doubled; doubles check arguments; mock only for step 3.3 case 2 | go.md coord-doubles:684, coord-inject:677; S: testing__unit.md double-every-collaborator, real-inputs-no-doubles, compare-output | c | which calls are direct collaborators needs classifying the code |
| c-coord-doubles-story | Double builder methods named per call in call order | go.md coord-doubles-story:734 | c | naming and "hides what a test checks" are judgment |
| c-doubles-home | Where a double lives | go.md doubles-home:744 | c | "stateful" and "a second file in its domain needs it" are judgment |
| c-coord-count | About N+1 tests | go.md coord-count:761; S: testing__unit.md n-plus-one-tests | c | guidance, not a count, by the rule's own words |
| c-coord-logic | No business logic in a coordinator | go.md coord-logic:778; T: compute-or-coordinate.md logic-apart-from-collaborators, mapping-holds-no-business-rules; S: testing__unit.md classify-code-under-test | c | coordination vs computation is the judgment the tenet asks for |
| c-coord-globals | A coordinator reads no mutable global but metrics | go.md coord-globals:795 | c | `gochecknoglobals` cannot tell metrics or sentinels from state; the flag half is b-flags-in-main |
| c-func-options | Variadic `Option`s, no option structs | go.md func-options:810 | c | whether a struct "only carries one function's arguments" is judgment |
| c-generics | Type parameters earned at three cases | go.md generics:830; T: earned-abstraction.md single-use-abstraction, helper-from-two-cases; S: earned-abstraction.md (all steps) | c | counting cases of a concept needs understanding the domain |
| c-zero-value | Zero value usable for types without invariants | go.md zero-value:843 | c | which types have invariants is judgment |
| c-fail-loud | Panic only for broken invariants; recover only in two places | go.md fail-loud:853 | c | why a panic or recover is there is intent; the exit half is a-deep-exit |
| c-doc-content | Doc says what it takes, returns, how it fails; nothing obvious | go.md doc-comments:919; S: say-it-once.md (steps 1-5) | c | content quality; presence is a-doc-exported |
| c-builders-states | Named states and edge-case variants; `With*` after two `Modify` uses | go.md builders-modify:952, builders-states:957; S: test-data-builders.md named-modifiers, named-state-methods, declare-edge-cases | c | "recurring" and "same field in two tests" need cross-test history; low value to script |
| c-compliance-suite | Two implementations get one suite | go.md compliance-suite:981; S: compliance-test-suites.md (all steps) | c | finding "two implementations of a boundary interface" is possible, but whether a double counts and which scenarios exist is judgment |
| c-bb-setup | Black-box setup through the public interface; no test-only flags | go.md bb-setup:1022 | c | which flags are test-only is intent (the `testing.Testing()` half is a-no-testing-testing) |
| c-test-http | Handler tests via `ServeHTTP`; edge tested through the real client | go.md test-http:1045; S: testing__contract.md | c | which unit is the edge is a design fact |
| c-flag-test | A flagged change runs with the flag off and on | go.md flag-test:1064; S: flag-your-changes.md wire-behind-flag-off | c | no code marks which behaviour a flag guards |
| c-iface-grow | Grow an interface others implement with a new one | go.md iface-grow:1108 | c | who implements it is outside the repo; a-apidiff catches the break |
| c-err-pitfalls-facts | `errors.Join` matching, `errors.As` into a value, `EquateErrors`, `net.Error.Timeout` and ctx | go.md err-join-match:1180, err-as-pointer:1186, err-equate-errors:1210, err-timeout-ctx:1199 | c | facts about Go, not rules; err-as-pointer needs to know what the callee returns (vet's `errorsas` catches only the panicking case) |
| c-nil-slice-want | `want` matches the code's nil-ness | go.md nil-slice-want:1243 | c | which nil-ness the contract needs is intent |
| c-modern-traps | Traps of modern forms | go.md modern-traps:1286 | c | whether `cmp.Or`'s arguments are costly or `0` is valid is judgment |
| c-goroutines-lifetime | A goroutine has a way to wait and to stop | go.md goroutines:1334 | c | statically hard; a-goleak catches it at run time |
| c-log-once | Handle an error once; middleware logs requests | go.md log-style:1347 | c | "handles" vs "returns" across units is judgment |
| c-proto-reviews | Mutants and break-the-claims reviews | go.md proto-mutants:1423, proto-break-claims:1438 | c | reviewer procedures, not code properties |
| c-tenet-names | Names say what the code does | T: be-your-name.md names-that-say-nothing, overloaded-names | c | meaning of a name is judgment; an identifier deny-list fires on fine local uses |
| c-consistency | Equivalent cases look alike | T: consistent-beats-correct.md inconsistency-forces-investigation | c | "equivalent" is judgment |
| c-replay | Changes only via stored events | T: design-for-replay.md (all violations) | c | architecture across components; not visible in one package |
| c-signals | A change ships with failure signals | T: dont-fly-blind.md no-failure-signals, vanity-metrics | c | which signal fits a risk is judgment |
| c-highlight | Shared part once, cases show what differs | T: highlight-the-difference.md buried-variations | c | `dupl` fires on legitimate repetition (Earned Abstraction keeps duplication under three) |
| c-small-steps | One concern per change | T: many-more-much-smaller-steps.md shared-rollback-fate; S: thin-vertical-slice.md, testing__outside-in-loop.md, tidy-or-change.md steps 1-4, 6 | c | "concern" is judgment; the test-file half is b-tidy-commits |
| c-shared-fate-services | No shared data store between services | T: no-shared-fate.md shared-state-between-services; S: boundary-communication.md (all steps) | c | spans repositories and deployments |
| c-pbp-review | A deviation was agreed by a second person | T: practicality-beats-purity.md self-approved-deviation | c | needs review history; the reason half is a-nolint-reason |
| c-structure | The tree shows boundaries | T: structure-is-intent.md tree-shows-boundaries | c | "communicates" is judgment |
| c-layer-selection | Pick the test layer; push tests down; escaped bugs get a black-box test | S: testing.md start-from-walking-skeleton, push-tests-down, layer-by-what-you-verify, escaped-bug-lowest-layer, adds-something-new | c | needs knowing what each test proves |
| c-time-in-tests | How tests get times; fixed times far from boundaries | S: time-in-tests.md how-tests-get-times, fixed-times-far-from-boundaries | c | "boundary the outcome depends on" is domain |
| c-flag-design | Decide, name and activate flags | S: flag-your-changes.md decide-what-needs-flag, activate-progressively | c | design and operations decisions |
| c-old-forms-review | Review the old-forms record periodically | S: recorded-old-forms.md review-record-periodically | c | a process step |
| c-public-surface | Exports form a coherent surface | S: intentionally-public.md default-unexported, promote-on-concrete-need, evaluate-before-exporting, shape-coherent-surface | c | coherence is judgment; unused exports are a-unused-exports |
| c-type-placement | Types live where their invariants are enforced | S: domain-first-packaging.md type-where-invariants-enforced | c | which package enforces invariants is design |

## Build order

Most value for least effort first. Value counts how often agents break
the rule (go-red, go-green and go-review cite it) and how quietly the
break passes; effort counts new code and project config.

1. a-golangci-core, list a: `.golangci.yml` with the tool-guards set; every other golangci row adds to it.
2. a-nolint-reason, list a: nolintlint; makes every later escape hatch scoped and justified.
3. a-baseline, list a: gofmt, vet, test, race in CI.
4. a-testifylint, list a: testifylint `enable-all` (bs-nz3).
5. a-forbidigo pack, list a: one forbidigo block holding a-no-real-clock, a-no-sleep-in-tests, a-ctx-todo, a-no-testing-testing, a-slog-only, a-no-errors-unwrap, a-no-equalerror, a-handler-req-ctx, a-no-os-chdir.
6. a-errorlint, list a: errorlint comparison and asserts.
7. a-revive pack, list a: revive deep-exit, dot-imports, context-as-argument, context-keys-type, exported (a-deep-exit, a-dot-import, a-ctx-first, a-ctx-key-type, a-doc-exported, a-stutter).
8. a-test-pkg, list a: testpackage with no skip.
9. a-usetesting and a-containedctx, list a: one-line enables.
10. a-go-fix, list a: `go fix -diff` (bs-1y3).
11. a-errname, a-nilerr, a-errcheck, a-musttag (a-wire-tags), a-no-mutex-embed, a-slog-static-msg, list a: one-line enables.
12. b-no-test-logic, list b: go/analysis analyzer; the most cited test rule, and the example WORKFLOW.md names.
13. b-test-sections, list b: grep in CI.
14. b-tz-matrix, list b: CI job.
15. b-errorf-one-w, b-errorf-w-position, b-errmsg-no-failed-to, b-err-text-compare, b-test-time-utc, list b: one ruleguard file.
16. b-chan-size, list b: small analyzer.
17. b-goleak-present (with a-goleak), list b: CI script.
18. b-require-in-tests and b-testify-in-doubles, list b: one analyzer, sharing the walker from b-no-test-logic.
19. a-depguard pack, list a: a-no-gocmp-prod, a-new-stdlib, a-bb-no-prod-import (after bs-o3yj).
20. b-err-is-fresh-pointer and b-err-return-pointer, list b: small type-aware analyzers.
21. b-parent-t-in-subtest and b-t-context-in-cleanup, list b: small analyzers.
22. b-builders-a and b-builders-static-ids, list b: analyzer scoped to `test/a`.
23. b-cmd-layout, b-grab-bag-pkg, list b: one `go list` script.
24. b-flag-names, b-flags-in-main, list b: one analyzer.
25. b-ctx-key-unexported, b-ctx-background, list b: analyzer (add `contextcheck`).
26. a-paralleltest-bb and a-shuffle, list a: after bs-o3yj.
27. b-test-names, b-bb-file-header, b-bb-suite-require, list b: analyzers.
28. b-proto-compare, list b: analyzer; only for modules that use protobuf.
29. b-mock-test-t, b-defer-close-written, b-cleanup-not-defer, b-enum-start, list b: analyzers with medium confidence.
30. a-apidiff, a-sibling-domains, b-scrub-domain-tags, b-external-types-in-domain, b-coord-ctor-sets-all, b-table-every-field, list a/b: need per-project lists.
31. b-test-messages, b-share-backing, a-thelper tuning, a-test-globals, a-mode-flags, a-godox, a-unused-exports, list a/b: low confidence or owner call first.
32. b-old-forms-sync, b-flag-expiry, b-tidy-commits, b-bb-budget, b-fuzz-parsers, list b: need a convention that does not exist yet.
