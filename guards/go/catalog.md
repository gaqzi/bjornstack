# Go guard catalog

Epic: bs-n8et. This catalog sorts every rule in `tenets/`, `strategies/`
and `languages/go.md` (with the go-red and go-green skills, which cite
go.md rule ids) that a Go guard could enforce, into three lists:

- **(a) install**: an existing tool does it today; the row names the
  linter and the setting.
- **(b) build**: we write it; the row names the mechanism and how it
  detects a violation.
- **(c) not mechanical**: one line on why. Each (c) row is also marked
  `c→b-with-convention`, where a coding convention we could adopt
  would make it (or a named part of it) checkable, or stays `c`;
  [Conventions that unlock guards](#conventions-that-unlock-guards)
  describes and ranks those conventions, which are proposals the owner
  has not decided.

Counts: 151 rows. (a) 49, (b) 43, (c) 59, of which 33 are
`c→b-with-convention` (10 of them through nine conventions go.md
already states) and 26 stay `c`.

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
- Black-box tests live in one known directory (`internal/test/`, bs-o3yj);
  several rows scope by that path.
- Linter names and options were checked on 2026-12-15 against the
  golangci-lint linter settings page and the testifylint, sloglint and
  usetesting READMEs, unless the row says "unverified". golangci-lint is
  not installed on this machine, so no row was run.

## (a) Installable today

| ID | Rule | Source | List | Mechanism and setting | Confidence |
|---|---|---|---|---|---|
| a-baseline ([baseline](baseline/README.md)) | Finish criteria: gofmt clean, vet clean, tests pass, `-race` in CI | go.md tool-finish:61 [Tooling] | a | CI steps `test -z "$(gofmt -l .)"`, `go vet ./...`, `go test ./... -count=1`, `go test -race ./...` | high |
| a-golangci-core ([golangci-core](golangci-core/README.md)) | The tool-guards set: errcheck, forcetypeassert, nilerr, govet, staticcheck, thelper, paralleltest, testifylint, revive, goimports | go.md tool-guards:68 [Tooling] | a | `.golangci.yml` `linters.enable` with those; goimports goes under `formatters.enable` in v2 | high |
| a-nolint-reason ([nolint-reason](nolint-reason/README.md)) | A deviation from a rule names its reason and is scoped | T: practicality-beats-purity.md undocumented-deviation; guard-designer escape-hatch check | a | `nolintlint` with `require-explanation: true`, `require-specific: true`, `allow-unused: false` | high |
| a-stdversion | Use only the stdlib of the `go` directive's version | go.md go-version:54 [Tooling] | a | vet `stdversion` analyzer (`go vet ./...`; `go test` runs it from 1.27) | high |
| a-go-fix ([go-fix](go-fix/README.md)) | New code uses the forms `go fix` modernizers write, minus `atomictypes` | go.md tool-guards:78, modern-forms:1307 [Go style] | a | `go fix -diff ./...` fails on any diff (bs-1y3), `-atomictypes=false`; alternative host: golangci-lint `modernize` linter | med (bs-1y3 settles the host) |
| a-testifylint ([testifylint](testifylint/README.md)) | testify idioms: `(expected, actual)` order, `ErrorIs`/`ErrorAs`, require for errors, no require on another goroutine or in an HTTP handler | go.md testify-traps:1272, err-test-identity:339, test-require:98 [Go pitfalls] | a | `testifylint` with `enable-all: true`; `go-require` (goroutines and handlers), `expected-actual`, `error-is-as`, `error-nil`, `require-error`, `encoded-compare`, `suite-extra-assert-call` with `mode: require` (bb-infra:1032) | high (bs-nz3) |
| a-errorlint ([errorlint](errorlint/README.md)) | Compare errors with `errors.Is`/`errors.As`, never `==`, type assertion or type switch | go.md err-compare:1215 [Go pitfalls]; S: failure-identity.md compare-identity-not-text | a | `errorlint` with `comparison: true`, `asserts: true`, `errorf: false` (errorf would demand `%w` at the edge, against err-wrap-verb) | high |
| a-errname ([one-line-enables](one-line-enables/README.md)) | Sentinel named `Err...`, error type named `...Error` | go.md err-identity:300 [Errors] | a | `errname` (no settings) | high |
| a-wrapcheck | Wrap an error returned by another unit's public function | go.md err-wrap-where:324 [Errors] | a | `wrapcheck`; it flags unwrapped errors from other packages and interface methods, and leaves same-package helpers alone, as the rule does. `ignore-sigs` for `errors.Join` and the like (option names unverified) | med |
| a-errcheck ([one-line-enables](one-line-enables/README.md)) | Check every returned error; `_` only with a stated reason | go.md err-check:1230 [Go pitfalls] | a | `errcheck` with `check-blank: true`; the reason goes in `//nolint:errcheck // <why>` (a-nolint-reason); do not enable the v2 `std-error-handling` exclusion preset, which hides `Close` | med (a `_ = x.Close()` is let through by a source-line exclusion; the written-file half is b-defer-close-written) |
| a-nilerr ([golangci-core](golangci-core/README.md)) ([one-line-enables](one-line-enables/README.md)) | Never return nil while holding a non-nil error | T: fail-early-and-loud.md silent-default-substitution | a | `nilerr` | high |
| a-forcetypeassert ([golangci-core](golangci-core/README.md)) | No unchecked type assertion (a panic instead of a visible failure) | go.md tool-guards:68; T: fail-early-and-loud.md | a | `forcetypeassert` | high |
| a-deep-exit ([revive](revive/README.md)) | Only `main` calls `os.Exit` or `log.Fatal`; library code never ends the program | go.md layout-cmd:162 [Packages and layout], fail-loud:853 | a | revive rule `deep-exit` | high |
| a-dot-import ([revive](revive/README.md)) | No `import .`, test files included | go.md no-dot-import:1387 [Go style] | a | revive `dot-imports` with no `allowed-packages`, or staticcheck ST1001 with an empty `dot-import-whitelist` | high |
| a-ctx-first ([revive](revive/README.md)) | ctx is the first parameter | go.md ctx-per-call:229 [Context] | a | revive `context-as-argument` | high |
| a-ctx-not-stored ([usetesting-containedctx](usetesting-containedctx/README.md)) | ctx is never stored in a struct | go.md ctx-per-call:229 [Context] | a | `containedctx`; the one allowed case (a per-call adapter) takes `//nolint:containedctx // <why> (agreed <name>)` | high |
| a-ctx-key-type ([revive](revive/README.md)) | A ctx value's key is not a built-in type | go.md ctx-scope:246 [Context] | a | staticcheck SA1029 and revive `context-keys-type`; the "unexported key type" half is b-ctx-key-unexported | high |
| a-ctx-todo ([forbidigo](forbidigo/README.md)) | `context.TODO()` never ships | go.md ctx-sources:266 [Context] | a | `forbidigo` pattern `^context\.TODO$` with `analyze-types: true` | high |
| a-test-ctx ([usetesting-containedctx](usetesting-containedctx/README.md)) | Tests take ctx from `t.Context()`, not `Background`/`TODO` | go.md test-ctx:614 [Unit tests and coordinators], ctx-sources:266 | a | `usetesting` with `context-background: true`, `context-todo: true` (defaults disagree between README and CLI help: set them explicitly) | high |
| a-handler-req-ctx ([forbidigo](forbidigo/README.md)) | Handler tests build requests with `httptest.NewRequestWithContext(t.Context(), ...)` | go.md test-ctx:614, test-http:1045 | a | `forbidigo` `^httptest\.NewRequest$` | high |
| a-no-os-chdir ([forbidigo](forbidigo/README.md)) | No test calls `os.Chdir`; process-wide changes go through `t.Setenv`/`t.Chdir` | go.md test-isolation:627 | a | `usetesting` `os-chdir: true`, `os-setenv: true`; plus `forbidigo` `^os\.Chdir$` scoped to `_test.go` | high |
| a-no-real-clock ([forbidigo](forbidigo/README.md)) | No code under test calls `time.Now`, `time.Since`, `time.Until`; only the clock implementation does | go.md clock-inject:411 [Time]; S: time-in-tests.md clock-in-coordination-only | a | `forbidigo` `^time\.(Now|Since|Until)$` with `analyze-types: true`, excluded for the clock package by path in `linters.exclusions.rules` | high (one path exclusion per project) |
| a-no-sleep-in-tests ([forbidigo](forbidigo/README.md)) | No test waits with `time.Sleep` | go.md clock-inject:411, test-eventually:667 | a | `forbidigo` `^time\.Sleep$`, exclusion rule so it applies only to `_test.go` | high |
| a-no-testing-testing ([forbidigo](forbidigo/README.md)) | Production code never branches on `testing.Testing()` | go.md bb-setup:1022 [Black-box tests] | a | `forbidigo` `^testing\.Testing$` excluded for `_test.go` | high |
| a-slog-only ([forbidigo](forbidigo/README.md)) | Log through slog from ctx, never `fmt.Println`, `log.Printf` or the global slog logger | go.md log-style:1347 [Go style], ctx-scope:246 | a | `forbidigo` `^fmt\.Print`, `^log\.(Print|Fatal|Panic)`, `^slog\.Default$`; `sloglint` `no-global: all`, `context: all` | high |
| a-slog-static-msg ([one-line-enables](one-line-enables/README.md)) | A log message is a fixed string; values go in attributes | go.md log-style:1347 | a | `sloglint` `static-msg: true`, `no-raw-keys` optional | high |
| a-no-errors-unwrap ([forbidigo](forbidigo/README.md)) | Don't inspect a chain with `errors.Unwrap` | go.md err-compare:1215 | a | `forbidigo` `^errors\.Unwrap$` | high |
| a-no-equalerror ([forbidigo](forbidigo/README.md)) | Tests never compare an error's whole text | go.md err-test-identity:339 [Errors] | a | `forbidigo` `^(require|assert)\.EqualError(f)?$`; the `require.Equal(t, ..., err.Error())` form is b-err-text-compare | high |
| a-test-pkg ([testpackage](testpackage/README.md)) | Tests are in `package foo_test`, `export_test.go` included | go.md test-pkg:184 [Packages and layout]; S: public-api-surface-testing.md tests-outside-package | a | `testpackage` with `skip-regexp: '^$'` so `export_test.go` and `internal_test.go` are not skipped (default skips them) | high (option name from memory) |
| a-thelper | `t.Helper()` first in a helper | go.md test-helper:568 | a | `thelper` with `t: {first: true, begin: true, name: true}`; also `suite-thelper` in testifylint | med (thelper fires on any func taking `*testing.T`, which go.md also wants: a helper that cannot fail takes no `t`) |
| a-paralleltest-bb ([paralleltest](paralleltest/README.md)) | Black-box tests and their subtests call `t.Parallel()` | go.md test-isolation:627; S: isolated-test-execution.md validate-parallel-safety | a | `paralleltest` and `tparallel`, enabled only for the black-box test path via exclusion rules (bs-o3yj) | med (waits on bs-o3yj) |
| a-shuffle ([paralleltest](paralleltest/README.md)) | Tests pass in any order and in parallel | S: isolated-test-execution.md validate-parallel-safety; T: no-shared-fate.md shared-state-between-tests | a | CI `go test -race -shuffle=on -count=2 ./...` | high |
| a-no-test-init | Test files have no `init` | go.md test-isolation:627 | a | `gochecknoinits`, exclusion rule limiting it to `_test.go` (or project-wide, which go.md goroutines:1334 also wants) | high |
| a-test-globals | No package-level setup in test files outside `TestMain` | go.md test-isolation:627 | a | `gochecknoglobals` on `_test.go` only; it already allows `errX = errors.New` vars such as `errUnexpectedCall` | low (fires on literal tables kept at package level) |
| a-no-gocmp-prod ([depguard](depguard/README.md)) | Production code never imports go-cmp; tests use it only for protobuf | go.md test-protobuf:109 [Tooling], err-equate-errors:1210 | a | `depguard` rule `files: ["!$test"]`, `deny: github.com/google/go-cmp`; also deny `github.com/google/go-cmp/cmp/cmpopts` in tests | high |
| a-new-stdlib ([depguard](depguard/README.md)) | On go ≥1.27 new code uses `encoding/json/v2` and stdlib `uuid`; recorded old forms stay | go.md new-stdlib:125, old-forms:1072 [Old forms]; S: recorded-old-forms.md old-form-follows-record | a | `depguard` deny `encoding/json`, `github.com/google/uuid`, `github.com/gofrs/uuid`; `bs-guards-go check` reads `.bjornstack/conventions.md` for `encoding/json` v1 | med (the uuid packages have no exception from the record) |
| a-typed-atomics | New code uses typed atomics, not untyped `sync/atomic` functions | go.md old-forms:1072 | a | `forbidigo` `^atomic\.(Add|Load|Store|Swap|CompareAndSwap)` with `analyze-types: true`, path exclusions for recorded old forms | med |
| a-bb-no-prod-import ([depguard](depguard/README.md)) | Black-box tests import no production package | go.md bb-package:1006 [Black-box tests]; S: testing__black-box-integration.md enter-through-public-interface | a | `depguard` rule with `files: ["${base-path}/internal/test/**", "${base-path}/**/internal/test/**"]`, `deny: <module path>` and `internal/testsetup/a` (allowing `internal/testsetup`); two further rules keep production from importing `internal/testsetup` and `internal/testsetup` from importing production | high once bs-o3yj fixes the path |
| a-sibling-domains ([conv-role-directives](conv-role-directives/README.md)) | Sibling domain packages never import each other | go.md proto-packages:1396 [For the protocols]; S: domain-first-packaging.md no-sibling-domain-imports | a | `depguard` one rule per domain package denying the others (or `go-arch-lint`, unverified) | med (per-project list of domains) |
| a-wire-tags ([one-line-enables](one-line-enables/README.md)) | Every exported field of a marshalled struct has a tag | go.md wire-tags:469 [Wire formats]; S: boundary-communication.md explicit-contract | a | `musttag` (checks structs passed to `json`/`yaml`/`xml` Marshal/Unmarshal) | high |
| a-omitzero | `omitzero` where zero means absent | go.md wire-tags:469 | a | modernize `omitzero` analyzer, via a-go-fix | med (it rewrites only struct-typed fields) |
| a-doc-exported ([revive](revive/README.md)) | Every exported name has a doc comment | go.md doc-comments:919 [Pattern mappings]; S: say-it-once.md leave-documented-names | a | revive `exported` (keep the stutter check on) | high (content is c-doc-content) |
| a-stutter ([revive](revive/README.md)) | Exports extend the package name, `mail.Message` not `mail.Mail` | go.md pkg-naming:143; S: domain-first-packaging.md exports-extend-package-name | a | revive `exported` stutter check (do not set `disable-stuttering-check`) | high |
| a-no-mutex-embed ([one-line-enables](one-line-enables/README.md)) | Never embed a `sync.Mutex` | go.md iface-grow:1108 [Go pitfalls] | a | `embeddedstructfieldcheck` `forbid-mutex: true` | high |
| a-mode-flags | No boolean mode parameter that switches behaviour | T: earned-abstraction.md mode-flags | a | revive `flag-parameter` | low (fires on any bool used in a branch; options such as `WithFailFast(enable bool)`, go.md func-options:810, need nolint) |
| a-apidiff | Changing a public contract is additive or goes alongside the old one | S: grow-dont-break.md classify-additive-or-subtractive; go.md iface-grow:1108, ctx-retrofit:281 | a | CI `gorelease` or `apidiff` (golang.org/x/exp) against the last release tag, for non-`internal/` packages | med (a library or a module others import only) |
| a-unused-exports | An export with no caller is demoted | S: intentionally-public.md demote-unused-exports | a | CI `deadcode` (golang.org/x/tools/cmd/deadcode) for an application module; `unused` for unexported code | low (a library's exports have callers outside the module) |
| a-godox | Plans and what is left to do live in the tracker, not comments | S: say-it-once.md history-to-commit-or-tracker | a | `godox` keywords `TODO`, `FIXME`, `HACK`, `XXX` | low (stops the marker, not prose history) |
| a-goleak ([goleak-present](goleak-present/README.md)) | No goroutine outlives its test | go.md tool-guards:75, goroutines:1334 [Go style] | a | `go.uber.org/goleak`: `goleak.VerifyTestMain(m)`; presence is enforced by b-goleak-present | high (runtime check) |

## (b) Implementable ourselves

| ID | Rule | Source | List | Mechanism and detection | Confidence |
|---|---|---|---|---|---|
| b-no-test-logic ([no-test-logic](no-test-logic/README.md)) | A test body's only loop is the table `for` that calls `t.Run`; no `if`, `switch`, `select` in it | go.md no-test-logic:536 [Unit tests and coordinators]; S: testing.md no-test-logic, parameterized-test-structure.md one-test-body; T: fail-early-and-loud.md hidden-test-control-flow | b | go/analysis analyzer `no-test-logic`: in `TestXxx` bodies and func literals passed to `t.Run`, report `IfStmt`, `SwitchStmt`, `TypeSwitchStmt`, `SelectStmt`, and any `ForStmt`/`RangeStmt` that is not a range whose body calls `t.Run`. Accept: `for b.Loop()`, loops in `FuzzXxx` that only call `f.Add`, any code inside named helpers and assertion functions (go.md lists them as infrastructure) | high (WORKFLOW.md:12 already names this as the example guard, "testnoifs") |
| b-test-sections ([test-sections](test-sections/README.md)) | No `// Arrange`/`Act`/`Assert`/`Given`/`When`/`Then` comments in tests | go.md test-body-sections:560 | b | analyzer or `grep -nEi '^\s*//\s*(arrange|act|assert|given|when|then)\b'` over `_test.go` in CI | high |
| b-chan-size ([chan-size](chan-size/README.md)) | A channel is unbuffered or size one, else it carries a comment on the size | go.md chan-size:1360 [Go style] | b | analyzer: `make(chan T, n)` where `n` is not the constant 0 or 1 and no comment group ends on the line above or the same line | high |
| b-goleak-present ([goleak-present](goleak-present/README.md)) | Every package whose code starts goroutines runs goleak in its tests | go.md tool-guards:75, goroutines:1334 | b | CI script over `go list`: a package whose non-test files contain a `go` statement (AST `GoStmt`) and whose test files never call `goleak.VerifyTestMain` or `goleak.VerifyNone` fails | high |
| b-tz-matrix ([tz-matrix](tz-matrix/README.md)) | Tests of code that turns time into dates pass in a zone east and west of UTC | S: utc-computation.md run-tests-in-other-zones, test-east-and-west; go.md test-time:1134 | b | CI job running `go test ./...` under `TZ=Pacific/Auckland` and `TZ=America/Los_Angeles` (plus the default) | high |
| b-errorf-one-w ([ruleguard](ruleguard/README.md)) | At most one `%w` per `fmt.Errorf` | go.md err-wrap-verb:1154 [Go pitfalls], scrub-collect:378 [Validation] | b | `errwrap` go/analysis analyzer (bs-arnv): `fmt.Errorf(f, ...)` where `f` is a constant with more than one `%w` in its source text | high |
| b-errorf-w-position ([ruleguard](ruleguard/README.md)) | `%w` goes at the end, or first for a category sentinel | go.md err-wrap-where:324 | b | same `errwrap` analyzer: `%w` neither at the end nor at the start of the format | high |
| b-errmsg-no-failed-to ([ruleguard](ruleguard/README.md)) | Wrap text names the action; no "failed to", "couldn't", "unable to" | go.md err-wrap-where:324 | b | `errwrap` analyzer: `fmt.Errorf(f, ...)` / `errors.New(f)` where constant `f` matches `(?i)\b(failed to|couldn't|could not|unable to)\b` | high |
| b-err-is-fresh-pointer ([err-pointer](err-pointer/README.md)) | `errors.Is(err, &T{})` matches only with an `Is` method | go.md err-is-fresh-pointer:1192 | b | analyzer: second argument of `errors.Is`, `require.ErrorIs`, `assert.ErrorIs` is `&CompositeLit` (or `new(T)`) and `T` has no `Is(error) bool` method | high |
| b-err-text-compare ([ruleguard](ruleguard/README.md)) | Tests never compare `err.Error()` with `require.Equal` | go.md err-test-identity:339 | b | `errwrap` analyzer: `require.Equal(t, _, e.Error(), ...)` or with sides swapped, `e` of type `error` | high |
| b-err-return-pointer ([err-pointer](err-pointer/README.md)) | An error identity is returned as `error`, never as `*XxxError` | go.md err-identity:300 | b | analyzer: an exported function result type is a pointer to a type that implements `error` | high |
| b-testify-in-doubles ([require-in-tests](require-in-tests/README.md)) | A double reports with `assert` or `t.Errorf`, never `require` or `t.Fatal` | go.md coord-doubles:684, testify-traps:1272 | b | analyzer: in `_test.go`, a func literal stored in a struct field, assigned to a var, or passed as an argument other than to `t.Run`/`require.Eventually`/assertion helpers, that calls `require.*`, `t.Fatal*` or `t.FailNow` | med (shares the test-body walker with b-no-test-logic) |
| b-require-in-tests ([require-in-tests](require-in-tests/README.md)) | Assert with `require`; `assert` only in doubles or deliberate collection | go.md test-require:98 | b | analyzer `require-in-tests`: `assert.*` called directly in a `TestXxx` body or a `t.Run` callback; accepts `assert.*` inside double func literals and in `EventuallyWithT` callbacks on `*assert.CollectT` (guard-designer's own example) | high |
| b-parent-t-in-subtest ([t-scope](t-scope/README.md)) | Inside `t.Run`, assert with the subtest's `t` | go.md testify-traps:1272 | b | analyzer: inside a `t.Run` callback, a call to `require.New(x)`/`assert.New(x)` result built outside it, or any `require.*(x, ...)` where `x` is the outer `*testing.T` rather than the callback's parameter | high |
| b-cleanup-not-defer ([cleanup-not-defer](cleanup-not-defer/README.md)) | A setup helper registers teardown with `t.Cleanup`, not `defer` | go.md test-helper:568 | b | analyzer: a non-Test function in `_test.go` that takes `*testing.T`, calls `t.Helper()`, and contains a `DeferStmt` | med (a helper may defer a lock unlock) |
| b-t-context-in-cleanup ([t-scope](t-scope/README.md)) | Cleanup does not use `t.Context()`, which is already cancelled | go.md t-context-cleanup:1266 | b | analyzer: a func literal passed to `t.Cleanup` that calls `t.Context()` or `b.Context()` | high (a ctx captured from before is not seen) |
| b-test-names ([test-names](test-names/README.md)) | Outer test is `Test<Subject>` or `Test<Type>_<Method>`, alone or followed by a sentence; `t.Run` names have no `/` or non-printing characters | go.md test-names:493 | b | analyzer: in a `TestXxx` function name the subject starts with a capital, and a sentence has no empty part and at least one word starting lower-case; `Test<Type>_<word>` fails when the word is, but for case, an exported method of that type in the package under test and no method has that exact name; string-literal first args to `t.Run` and table `name` fields must not contain `/` or `unicode.IsPrint == false` runes. A name is read this way: after `Test`, the part before the first `_` is the type, function or feature; the next part is the method when it starts with a capital; every other part is a word of the sentence, so a sentence that starts with a capitalised name (`TestRun_Tailscale_is_missing`) has that name read as the method | med (a method in lower case followed by more words reads as a sentence) |
| b-test-messages | Every `require` assertion carries a message; it does not start with "should" | go.md test-messages:580 | b | analyzer: `require.Equal`, `require.ErrorIs` and the like called with no `msgAndArgs`; or a message literal matching `(?i)^should` | med (the rule's wording does not say every assertion; owner to confirm) |
| b-test-time-utc ([ruleguard](ruleguard/README.md)) | Builder defaults and expected times use `time.Date(..., time.UTC)` | go.md test-time:1134 | b | `errwrap` analyzer over `_test.go` and `internal/testsetup/a`: `time.Date(..., loc)` where `loc` is not `time.UTC`, and `time.Local` passed to `time.Date`, `In` or `ParseInLocation` or compared with `==`/`!=` | high |
| b-proto-compare ([proto-compare](proto-compare/README.md)) | Protobuf messages compare with `cmp.Diff(..., protocmp.Transform())`, never `require.Equal` | go.md test-protobuf:109 | b | analyzer: `require.Equal`/`assert.Equal` whose argument type implements `proto.Message`; and `cmp.Diff` without a `protocmp.Transform()` argument | high |
| b-mock-test-t ([mock-test-t](mock-test-t/README.md)) | A testify mock calls `.Test(t)` before use | go.md coord-doubles:684 | b | analyzer: in a test function, a value of a type embedding `mock.Mock` on which `.On(` is called with no `.Test(` call on it in the same function or in a `Build(t)` it came from | med |
| b-builders-a ([builders-a](builders-a/README.md)) | `internal/testsetup/a` builders: `Build()` takes no `*testing.T`, returns a value, methods carry no doc comments, the type's name ends in `Builder` | go.md builders-a:941 [Test data builders] | b | analyzer limited to package path `*/testsetup/a`: method `Build` with parameters or a pointer result; a doc comment on a method of a type with a `Build` method; such a type's name not ending in `Builder` | high |
| b-builders-static-ids ([builders-a](builders-a/README.md)) | A builder sets a static UUID, never a random one | go.md builders-ids:969; S: isolated-test-execution.md realistic-deterministic-defaults | b | `forbidigo` `^uuid\.(New|NewV7|NewRandom)` scoped to `internal/testsetup/a` by path (an install once the path is known; listed here as it needs project layout) | high |
| b-flag-names ([flag-names](flag-names/README.md)) | Command-line flag names are kebab-case | go.md flag-names:1381 | b | analyzer: first string argument of `flag.String`/`Int`/`Bool`/`Duration`/`Var` and the `pflag`/cobra `Flags().X` forms must match `^[a-z0-9]+(-[a-z0-9]+)*$` | high |
| b-flags-in-main ([flag-names](flag-names/README.md)) | Only `package main` defines flags | go.md coord-globals:795 | b | analyzer: a call to `flag.String` and the like (or `flag.CommandLine`) in a package not named `main` | high |
| b-cmd-layout ([cmd-layout](cmd-layout/README.md)) | Each `package main` is in `cmd/<name>/`; no `pkg/` directory | go.md layout-cmd:162, pkg-internal:149 | b | CI script over `go list -f '{{.Name}} {{.Dir}}' ./...`: a `main` package outside `cmd/*/` (unless `.bjornstack/conventions.md` records the root exception), or any `pkg/` directory | high |
| b-grab-bag-pkg ([cmd-layout](cmd-layout/README.md)) | No package named for a technical role | go.md proto-packages:1396; T: structure-is-intent.md no-grab-bag-packages, be-your-name.md overloaded-names; S: domain-first-packaging.md name-for-domain | b | CI script or analyzer: package name in `utils, util, helpers, common, misc, shared, models, types, base, lib` (revive `var-naming` may cover some names; unverified) | high |
| b-ctx-background ([ctx-keys](ctx-keys/README.md)) | `context.Background()` only in `main`, `init`, `TestMain` and the `XxxContext` shim | go.md ctx-sources:266 | b | analyzer: a `context.Background()` call whose enclosing function is not `main`/`init`/`TestMain` and that is not the body of a deprecated wrapper; `contextcheck` covers the "has a ctx but makes a new one" half (an install) | med |
| b-ctx-key-unexported ([ctx-keys](ctx-keys/README.md)) | Each ctx value has an unexported key type | go.md ctx-scope:246 | b | analyzer: the key argument of `context.WithValue` has an exported named type or a type from another package | high |
| b-defer-close-written ([defer-close-written](defer-close-written/README.md)) | No discarded `Close` on a file that was written | go.md err-check:1230 | b | analyzer: a discarded `x.Close()` (bare, deferred or `_ =`) where `x` came from `os.Create` or `os.OpenFile` with a write flag in the same function, except `_ = x.Close()` in an `err != nil` branch that returns an error, when a later `Close` is checked | med (files opened elsewhere are not traced) |
| b-share-backing | An exported method returning a slice or map the type holds returns a copy | go.md share-backing:1253 [Go pitfalls] | b | analyzer: in an exported method, `return r.f` where `f` is a slice or map field of the receiver; and `r.f = p` where `p` is a slice or map parameter | low (rule allows a documented "do not modify"; nolint for those) |
| b-enum-start ([enum-start](enum-start/README.md)) | An `iota` enum starts at one | go.md enum-start:1371 | b | analyzer: a const block whose first spec is a bare `iota` (not `iota + 1`) and whose type is a named integer type | med (zero-as-default cases take nolint) |
| b-bb-file-header ([bb-file-header](bb-file-header/README.md)) | A black-box test file starts with a comment, then a blank line, then `package` | go.md bb-file-header:1014 | b | analyzer or script over the black-box path: the file's first comment group must end at least two lines before the `package` clause | high |
| b-bb-suite-require ([bb-suite-require](bb-suite-require/README.md)) | Suite assertions go through `s.Require()` | go.md bb-infra:1032 | b | `bbsuiterequire` go/analysis analyzer (bs-arnv): on a receiver implementing `suite.TestingSuite`, calls `s.Equal`, `s.NoError` and other assertion methods; testifylint `suite-extra-assert-call` `mode: require` may already cover it (check first) | med |
| b-scrub-domain-tags | Domain types carry no wire or validation tags | go.md scrub-boundary:356, scrub-validate:363; S: scrub-on-entry.md construct-domain-object | b | analyzer: struct fields with `json`, `yaml`, `xml` or `validate` tags in packages the project lists as domain packages | med (needs the domain list) |
| b-external-types-in-domain | Third-party types do not appear in domain signatures | S: domain-first-packaging.md wrap-external-at-boundary | b | analyzer: exported function or method signatures in listed domain packages mention a type from a package outside the stdlib and the module | med |
| b-coord-ctor-sets-all | A coordinator's constructor sets every field | go.md coord-inject:677 | b | analyzer: in `func New<T>(...) *T`/`T`, the returned composite literal of `T` names every field; or `exhaustruct_v5` with `enforce-patterns` limited to those types (an install, needs the list) | med |
| b-table-every-field | Each table case names and sets every field | go.md test-table:501; S: parameterized-test-structure.md define-every-field | b | `exhaustruct_v5` on `_test.go` for anonymous case structs, or an analyzer: a composite literal element of a `[]struct{...}` ranged with `t.Run` sets every field by name | med |
| b-old-forms-sync | Recorded old forms drive the depguard allow-lists | S: recorded-old-forms.md keep-conventions-record; go.md old-forms:1072 | b | CI script: parse `.bjornstack/conventions.md` entries and fail when `.golangci.yml`'s depguard/forbidigo exceptions name a package no entry records | low (entry format is prose today) |
| b-flag-expiry ([conv-flag-registry](conv-flag-registry/README.md)) | A rollout flag carries a dated expiry marker; CI escalates past the date | go.md proto-flag-expiry:1411; S: flag-your-changes.md name-and-classify-flag, remove-rollout-flags | b | CI script: grep markers `// flag-expiry: YYYY-MM-DD <flag>`; fail on a past date; a flag registration call with no marker beside it fails | low (needs a flag-system convention: what a registration looks like) |
| b-tidy-commits | A structural commit keeps the same tests, each checking what it checked before | go.md proto-tidy:1416; S: tidy-or-change.md tests-pass-unmodified; T: many-more-much-smaller-steps.md mixed-structural-behavioral | b | CI script over the branch: a commit marked structural (a trailer such as `Change: structural`) that adds or removes a test or table case (a moved or renamed one counts as the same), or changes an assertion other than by identifier renames or in how it calls the code, fails; a changed call, as `Sum(a, b)` to `Sum(ctx, a, b)`, is left to judgment, as a setup edit is | low (needs the marker and a rename and move detector; whether the code's new shape requires a setup edit or a changed call is judgment) |
| b-bb-budget | One happy and one unhappy black-box test per feature file; a third states why | go.md proto-bb-budget:1403; S: testing.md budget-each-layer, testing__black-box-integration.md one-happy-one-unhappy | b | script: count `TestXxx` per black-box file; more than two needs `//nolint:bb-budget // <why no unit test catches it>` | low |
| b-fuzz-parsers | A function parsing untrusted input has a fuzz test | go.md test-fuzz:661 | b | script: exported `Parse*`/`Decode*`/`Unmarshal*` functions in packages with no `FuzzXxx` | low (names are a proxy for "untrusted input") |

## (c) Not mechanically checkable

List column: `c→b-with-convention` means a convention from
[Conventions that unlock guards](#conventions-that-unlock-guards) makes
the row, or the part the last column names, mechanically checkable; `c`
means it stays. "Why" is why the row is not mechanical as code is
written today; the last column names the convention and what stays
judgment, or why no convention helps.

| ID | Rule | Source | List | Why | With a convention |
|---|---|---|---|---|---|
| c-go-conventions | Follow standard Go conventions | go.md go-conventions:38 | c | an umbrella; its checkable parts are the (a) linters | none: each checkable part is already its own row |
| c-tool-coverage ([conv-cover-script](conv-cover-script/README.md)) | Coverage flags | go.md tool-coverage:88 | c→b-with-convention | a how-to for a coverage run, nothing to reject | v-cover-script: `-cover` without `-coverpkg=./...` outside the one coverage script fails. Judgment left: none |
| c-bb-infra-real ([conv-bb-real-infra](conv-bb-real-infra/README.md)) | Black-box tests run real infrastructure | go.md tool-bb-infra:119, bb-infra:1032 | c→b-with-convention | "real" vs an imitation needs judgment; `TestMain` contents too | v-bb-real-infra: `internal/test/` starts infrastructure only through testcontainers-go or compose, and imports no listed imitation. Judgment left: the imitation list |
| c-test-artifacts ([conv-test-writes](conv-test-writes/README.md)) | Inspection files go in `t.ArtifactDir()` | go.md test-artifacts:133 | c→b-with-convention | whether a written file is for a person to inspect is intent | v-test-writes: a test writes files only under `t.TempDir()` or `t.ArtifactDir()`. Judgment left: which of the two |
| c-pkg-naming | Package named for the domain it owns | go.md pkg-naming:143; S: domain-first-packaging.md identify-domains | c | "domain noun" is judgment; only the deny-list half is b-grab-bag-pkg | none: a marker or allow-list of domain nouns restates the same judgment once per package, made by the author it would check |
| c-export-for-test ([conv-external-tests](conv-external-tests/README.md)) | Never export a detail for a test | go.md pkg-internal:149; S: intentionally-public.md unexported-need-is-signal | c→b-with-convention | why a name was exported is intent | v-external-tests (in go.md already): an export whose only references are in `_test.go` files was exported for a test. Judgment left: none in an application module; a library's outside callers are not seen |
| c-iface-consumer ([conv-outside-interface](conv-outside-interface/README.md)) | Interface declared by its consumer, only methods it calls; implementer returns concrete | go.md iface-consumer:196 | c→b-with-convention | the allowed exceptions (product interface, runtime choice) need judgment; `ireturn` would fire on each of them | v-outside-interface: the exceptions carry `//bs:implemented-outside`; an unmarked exported interface its own package implements, a function returning one, or a consumer interface with a method its package never calls fails. Judgment left: placing the marker |
| c-ctx-scope-data ([conv-ctx-value-packages](conv-ctx-value-packages/README.md)) | ctx carries no business data | go.md ctx-scope:246 | c→b-with-convention | which values are "settings the whole program needs" is judgment | v-ctx-value-packages: `context.WithValue` only in listed packages. Judgment left: adding a package to the list, once |
| c-ctx-retrofit ([conv-xxx-context](conv-xxx-context/README.md)) | `XxxContext` beside an exported function | go.md ctx-retrofit:281 | c→b-with-convention | depends on who calls it; a-apidiff catches the break itself | v-xxx-context (in go.md already): where `Xxx` and `XxxContext` are both exported, `Xxx` is deprecated and only calls `XxxContext`. Judgment left: whether to retrofit or change in place |
| c-err-identity ([conv-errors-is-as](conv-errors-is-as/README.md)) | A failure gets an identity only if a caller handles it differently | go.md err-identity:300; S: failure-identity.md give-failure-identity | c→b-with-convention | needs knowledge of every caller's handling | v-errors-is-as (in go.md already): an identity no non-test `errors.Is`/`As`/`AsType` names has no caller that handles it. Judgment left: none in an application module; libraries are out |
| c-err-edge-verb ([conv-role-directives](conv-role-directives/README.md)) | `%v` at the edge, `%w` above it | go.md err-wrap-verb:1154, err-unwrap:1170; S: failure-identity.md translate-at-entry | c→b-with-convention | which unit is the edge is a design fact no code marks | v-role-directives: `//bs:edge` marks the edge; the verb, and `Unwrap` on error types, follow from it. Judgment left: the marker; a caller-supplied collaborator's error takes nolint |
| c-scrub-validate ([conv-scrub-shape](conv-scrub-shape/README.md)) | Validate every acted-on field at the boundary, list every violation | go.md scrub-validate:363; S: scrub-on-entry.md (all steps) | c→b-with-convention | "acted-on" and "valid" are domain facts; gosec G115 would fire past the boundary too | v-scrub-shape: every wire input field is tagged or read in `Validate`, `validate:"-"` marks it not acted on; G115 runs inside scrub functions only. Judgment left: the constraints and each `-` |
| c-scrub-collect ([conv-scrub-shape](conv-scrub-shape/README.md)) | Typed rejection at the boundary, Join inside | go.md scrub-collect:378 | c→b-with-convention | whether a caller branches on the result is not in the code at hand | v-scrub-shape: a `scrub*` function returns the rejection type, never a Join. Judgment left: other places a caller branches |
| c-time-external ([conv-time-unit-names](conv-time-unit-names/README.md)) | Instants as `time.Time`, periods as `Duration`, local times with zone | go.md time-external:448; S: utc-computation.md utc-unless-one-zone-matters, convert-to-utc-on-entry, compute-in-its-zone, local-time-only-for-people | c→b-with-convention | whether an int is a period, or a time is "set by a clock", is meaning | v-time-unit-names (extends go.md time-external): an integer named for time must end in its unit. Judgment left: names outside the word list, and the local-time half |
| c-time-add | `AddDate` vs `Add` by intent | go.md time-add:1146 | c | intent | none: both forms are right for some intent; a convention would rename the choice, not record it |
| c-test-case-names ([conv-test-type-method](conv-test-type-method/README.md)) | Case names are sentences without what the outer test's name starts with: the type and method, the function or the feature | go.md test-names:493, test-case-names:521; T: be-your-name.md vague-test-names; S: parameterized-test-structure.md every-test-named-branch-free | c→b-with-convention | sentence quality is judgment (the character rules are b-test-names) | v-test-type-method (in go.md already): a case name holding the outer test's type, function, feature or method as whole words fails; a word of the sentence does not. A name is read this way: after `Test`, the part before the first `_` is the type, function or feature; the next part is the method when it starts with a capital; every other part is a word of the sentence, so a sentence that starts with a capitalised name (`TestRun_Tailscale_is_missing`) has that name read as the method. Judgment left: sentence quality |
| c-test-table-shape | Cases needing different setup are separate tests; 3+ cases become a table | go.md test-table:501; S: parameterized-test-structure.md individual-tests-for-few, encode-assertion-difference | c | "fundamentally different setup" is judgment | none: no code shape says two setups differ in kind |
| c-test-whole-value ([conv-test-a-builders](conv-test-a-builders/README.md)) | Compare the whole value, `want` from the same builder | go.md test-whole-value:590; S: whole-object-assertion.md (all steps), test-data-builders.md builders-for-input-and-expected | c→b-with-convention | a field-by-field detector fires on legitimate fallbacks (step 2); testifylint `encoded-compare` covers only JSON strings | v-test-a-builders (in go.md already): a struct literal of a type `internal/testsetup/a` builds fails, and so does `require.Equal` on two fields. Judgment left: step 2 fallbacks, by nolint |
| c-test-sut-options | Options function for the code under test | go.md test-sut-options:608 | c | "more than the type needs" is judgment | none: nothing in code records whether a builder would be too much |
| c-test-isolation-identity ([conv-test-scope](conv-test-scope/README.md)) | Each black-box test works under its own identity | go.md test-isolation:627; S: isolated-test-execution.md unique-identity-per-test, factories-not-fixtures | c→b-with-convention | needs runtime data flow; a-shuffle catches the failures it causes | v-test-scope: each black-box test calls the scope helper, and request ids come from it. Judgment left: whether all state is scoped |
| c-test-eventually | Wait with `require.Eventually` | go.md test-eventually:667 | c | beyond a-no-sleep-in-tests, "asynchronous outcome" is judgment | none: a-no-sleep-in-tests and b-no-test-logic already reject the hand-written waits; what is left no convention marks |
| c-coord-doubles ([conv-role-directives](conv-role-directives/README.md)) | Every direct collaborator doubled; doubles check arguments; mock only for step 3.3 case 2 | go.md coord-doubles:684, coord-inject:677; S: testing__unit.md double-every-collaborator, real-inputs-no-doubles, compare-output | c→b-with-convention (the doubled half) | which calls are direct collaborators needs classifying the code | v-role-directives: a `//bs:coordinator`'s constructor takes only doubles in its tests. Judgment left: whether doubles check arguments, and the fake or mock choice |
| c-coord-doubles-story | Double builder methods named per call in call order | go.md coord-doubles-story:734 | c | naming and "hides what a test checks" are judgment | none: naming a method for an event is judgment |
| c-doubles-home ([conv-double-names](conv-double-names/README.md)) | Where a double lives | go.md doubles-home:744 | c→b-with-convention (the "no production package exports a double" half) | "stateful" and "a second file in its domain needs it" are judgment | v-double-names: a double's name says it is one, so an exported one outside `internal/testsetup/a` fails. Judgment left: when a stateful double moves |
| c-coord-count | About N+1 tests | go.md coord-count:761; S: testing__unit.md n-plus-one-tests | c | guidance, not a count, by the rule's own words | none: the rule asks for no count to check |
| c-coord-logic ([conv-role-directives](conv-role-directives/README.md)) | No business logic in a coordinator | go.md coord-logic:778; T: compute-or-coordinate.md logic-apart-from-collaborators, mapping-holds-no-business-rules; S: testing__unit.md classify-code-under-test | c→b-with-convention (the branching half) | coordination vs computation is the judgment the tenet asks for | v-role-directives: a `//bs:coordinator` type's methods branch only on `err`, `ok` or, when marked as handling failures, an error identity. Judgment left: the marker, and a branch-free transform that needs tests of its own |
| c-coord-globals ([conv-role-directives](conv-role-directives/README.md)) | A coordinator reads no mutable global but metrics | go.md coord-globals:795 | c→b-with-convention | `gochecknoglobals` cannot tell metrics or sentinels from state; the flag half is b-flags-in-main | v-role-directives: a `//bs:coordinator` type's methods read no package-level var but `Err*` and metric types. Judgment left: the marker |
| c-func-options ([conv-option-interface](conv-option-interface/README.md)) | Variadic `Option`s, no option structs | go.md func-options:810 | c→b-with-convention | whether a struct "only carries one function's arguments" is judgment | v-option-interface (in go.md already, plus a name list): `Option` is an interface with `apply`, and no exported function takes a `*Options`-named struct last. Judgment left: a domain struct with such a name, by nolint |
| c-generics | Type parameters earned at three cases | go.md generics:830; T: earned-abstraction.md single-use-abstraction, helper-from-two-cases; S: earned-abstraction.md (all steps) | c | counting cases of a concept needs understanding the domain | none: a marker on a type parameter would restate the count |
| c-zero-value | Zero value usable for types without invariants | go.md zero-value:843 | c | which types have invariants is judgment | none: "the zero value works" is behaviour; a shape such as "constructor if and only if invariants" gives a guard nothing to run |
| c-fail-loud ([conv-panic-shape](conv-panic-shape/README.md)) | Panic only for broken invariants; recover only in two places | go.md fail-loud:853 | c→b-with-convention | why a panic or recover is there is intent; the exit half is a-deep-exit | v-panic-shape: a panic says which allowed case it is, and `recover` sits only in marked functions. Judgment left: whether the invariant is really broken |
| c-doc-content ([conv-identity-documented](conv-identity-documented/README.md)) | Doc says what it takes, returns, how it fails; nothing obvious | go.md doc-comments:919; S: say-it-once.md (steps 1-5) | c→b-with-convention (the error-identity half) | content quality; presence is a-doc-exported | v-identity-documented (in go.md already): a function that returns its package's identity names it in its doc. Judgment left: the rest of the content |
| c-builders-states ([conv-test-a-builders](conv-test-a-builders/README.md)) | Named states and edge-case variants; `With*` after two `Modify` uses | go.md builders-modify:952, builders-states:957; S: test-data-builders.md named-modifiers, named-state-methods, declare-edge-cases | c→b-with-convention (the `Modify` and edge-case halves) | "recurring" and "same field in two tests" need cross-test history; low value to script | v-test-a-builders (in go.md already, plus the name `EdgeCases()`): a field set by `Modify` in two tests, or a builder with no `EdgeCases()`, fails. Judgment left: which multi-field states recur |
| c-compliance-suite ([conv-compliance-names](conv-compliance-names/README.md)) | Two implementations get one suite | go.md compliance-suite:981; S: compliance-test-suites.md (all steps) | c→b-with-convention | finding "two implementations of a boundary interface" is possible, but whether a double counts and which scenarios exist is judgment | v-compliance-names (in go.md already): an interface with two implementers, or one and a `internal/testsetup/a` double, has `<pkg>test.<Iface>Test` and every implementer calls it. Judgment left: the scenarios |
| c-bb-setup | Black-box setup through the public interface; no test-only flags | go.md bb-setup:1022 | c | which flags are test-only is intent (the `testing.Testing()` half is a-no-testing-testing) | none: a "test-only" or "production" mark on a flag is the same judgment, made by the author it would check |
| c-test-http ([conv-role-directives](conv-role-directives/README.md)) | Handler tests via `ServeHTTP`; edge tested through the real client | go.md test-http:1045; S: testing__contract.md | c→b-with-convention | which unit is the edge is a design fact | v-role-directives with the `internal/test/` path: a unit test serving its own handler fails, and a `//bs:edge` package that calls a network service has tests that run a test server. Judgment left: the marker |
| c-flag-test ([conv-flag-registry](conv-flag-registry/README.md)) | A flagged change runs with the flag off and on | go.md flag-test:1064; S: flag-your-changes.md wire-behind-flag-off | c→b-with-convention | no code marks which behaviour a flag guards | v-flag-registry: every registered flag is passed to the off-and-on helper in some test. Judgment left: what each run asserts |
| c-iface-grow ([conv-outside-interface](conv-outside-interface/README.md)) | Grow an interface others implement with a new one | go.md iface-grow:1108 | c→b-with-convention | who implements it is outside the repo; a-apidiff catches the break | v-outside-interface: a marked interface never gains a method. Judgment left: the marker |
| c-err-pitfalls-facts ([conv-pointer-identity](conv-pointer-identity/README.md)) | `errors.Join` matching, `errors.As` into a value, `EquateErrors`, `net.Error.Timeout` and ctx | go.md err-join-match:1180, err-as-pointer:1186, err-equate-errors:1210, err-timeout-ctx:1199 | c→b-with-convention (err-as-pointer only) | facts about Go, not rules; err-as-pointer needs to know what the callee returns (vet's `errorsas` catches only the panicking case) | v-pointer-identity: identities are always pointers, so `errors.As` into a value fails. The other three stay c: facts with nothing to reject |
| c-nil-slice-want | `want` matches the code's nil-ness | go.md nil-slice-want:1243 | c | which nil-ness the contract needs is intent | none: the rule already fixes the convention (nil for empty); matching `want` to it needs the code's result |
| c-modern-traps | Traps of modern forms | go.md modern-traps:1286 | c | whether `cmp.Or`'s arguments are costly or `0` is valid is judgment | none: each trap turns on what the arguments cost or mean |
| c-goroutines-lifetime ([conv-goroutine-groups](conv-goroutine-groups/README.md)) | A goroutine has a way to wait and to stop | go.md goroutines:1334 | c→b-with-convention (the wait half) | statically hard; a-goleak catches it at run time | v-goroutine-groups: goroutines start only from a group whose `Wait` is called. Judgment left: the signal that stops it |
| c-log-once ([conv-err-attr](conv-err-attr/README.md)) | Handle an error once; middleware logs requests | go.md log-style:1347 | c→b-with-convention (the handle-once half) | "handles" vs "returns" across units is judgment | v-err-attr (in go.md already): a function that logs an error under `err` and returns it fails. Judgment left: the middleware half |
| c-proto-reviews | Mutants and break-the-claims reviews | S: review-by-experiment.md plant-mutants, break-each-claim, check-left-mutants | c | reviewer procedures, not code properties | none: not a property of code |
| c-tenet-names | Names say what the code does | T: be-your-name.md names-that-say-nothing, overloaded-names | c | meaning of a name is judgment; an identifier deny-list fires on fine local uses | none: meaning |
| c-consistency | Equivalent cases look alike | T: consistent-beats-correct.md inconsistency-forces-investigation | c | "equivalent" is judgment | none: each convention here is one way to make cases alike, but which cases are equivalent stays judgment |
| c-replay ([conv-event-store-writer](conv-event-store-writer/README.md)) | Changes only via stored events | T: design-for-replay.md (all violations) | c→b-with-convention (state-only-from-projectors only) | architecture across components; not visible in one package | v-event-store-writer: only the store and marked projectors import the database driver. Judgment left: act-only-after-stored ordering and idempotent reactions |
| c-signals | A change ships with failure signals | T: dont-fly-blind.md no-failure-signals, vanity-metrics | c | which signal fits a risk is judgment | none: a required metric per handler would be the vanity metric the tenet warns of |
| c-highlight | Shared part once, cases show what differs | T: highlight-the-difference.md buried-variations | c | `dupl` fires on legitimate repetition (Earned Abstraction keeps duplication under three) | none: what differs is meaning |
| c-small-steps | One concern per change | T: many-more-much-smaller-steps.md shared-rollback-fate; S: thin-vertical-slice.md, testing__outside-in-loop.md, tidy-or-change.md steps 1-4, 6 | c | "concern" is judgment; the test-file half is b-tidy-commits | none: b-tidy-commits already holds the marker half |
| c-shared-fate-services | No shared data store between services | T: no-shared-fate.md shared-state-between-services; S: boundary-communication.md (all steps) | c | spans repositories and deployments | none: no shape in one repository shows another service's store |
| c-pbp-review ([conv-agreed-deviation](conv-agreed-deviation/README.md)) | A deviation was agreed by a second person | T: practicality-beats-purity.md self-approved-deviation | c→b-with-convention (a reference exists) | needs review history; the reason half is a-nolint-reason | v-agreed-deviation: a deviation's nolint names an agreement entry in .bjornstack/conventions.md. Judgment left: whether the agreement stress-tested it |
| c-structure | The tree shows boundaries | T: structure-is-intent.md tree-shows-boundaries | c | "communicates" is judgment | none: b-cmd-layout and b-grab-bag-pkg hold the fixed-layout part |
| c-layer-selection | Pick the test layer; push tests down; escaped bugs get a black-box test | S: testing.md start-from-walking-skeleton, push-tests-down, layer-by-what-you-verify, escaped-bug-lowest-layer, adds-something-new | c | needs knowing what each test proves | none: what a test proves is meaning |
| c-time-in-tests | How tests get times; fixed times far from boundaries | S: time-in-tests.md how-tests-get-times, fixed-times-far-from-boundaries | c | "boundary the outcome depends on" is domain | none: b-test-time-utc covers the zone half; a single fixed instant cannot know the code's boundaries |
| c-flag-design | Decide, name and activate flags | S: flag-your-changes.md decide-what-needs-flag, activate-progressively | c | design and operations decisions | none: decisions, not code |
| c-old-forms-review ([conv-conventions-record](conv-conventions-record/README.md)) | Review the old-forms record periodically | S: recorded-old-forms.md review-record-periodically | c→b-with-convention (the reminder) | a process step | v-conventions-record: each entry carries a review date that CI escalates. Judgment left: the review |
| c-public-surface | Exports form a coherent surface | S: intentionally-public.md default-unexported, promote-on-concrete-need, evaluate-before-exporting, shape-coherent-surface | c | coherence is judgment; unused exports are a-unused-exports | none: coherence is judgment |
| c-type-placement | Types live where their invariants are enforced | S: domain-first-packaging.md type-where-invariants-enforced | c | which package enforces invariants is design | none: v-role-directives' `domain` mark says which packages are domains, not which one owns a type |

Rows that stay (c), by why:

- Meaning or intent no shape records: c-time-add,
  c-test-table-shape, c-test-sut-options, c-coord-doubles-story,
  c-generics, c-zero-value, c-nil-slice-want, c-modern-traps,
  c-tenet-names, c-consistency, c-highlight, c-signals, c-structure,
  c-layer-selection, c-time-in-tests, c-public-surface,
  c-type-placement.
- A marker would restate the judgment, set by the author it would
  check: c-bb-setup, c-pkg-naming.
- Already covered by other guards, nothing left a convention reaches:
  c-go-conventions, c-test-eventually, c-small-steps.
- Guidance, process or not code: c-coord-count, c-proto-reviews,
  c-flag-design, c-shared-fate-services.

## Conventions that unlock guards

These are proposals; only the owner decides them, and none is recorded
as a decision. A convention earns its cost when one judgment, made once
(placing a marker, naming a package in a list), turns many later
occurrences into binary checks. It does not when the marker is as hard
to set as the rule is to follow, each time: that is why c-bb-setup and
c-pkg-naming stay.

Two kinds:

- **In go.md already**: the convention is a go.md rule today, so the
  row's named half was sorted into (c) too early. Cost is the guard
  alone.
- **New**: code must change to follow it.

What the guard branches showed about such conventions:

- A path convention works when it is fixed: `guards/depguard` scopes
  its black-box rule by the `internal/test/` path (bs-o3yj) and its
  old-form exception by a package path, with no false positive on its
  examples. Its one trap was matching: a deny entry is a prefix, so
  `encoding/json` also denied `encoding/json/v2` until written
  `encoding/json$`.
- A record without a format leaks: `guards/cmd-layout` lifts its root
  `main` check for any `.bjornstack/conventions.md` line that mentions
  `layout-cmd`, since no entry format exists, so an unrelated mention
  is a false negative. v-conventions-record answers that.
- A nolint is a marker of last resort: `guards/enum-start` reports 124
  enums in the standard library, 49 of them a zero member named
  `Invalid`, `Unknown` and the like, each needing
  `//nolint:enumstart // <why>`. Where the exceptions are that common,
  a positive marker on the exception (as v-outside-interface does)
  costs less than a nolint on each.

Directive comments use the Go directive form `//bs:<name>` (no space
after `//`), which `go doc` hides, as it does `//go:` and `//nolint:`.

### Ranking

Rows unlocked against cost, best first. Cost counts code to change and
how far it pulls from Go idiom; a new guard's build effort counts as
in the build order.

| Rank | Convention | Kind | Rows unlocked | Cost | Conflict |
|---|---|---|---|---|---|
| 1 | v-role-directives | new | 5: c-err-edge-verb, c-coord-logic, c-coord-doubles, c-coord-globals, c-test-http (and feeds four (a)/(b) rows' domain lists) | medium: one line per edge package and coordinator type; analyzers | none (the path alternative conflicts with proto-packages) |
| 2 | v-test-a-builders | in go.md | 2: c-test-whole-value, c-builders-states | low: the name `EdgeCases()` | none |
| 3 | v-errors-is-as | in go.md | 1: c-err-identity | none (a-errorlint) | none |
| 4 | v-external-tests | in go.md | 1: c-export-for-test | none (a-test-pkg) | none |
| 5 | v-err-attr | in go.md | 1: c-log-once | none | none |
| 6 | v-test-type-method | in go.md | 1: c-test-case-names | none (b-test-names) | none |
| 7 | v-identity-documented | in go.md | 1: c-doc-content | none | none |
| 8 | v-compliance-names | in go.md | 1: c-compliance-suite | none | none |
| 9 | v-xxx-context | in go.md | 1: c-ctx-retrofit | none | none |
| 10 | v-option-interface | in go.md | 1: c-func-options | low: a name list | none |
| 11 | v-outside-interface | new | 2: c-iface-consumer, c-iface-grow | low: a marker on the few exported interfaces | none |
| 12 | v-ctx-value-packages | new | 1: c-ctx-scope-data | very low: a path list | none |
| 13 | v-cover-script | new | 1: c-tool-coverage | very low | none |
| 14 | v-panic-shape | new | 1: c-fail-loud | low: panic messages and two markers | none |
| 15 | v-test-writes | new | 1: c-test-artifacts | low | none |
| 16 | v-conventions-record | new | 1: c-old-forms-review (and b-old-forms-sync) | low: a field per entry | tension with recorded-old-forms |
| 17 | v-bb-real-infra | new | 1: c-bb-infra-real | low | none |
| 18 | v-time-unit-names | new (extends go.md) | 1: c-time-external | low: renames | none |
| 19 | v-scrub-shape | new | 2: c-scrub-validate, c-scrub-collect | medium: a `Validate` method or tags on every wire input field | none |
| 20 | v-flag-registry | new | 1: c-flag-test (and b-flag-expiry) | medium: one flags package and a test helper | none |
| 21 | v-pointer-identity | new | 1: c-err-pitfalls-facts (err-as-pointer) | low | narrows doc-comments |
| 22 | v-double-names | new | 1: c-doubles-home (half) | low: renames | none |
| 23 | v-test-scope | new | 1: c-test-isolation-identity | low to medium | none |
| 24 | v-agreed-deviation | new | 1: c-pbp-review (a reference only) | low: an entry per deviation | none; heavier than err-check asks |
| 25 | v-goroutine-groups | new | 1: c-goroutines-lifetime (wait half) | medium: every `go` statement | conflicts with go.md goroutines |
| 26 | v-event-store-writer | new | 1: c-replay (one violation) | high: architecture | tension with Earned Abstraction |

The in-go.md conventions rank above most new ones because they cost
nothing to adopt; v-role-directives ranks first as the one new
convention that unlocks five rows. Below rank 18 each convention buys
one row, or half of one, with real code change.

### v-role-directives

A package that talks to an outside system and translates its errors
says so in its package doc file; a coordinator type says so on its
declaration. A third value, `domain`, names domain packages, which
a-sibling-domains, b-scrub-domain-tags, b-external-types-in-domain and
b-coord-ctor-sets-all now take from a hand-kept list.

```go
// Package pgstore stores orders in PostgreSQL.
//
//bs:edge
package pgstore

//bs:coordinator
type Checkout struct {
	carts  cartGetter
	prices func(Cart) (Total, error)
	orders orderSaver
}
```

Rows unlocked, each an analyzer reading the directives (go/analysis,
package facts so a package's role is known to its importers):

- c-err-edge-verb: outside `//bs:edge` packages, `fmt.Errorf` that
  passes an `error` to `%v` or `%s` fails; inside, `%w` fails unless
  its argument is `ctx.Err()`, `context.Canceled`,
  `context.DeadlineExceeded` or an error identity this module declares,
  and an error type with an `Unwrap` method fails (err-unwrap). A
  caller-supplied collaborator's error, such as from an `io.Reader`
  passed in, takes `//nolint:edge-verb // <why>`.
- c-coord-logic: in methods of a `//bs:coordinator` type, an `IfStmt`
  whose condition is not `err != nil`, `err == nil` or a bare `ok`/`!ok`
  fails, and so do `SwitchStmt`, `TypeSwitchStmt`, `ForStmt` and
  `RangeStmt`. A unit whose job is handling a failure is marked
  `//bs:coordinator handles-failure`, which also allows branches on
  `errors.Is` and `errors.As`.
- c-coord-doubles: the doubled half. A `//bs:coordinator` type's fields
  that are not settings are interface or func types; in its package's
  tests, each argument to its constructor is a func literal, a value of
  a type declared in a `_test.go` file or `internal/testsetup/a`, or `t.Context()`.
- c-coord-globals: methods of a `//bs:coordinator` type reference no
  package-level `var` except `Err*` values and values of the metrics
  library's types (one configured import path).
- c-test-http: with the `internal/test/` path (bs-o3yj), a `_test.go`
  outside `internal/test/` that passes a handler of the package under test to
  `httptest.NewServer` fails (call `ServeHTTP`); the tests of a
  `//bs:edge` package that calls a network service call
  `httptest.NewServer`/`NewTLSServer` or start a container, and declare
  no type whose method set covers the client interface the edge wraps.

Stays judgment: whether a package is an edge and a type a coordinator,
decided once per unit and visible in review; a transform with no branch
that still needs tests of its own (coord-logic); whether a double
checks its arguments.

Cost: one directive per edge package and per coordinator type; code
that mixes coordination and computation fails at once, which is the
point but makes adoption in an existing codebase a triage. Go has no
idiom against tool directives. The alternative, a fixed path such as
`internal/edge/<system>`, needs no marker but groups packages by
technical role, which `languages/go.md` proto-packages ("For the
protocols") rules out: "No package named for a technical role (utils,
helpers, common, models, types)", as does
`strategies/domain-first-packaging.md` step name-for-domain.

Conflict: none with the directive form.

### v-outside-interface

An exported interface that is one of iface-consumer's exceptions (the
product, a run-time choice, an import-cycle break) carries a marker.
Under it, every other interface is a consumer's.

```go
// Sink receives exported records. Exporters in other modules
// implement it.
//
//bs:implemented-outside
type Sink interface {
	Write(ctx context.Context, r Record) error
}
```

- c-iface-consumer: analyzer, three checks. An unmarked exported
  interface that a type in the same package implements fails; a
  function returning an unmarked interface fails (`ireturn` with the
  marked ones allowed); an unexported interface with a method its
  declaring package never calls through it fails.
- c-iface-grow: `apidiff` (a-apidiff) restricted to marked interfaces
  fails any added method; without the marker no exported interface is
  meant for outside implementers.

Stays judgment: placing the marker. Cost: low; few packages export an
interface under iface-consumer. Conflict: none.

### v-scrub-shape

The function that turns a wire value into a domain value is named
`scrub<Type>`, and the wire input type validates every field, by tag
or in a `Validate` method; a field not acted on says so.

```go
type orderIn struct {
	ID   string `json:"id" validate:"required,uuid"`
	Qty  int    `json:"qty"`
	Note string `json:"note" validate:"-"`
}

func (in orderIn) Validate() []Violation { /* checks in.Qty */ }

func scrubOrder(in orderIn) (order.Order, error) // returns *Rejection
```

- c-scrub-validate: analyzer. A field of a wire input type with no
  `validate` tag that its `Validate` method never reads fails; gosec
  G115 (integer narrowing) and a check for division by a scrubbed
  integer run only inside `scrub*` functions and the code they call.
- c-scrub-collect: a `scrub*` function that returns the result of
  `errors.Join`, or a `fmt.Errorf` wrapping a sentinel with `%w`, fails;
  it returns the package's rejection type.

Stays judgment: each constraint and each `validate:"-"`. Cost: a
`Validate` method or tags on every wire input type, and the naming.
Conflict: none; `languages/go.md` scrub-validate ("Validation") allows
"validation tags (from a library or our own) or ... plain Go", and the
shape keeps both.

### v-ctx-value-packages

`context.WithValue` is called only in the packages that own a ctx
value, listed once in `.golangci.yml`.

```go
// in logctx, trace, auth and flags only
func With(ctx context.Context, l *slog.Logger) context.Context {
	return context.WithValue(ctx, loggerKey{}, l)
}
```

- c-ctx-scope-data: `forbidigo` `^context\.WithValue$` with
  `analyze-types: true`, excluded by path for the listed packages.

Stays judgment: adding a package to the list, a change a reviewer sees.
Cost: very low. Conflict: none; it follows ctx-scope's "exported
functions to set and get it".

### v-goroutine-groups

No bare `go` statement: a goroutine starts from a `sync.WaitGroup`
(`wg.Go`, Go 1.25) or an `errgroup.Group`, whose `Wait` the starting
function or the owning type's `Close` calls. A `go` statement counted
on a `sync.WaitGroup` is accepted too: it calls a func literal that
defers `wg.Done()`, `wg.Add` is called earlier in a function (a func
literal or the declaration) that contains the `go` statement, and `wg` is
waited for the same way.

```go
var wg sync.WaitGroup
wg.Go(func() { s.drain(ctx) })
// ...
wg.Wait()
```

- c-goroutines-lifetime: analyzer. A `GoStmt` fails unless it is
  counted on a waited-for `sync.WaitGroup` as above; a `Go` call on a
  group with no `Wait` on the same group in the function, or in a
  `Close` method of the type holding it, fails.

Stays judgment: the signal that stops the goroutine. Cost: every `go`
statement changes, and a lone goroutine with a `done` channel becomes a
group of one. Conflict: `languages/go.md` goroutines ("Go style"):
"Code that starts a goroutine has a way to wait for it to exit, a
`sync.WaitGroup` for several or a `done` channel the goroutine closes
for one". The convention removes the `done` channel option; it also
departs from the bare `go` statement Go idiom treats as normal.

### v-panic-shape

A panic says which allowed case it is; `recover` sits only in a
function marked as one of fail-loud's two recover places.

```go
panic("invariant: ledger total below zero")
panic("unreachable")
func MustParse(s string) Rule { ... panic(err) ... }

//bs:recover
func (p *parser) recoverErr(errp *error) { ... }
```

- c-fail-loud: analyzer. A `panic` whose argument is not a string
  constant starting `invariant: ` or equal to `unreachable` fails,
  unless it is in a function named `Must*`, re-panics the recovered
  value in a `//bs:recover` function, or is a `internal/testsetup/a` builder's panic
  for a state not written yet; a `recover()` call outside a
  `//bs:recover` function fails.

Stays judgment: whether the invariant is really broken. Cost: panic
messages and a directive on the parser's and the middleware's recover
function. Conflict: none; fail-loud already asks for "a message naming
the invariant".

### v-flag-registry

Rollout flags are constants in one package, read only through it, each
with its expiry, and each tested off and on through one helper.

```go
//bs:flag expires=2027-03-01
const NewCheckout Flag = "new-checkout"

if flags.On(ctx, flags.NewCheckout) { ... }

flagtest.OffOn(t, flags.NewCheckout, flagtest.Case{
	Act: act, Off: assertUnchanged, On: assertTaxed,
})
```

- c-flag-test: script over the module: a flag constant no test passes
  to `flagtest.OffOn` fails. The `Case` struct keeps the two runs'
  assertions apart, so the body needs no `if` (b-no-test-logic).
- Also gives b-flag-expiry the registration shape it waits for.

Stays judgment: what each run asserts. Cost: a flags package and test
helper per project; a project on a flag service wraps the client in
it. Conflict: none.

### v-conventions-record

Each `.bjornstack/conventions.md` entry has fixed fields, among them a
review date.

```
- old-form: encoding/json v1
  packages: internal/billing
  why: ...
  trigger: ...
  review-by: 2027-06-01
```

- c-old-forms-review: CI script, the same as b-flag-expiry's: an entry
  past its `review-by` date fails or warns.
- Also gives b-old-forms-sync a parseable `packages` field.

Stays judgment: the review. Cost: a field per entry. Conflict: none in
text; tension with `strategies/recorded-old-forms.md`
review-record-periodically, which reviews the record "In a periodic
review of the codebase or system", not per entry by date.

### v-agreed-deviation

A nolint that deviates from a rule (not one of the rule's own allowed
cases, such as errcheck's `_` that cannot fail) names an agreement
a second person gave, as `(agreed <name>)`, and the project records it
in `.bjornstack/conventions.md` as `- deviation: <name>`.

```go
//nolint:enumstart // zero is the unset state (agreed enum-zero-unset)
```

- c-pbp-review: CI tool: a nolint reason, for any linter but errcheck,
  with no `(agreed <name>)` fails, and so does one whose name the
  record has no `deviation` entry for.

Stays judgment: whether the agreement stress-tested the deviation.
Cost: an entry per deviation.
Conflict: none; it is heavier than `languages/go.md` err-check ("Go
pitfalls") asks for its allowed case, "with a comment saying why",
which is why that case is left out.

### v-pointer-identity

Error types implement `Error()` on a pointer receiver and are always
returned as a pointer, so the `errors.As` target is always `*T`.

```go
type NotFoundError struct{ ID string }
func (e *NotFoundError) Error() string { ... }

var nf *NotFoundError
errors.As(err, &nf)
```

- c-err-pitfalls-facts (err-as-pointer): analyzer: a value-receiver
  `Error()` on an identity type fails, and so does `errors.As` (or
  `require.ErrorAs`) whose target is `*T` for an identity type `T`.

Stays judgment: none for this half. Cost: low. Conflict: it narrows
`languages/go.md` doc-comments ("Pattern mappings"), which has a doc
say "the type and whether it comes as a pointer, which decides the
`errors.As` target": under the convention the answer is always
pointer.

### v-double-names

A test double's type name starts `fake`, `stub`, `spy` or `mock`
(capitalised only under `internal/testsetup/a`).

```go
type fakeLedger struct {
	t    *testing.T
	post func(Entry) error
}
```

- c-doubles-home, the half "No production package exports a test
  double": analyzer: an exported type with such a prefix in a non-test
  file outside `internal/testsetup/a` fails, and a `<pkg>test` package exporting
  anything but `<Iface>Test` functions and helpers listed for outside
  modules fails.

Stays judgment: when a stateful double moves to `internal/testsetup/a`. Cost:
renames. Conflict: none.

### v-test-scope

Each black-box test takes its identity from one helper in the
black-box package, and ids in requests come from it.

```go
func TestOrders_Create(t *testing.T) {
	t.Parallel()
	s := newScope(t) // fresh tenant
	order := testsetup.Order().WithID(s.ID("order")).Build()
}
```

- c-test-isolation-identity: script over `internal/test/`: a `Test*` with no
  `newScope(t)` call fails, and so does a string literal passed as an
  id to a builder's `WithID`.

Stays judgment: whether all state the test writes is under the scope.
Cost: the helper and its use. Conflict: none; `languages/go.md`
builders-ids ("Test data builders") already has ids "derived from its
scope identity". The helper does not go in `internal/testsetup/a`, which holds only
builders and shared doubles (go.md's opening terms).

### v-bb-real-infra

Black-box infrastructure starts in `TestMain` through testcontainers-go
or compose only, and `internal/test/` imports no in-process imitation.

```go
func TestMain(m *testing.M) {
	pg := mustStart(postgres.Run(ctx, "postgres:17"))
	...
}
```

- c-bb-infra-real: `depguard` under `internal/test/**` denying a listed set
  of imitations (in-memory SQL, `miniredis` and the like), plus a script
  that fails a `internal/test/` package whose `TestMain` calls no
  testcontainers or compose function.

Stays judgment: the deny list. Cost: low. Conflict: none; it is
tool-bb-infra's own choice of tools.

### v-test-writes

A test writes files only under `t.TempDir()` or `t.ArtifactDir()`.

```go
dir := t.ArtifactDir()
os.WriteFile(filepath.Join(dir, "render.html"), out, 0o600)
```

- c-test-artifacts: analyzer over `_test.go`: `os.WriteFile`,
  `os.Create`, `os.OpenFile` with a write flag, or `os.MkdirAll` whose
  path does not come, through variables, fields, helpers, `Join`, `Dir`,
  `EvalSymlinks` or `+`, from `TempDir()` or `ArtifactDir()` fails. A
  golden helper's `-update` write takes nolint.

Stays judgment: which of the two directories a file belongs in. Cost:
low. Conflict: none.

### v-cover-script

Coverage runs through one script that holds the flags.

```sh
# script/cover
go test -coverpkg=./... -covermode=atomic -coverprofile=cover.out ./...
```

- c-tool-coverage: grep in CI: a `go test` line with `-cover` or
  `-coverprofile` and no `-coverpkg` in CI config or scripts fails.

Stays judgment: none. Cost: very low. Conflict: none.

### v-time-unit-names

Extends `languages/go.md` time-external, which already names the unit
of an integer that stands for a duration (`IntervalMillis`): every
integer field or parameter named for time ends in its unit.

```go
type retryIn struct {
	TimeoutMillis int   `json:"timeout_millis"`
	CreatedUnix   int64 `json:"created_unix"`
}
```

- c-time-external: analyzer: an integer-typed field or parameter whose
  name ends in `Timeout`, `Interval`, `Delay`, `TTL`, `Age`, `At`,
  `Deadline` or `Expiry` fails; a name ending in a unit (`Nanos`,
  `Micros`, `Millis`, `Seconds`, `Minutes`, `Hours`, `Days`, `Unix`)
  passes.

Stays judgment: names outside the word list, and the local-time-with-
zone half. Cost: renames. Conflict: none.

### v-event-store-writer

Only the event store and the projectors write state: they alone import
the database driver.

```go
//bs:projector
package orderview
```

- c-replay, violation state-only-from-projectors: `depguard` denying
  the driver (`database/sql`, `pgx`) except in the store package and
  packages marked `//bs:projector` (a script lists them).

Stays judgment: act-only-after-stored ordering, and reactions that
skip recorded work. Cost: high; the architecture must already be
event-sourced. Conflict: none in text; tension with
`tenets/earned-abstraction.md` (Rationale, Cross-references, Design for
Replay): "each system writes the specific events, table and loop it
needs; a shared bus is extracted only after about three have been
written by hand", so the store is per system, not a shared package.

### Conventions already in go.md

Each of these is a go.md rule today; the guard is the only cost.

- **v-errors-is-as** (err-compare, enforced by a-errorlint). Since
  identities are compared only through `errors.Is`, `errors.As` and
  `errors.AsType`, c-err-identity: a script over an application module
  fails an exported `Err*` sentinel or `*Error` type that no non-test
  call of those three names. err-identity says a test wanting to tell
  failures apart is not a reason, so test calls do not count.
  `var ErrNotFound = errors.New("not found")` with no
  `errors.Is(err, store.ErrNotFound)` outside tests fails.
- **v-external-tests** (test-pkg, a-test-pkg). With every test in
  `package foo_test`, c-export-for-test: `deadcode` run with and
  without `-test`; an export reachable only with tests was exported for
  one. Application modules only.
- **v-err-attr** (log-style: "an error goes under an `err` attribute").
  c-log-once: analyzer: a function that passes an error value as the
  `err` attribute of a slog call and also returns that value, or a
  `%w` wrap of it, fails.
  `log.Error("save order", "err", err); return fmt.Errorf("save: %w", err)`
  fails.
- **v-test-type-method** (test-names, b-test-names). c-test-case-names:
  in `TestOrder_Total`, a `t.Run` name or table `name` literal
  containing `order` or `total` as a word, case-insensitive, fails.
- **v-test-a-builders** (builders-a, builders-modify; one new name,
  `EdgeCases()`, from Test Data Builders step 6's "'Edge cases' is the
  one name"). c-test-whole-value: in `_test.go`, a composite literal of
  a type with a `internal/testsetup/a` builder fails, and so does `require.Equal`
  whose two value arguments are selectors of one field
  (`want.Total, got.Total`), unless the field is a func or float
  (Whole-Object Assertion step 2). c-builders-states: a script fails a
  field assigned inside `Modify(func(x *T){ x.F = ... })` in two
  test functions when the builder has no `WithF`, and a `internal/testsetup/a`
  builder with no `EdgeCases()` method.
- **v-identity-documented** (doc-comments, err-identity). c-doc-content:
  an exported function whose body returns a package-level sentinel, or
  a composite literal of the package's error type, and whose doc
  comment does not name it, fails.
- **v-compliance-names** (compliance-suite, doubles-home).
  c-compliance-suite: a type-aware script fails an interface with two
  non-test implementations, or one and a `internal/testsetup/a` double, when no
  `<pkg>test.<Iface>Test` exists or an implementation's package tests
  never call it.
- **v-xxx-context** (ctx-retrofit). c-ctx-retrofit: where exported
  `Xxx` and `XxxContext` both exist, `Xxx` must carry a `Deprecated:`
  paragraph and have one statement, a call to
  `XxxContext(context.Background(), ...)`.
- **v-option-interface** (func-options: "an `Option` interface with an
  unexported `apply(*options)` method"). c-func-options: a type named
  `Option` that is not such an interface fails, and so does an
  exported function whose last parameter is a struct type named
  `*Options`, `*Opts`, `*Config`, `*Params` or `*Args`. The exported
  settings struct func-options allows for options defined in other
  packages is not a parameter, so it passes.

## Build order

Most value for least effort first. Value counts how often agents break
the rule (go-red and go-green cite it) and how quietly the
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
15. b-errorf-one-w, b-errorf-w-position, b-errmsg-no-failed-to, b-err-text-compare, b-test-time-utc, list b: the `errwrap` analyzer (bs-arnv).
16. b-chan-size, list b: small analyzer.
17. b-goleak-present (with a-goleak), list b: CI script.
18. b-require-in-tests and b-testify-in-doubles, list b: one analyzer, sharing the walker from b-no-test-logic.
19. a-depguard pack, list a: a-no-gocmp-prod, a-new-stdlib, a-bb-no-prod-import (after bs-o3yj).
20. b-err-is-fresh-pointer and b-err-return-pointer, list b: small type-aware analyzers.
21. b-parent-t-in-subtest and b-t-context-in-cleanup, list b: small analyzers.
22. b-builders-a and b-builders-static-ids, list b: analyzer scoped to `internal/testsetup/a`.
23. b-cmd-layout, b-grab-bag-pkg, list b: one `go list` script.
24. b-flag-names, b-flags-in-main, list b: one analyzer.
25. b-ctx-key-unexported, b-ctx-background, list b: analyzer (add `contextcheck`).
26. a-paralleltest-bb and a-shuffle, list a: after bs-o3yj.
27. b-test-names, b-bb-file-header, b-bb-suite-require, list b: analyzers.
28. b-proto-compare, list b: analyzer; only for modules that use protobuf.
29. b-mock-test-t, b-defer-close-written, b-cleanup-not-defer, b-enum-start, list b: analyzers with medium confidence.
30. a-apidiff, a-sibling-domains, b-scrub-domain-tags, b-external-types-in-domain, b-coord-ctor-sets-all, b-table-every-field, list a/b: need per-project lists.
31. b-test-messages, b-share-backing, a-thelper tuning, a-test-globals, a-mode-flags, a-godox, a-unused-exports, list a/b: low confidence or owner call first.
32. b-old-forms-sync, b-flag-expiry, b-tidy-commits, b-bb-budget, b-fuzz-parsers, list b: need a convention that does not exist yet. v-conventions-record and v-flag-registry propose the first two's.

The `c→b-with-convention` rows join this order only once the owner adopts their convention; the ranking under [Conventions that unlock guards](#conventions-that-unlock-guards) orders them.
