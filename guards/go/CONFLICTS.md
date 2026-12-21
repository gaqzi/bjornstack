# Conflicts between guards

`cross-check.sh` runs every guard over every guard's `good/`. This file
records each case where two guards contradict each other (C1 to C14):
both stay on, and the findings the conflict explains are listed in
`known-conflicts.txt` under the same id, so the run counts them without
failing. Each entry proposes a resolution; none is applied to a guard's
own config yet. Two more kinds of entry hold findings back the same
way: N1, conventions a `good/` has not adopted, and H1 and H2, limits
of running a checker outside its own guard.

Findings where the rules agreed and only the `good/` code was wrong
were fixed in the code; they are listed at the end.

## C1: errcheck reports the bare `defer f.Close()` that err-check allows

- Guards: errcheck (golangci-core, one-line-enables, nolint-reason)
  against defer-close-written.
- `languages/go.md` err-check allows a bare `defer f.Close()` for a
  file that was only read, and defer-close-written reports it only for
  a file opened for writing. errcheck reports every unchecked `Close`,
  read-only or not.
- Findings: `defer-close-written/good/report.go` (`ReadReport` defers
  `f.Close()` on a file opened with `os.Open`) and
  `conv-xxx-context/good/fetch.go` (`defer resp.Body.Close()` on a body
  it does not read).
- Proposed: exclude `(*os.File).Close` and `(io.ReadCloser).Close` from
  errcheck with `exclude-functions`, and widen defer-close-written to
  report a discarded `Close` of a file opened for writing whether or not
  it is deferred, so the error errcheck stops reporting is still caught
  where err-check says it matters.

## C2: revive `exported` asks for the doc comments builders-a forbids

- Guards: builders-a against revive's `exported` rule (golangci-core,
  which runs revive's defaults, and revive).
- `languages/go.md` builders-a: builder methods in `test/a` have no doc
  comments. revive `exported` reports every exported method without
  one.
- Findings: the builder methods in `builders-a/good/test/a/review.go`
  and `depguard/good/test/a/order.go`. The builders in
  `conv-test-a-builders` and `conv-test-scope` keep their type and
  constructor comments, which revive wants and builders-a allows.
- Proposed: exclude revive's `exported` text `exported method .*Builder\.`
  from paths matching `(^|/)test/a/`, so types and constructors there
  are still documented.

## C3: depguard's black-box rule forbids the production imports test/a builders need

- Guards: builders-a against depguard's black-box-no-production-import.
- `languages/go.md` says `test/a` holds the builders and shared doubles
  tests import, and builders-a's `a.Review().Build()` returns the
  production `review.Review`, so `test/a` imports production code.
  depguard's rule applies to every file under a `test/` directory,
  `test/a` included. In depguard's own example `test/a` builds only
  command-line arguments, so the conflict did not show there.
- In `.golangci.yml` the rule denies every `github.com/gaqzi/bjornstack/guards/go` package,
  not only depguard's own module, so it applies to every guard's
  `good/test/`.
- The same holds for every rule scoped to `test/`: paralleltest,
  bb-file-header, conv-bb-real-infra and conv-external-tests treat a
  test in `test/a` (conv-double-names' `ledger_test.go`, which runs
  the compliance suite against the shared double) or an export of
  `test/a` (depguard's builder) as black-box test code.
- Findings: `builders-a/good/test/a/review.go`,
  `conv-test-scope/good/test/a/order.go` and
  `conv-double-names/good/test/a/ledger_test.go` importing production
  packages; paralleltest, bb-file-header and conv-bb-real-infra on that
  `ledger_test.go`; conv-external-tests on depguard's `test/a` exports.
- Proposed: leave `**/test/a/**` out of the rule's `files`, and out of
  the other `test/`-scoped checks. A black-box
  test then reaches production types only through the builders, which
  bb-package does not settle; the owner decides whether that is allowed
  or whether black-box builders belong in a separate package.

## C4: require-in-tests reports `require` inside `t.Cleanup`

- Guards: require-in-tests against t-scope.
- t-scope's `good/store_test.go` asserts with `require.NoError` inside a
  `t.Cleanup` function. require-in-tests treats every function literal
  without a `*testing.T` parameter as code that is not the test's own,
  such as a double, and reports `require` there. A cleanup function
  runs on the test's goroutine, where `FailNow` is allowed, so the
  finding is a false positive.
- Findings: `t-scope/good/store_test.go`.
- Proposed: in require-in-tests, treat a function literal passed to
  `Cleanup` on a `*testing.T`, `*testing.B` or `testing.TB` as test
  code.

## C5: golangci-core runs paralleltest everywhere, paralleltest only on black-box tests

- Guards: golangci-core against paralleltest.
- golangci-core enables paralleltest with no scope. paralleltest
  limits paralleltest and tparallel to files under a `test/` directory
  (bs-o3yj; `languages/go.md` test-isolation: unit and coordinator
  tests do not run in parallel by default).
- `.golangci.yml` keeps paralleltest's exclusion, so no finding is held
  back; without it every unit test in every `good/` would need
  `t.Parallel()`.
- Proposed: give golangci-core the same exclusion when the configs land
  as one.

## C6: conv-bb-real-infra wants testcontainers in every black-box package

- Guards: conv-bb-real-infra against every guard whose `good/test/`
  holds a black-box test with nothing to start: bb-file-header,
  conv-cover-script, conv-role-directives, conv-test-scope, depguard,
  paralleltest.
- `languages/go.md` bb-infra: a black-box test starts its real
  infrastructure in `TestMain` with testcontainers-go. conv-bb-real-infra
  reports a black-box package without such a `TestMain`. The other
  examples' systems have no infrastructure (a pure function, a
  binary), so there is nothing to start.
- Findings: one per black-box package in those goods.
- Proposed: report only a black-box package whose module depends on
  infrastructure (a database driver or client in `go.mod`), or let a
  package say it has none with a directive in its header.

## C7: builders-a treats a shared double in test/a as a builder

- Guards: builders-a against conv-double-names.
- `languages/go.md` says `test/a` holds the builders and the shared
  stateful doubles. builders-a reports a doc comment on any method in
  `test/a`; conv-double-names' `FakeLedger.Post` is a double's method,
  documented as a double's methods are elsewhere.
- Findings: `conv-double-names/good/test/a/ledger.go` (`Post`).
- Proposed: builders-a checks only types with a `Build` method.

## C8: conv-flag-registry puts a value in ctx outside the listed packages

- Guards: forbidigo's `context.WithValue` rule (ctx-scope) against
  conv-flag-registry.
- ctx-scope allows `context.WithValue` only in the packages
  `.golangci.yml` lists; conv-flag-registry's `flags` package carries
  the flag set in ctx.
- Settled in `.golangci.yml`: `flags` joins the list, so no finding is
  held back. Proposed: the same when the configs land as one.

## C9: depguard's black-box rule forbids the imports other conventions' black-box tests need

- Guards: depguard's black-box-no-production-import against
  conv-cover-script, conv-role-directives and conv-test-scope.
- conv-cover-script's black-box test calls package `price` so that
  `script/cover -coverpkg` counts it; conv-role-directives' `test/web`
  serves the real handler; conv-test-scope's tests use the shared
  `orders.Shared` store. Each imports production code, which the rule
  denies for every file under `test/`.
- Findings: the production imports in those three goods' `test/`.
- Proposed: the owner decides whether a module with no binary or API
  of its own may import its packages from `test/`; if so, the rule
  applies only to modules with a `cmd/`.

## C10: conv-role-directives rejects the other conventions' directives

- Guards: conv-role-directives' roles check against
  conv-event-store-writer (`//bs:projector`), conv-flag-registry
  (`//bs:flag`), conv-outside-interface (`//bs:implemented-outside`)
  and conv-panic-shape (`//bs:recover`).
- The roles check knows only `//bs:edge` and `//bs:domain` on a
  package and `//bs:coordinator` on a type, and reports any other
  `//bs:` directive, or one on a const, var or function.
- Findings: one per directive in those goods.
- Proposed: the roles check validates only its own directives and
  leaves other `//bs:` names alone.

## C11: conv-outside-interface and conv-compliance-names report option interfaces

- Guards: conv-option-interface against conv-outside-interface and
  conv-compliance-names.
- conv-option-interface's `Option` is an interface with an unexported
  method, implemented in its own package and returned by `WithRetries`
  and `WithTimeout`. conv-outside-interface wants an exported
  interface implemented in its own package to be marked
  `//bs:implemented-outside` or replaced by the concrete type;
  conv-compliance-names wants a compliance suite for an interface with
  two implementations.
- Findings: `conv-option-interface/good/server.go`.
- Proposed: both skip an interface with an unexported method, which no
  other package can implement.

## C12: conv-test-writes cannot follow t.TempDir through a suite field

- Guards: conv-test-writes against bb-suite-require.
- bb-suite-require's suite sets `s.dir = s.T().TempDir()` in
  `SetupSuite` and writes under `s.dir`. conv-test-writes traces a path
  to `t.TempDir()` only within one function, so it reports the write.
  The finding is a false positive.
- Findings: `bb-suite-require/good/store_test.go`.
- Proposed: conv-test-writes accepts a path built from a suite field
  that `SetupSuite` or `SetupTest` assigns from `TempDir()`.

## C13: conv-role-directives wants %v only in a //bs:edge package

- Guards: conv-role-directives' edgeverb check against errorlint,
  ruleguard and conv-compliance-names.
- `languages/go.md` err-wrap-verb allows `%v` at an edge, and the
  errorlint and ruleguard goods each have one function that formats
  with `%v` on purpose. edgeverb accepts `%v` only in a package marked
  `//bs:edge`; marking those packages would make every function in
  them an edge.
- conv-compliance-names' file store formats file-system errors with
  `%v` too. Marking its package `//bs:edge` was tried: edgeverb then
  wants its `%w` of the domain's `order.ErrNotFound` translated, and
  testhttp wants its tests to go through a test server, neither of
  which fits a store on the local disk.
- Findings: `errorlint/good/compare.go` (`AtEdge`),
  `ruleguard/good/settings.go` (`Describe`) and
  `conv-compliance-names/good/file/file.go`.
- Proposed: the owner decides whether an edge is a package or a
  function. If a package, move each example's `%v` function into an
  edge package of its own.

## C14: forbidigo's clock interface is one the interface conventions reject

- Guards: forbidigo (clock-inject) against conv-outside-interface and
  conv-compliance-names.
- forbidigo's good declares `clock.Clock` beside its implementations
  `System` and `Fixed`, the shape clock-inject describes.
  conv-outside-interface wants the consumer to declare the interface;
  conv-compliance-names wants a `clocktest.ClockTest` suite for its two
  implementations.
- Findings: `forbidigo/good/clock/clock.go`.
- Proposed: the clock package returns concrete types and each consumer
  declares a one-method interface, as conv-outside-interface's own good
  does with `clock.System`; the owner decides, as clock-inject names
  the interface.

## N1: conventions a good/ has not adopted

Some conv guards check a convention a module takes on as a whole, so
they report every other guard's `good/` until it adopts it. These are
not conflicts: adopting the convention removes them, and doing that in
an unrelated example would only blur what the example shows.

- conv-test-scope: a black-box test takes its identity from a
  `newScope` helper. Reported on every black-box test outside
  conv-test-scope.
- conv-errors-is-as: an exported error identity is handled by some
  `errors.Is` or `errors.As` outside tests. An example module has no
  caller, so every identity it exports is reported.
- conv-test-a-builders: every builder declares `EdgeCases()`. Reported
  on builders-a's `ReviewBuilder` and conv-test-scope's
  `OrderBuilder`.
- ctx-scope's `context.WithValue` list on revive's good, which shows
  the context-key-type rule in a package that is not on the list.

## H1: a standalone analyzer does not read //nolint

conv-enum-start honours `//nolint:enumstart` only when it runs as a
golangci-lint plugin; `cross-check.sh` runs it standalone. The
agreed deviation in `conv-agreed-deviation/good/status.go` carries
that `//nolint`, so the standalone run reports it.

## H2: conv-double-names needs the module's helper list

conv-double-names takes the helpers a `<pkg>test` package publishes
with `-helpers`; `cross-check.sh` runs it without one, so the helpers
conv-flag-registry's `flagtest` publishes (`Case`, `OffOn`) are
reported.

## Checked, no conflict

- testifylint against require-in-tests: testifylint's `go-require` and
  require-in-tests both want `assert` in handlers and goroutines and
  `require` in the test body; no `good/` is flagged by the other.
- forbidigo against usetesting: forbidigo forbids `context.TODO` and
  `os.Chdir` in tests, usetesting asks for `t.Context()` and `t.Chdir`;
  they agree.
- errcheck against defer-close-written for written files: both report
  them.

## Fixed in good/

These `good/` files broke a rule the rule set wants everywhere, so the
code was changed and the guard's own checks still pass:

- no-test-logic (`if` and loops in a test body): `require` assertions
  in baseline, bb-file-header, proto-compare, revive, test-names,
  testpackage and usetesting-containedctx; baseline's race test starts
  its two goroutines without a loop. Modules without testify gained it.
- proto-compare's `cmp.Diff` check is `require.Empty(t, cmp.Diff(...))`.
- revive `package-comments`, `exported` and `unused-parameter`: package
  comments in baseline, errorlint, go-fix and nolint-reason; a comment
  on ruleguard's `ErrBadHeader`; unused parameters named `_` in
  forbidigo, revive and testifylint.
- depguard, paralleltest, testpackage on bb-file-header's black-box
  test: it now runs a new `good/cmd/checkout` binary instead of
  importing `cart`, is in `package test_test`, and calls `t.Parallel`.
- builders-a on depguard's `test/a`: the builder methods lost their doc
  comments (which C2 then reports).
- forbidigo `fmt.Println` and errcheck on a command's output: the
  commands in ctx-keys, flag-names, depguard and paralleltest write with
  `fmt.Fprintln(os.Stdout, ...)` and exit 1 when the write fails;
  ctx-keys no longer drops `LoadContext`'s error.
- errcheck: paralleltest's `TestMain` reports a failed `os.RemoveAll`;
  conv-role-directives' handler write carries a `//nolint:errcheck`
  with its reason, as one-line-enables asks.
- conv-role-directives' testhttp on cleanup-not-defer: the good is now
  a client tested against a stub service, so its test no longer serves
  its own handler over httptest.
- testifylint, bb-suite-require: the suite helper calls
  `s.T().Helper()`; embeddedstructfieldcheck: a blank line after the
  embedded `suite.Suite`.
- depguard `new-stdlib` on testifylint: `encoding/json/v2`. musttag on
  depguard's `Order`: json tags.
- goleak-present on chan-size and forbidigo: a `TestMain` with
  `goleak.VerifyTestMain`.
- go-fix on errorlint: `errors.AsType`, as errorlint's README already
  described.
- The conv goods against the base rules, each in its own commit:
  package comments of the form "Package x" (conv-panic-shape,
  conv-time-unit-names); `_` for unused parameters; `require` instead
  of `if` in test bodies; `t.Helper()` in helpers; `t.Context()`
  instead of `context.Background()` in tests; json/v2 and json tags in
  conv-compliance-names; black-box tests in `package test_test` with
  headers and `t.Parallel`; conv-scrub-shape's `RejectionError`
  (errname); conv-outside-interface reads the clock through a `clock`
  package (forbidigo); conv-bb-real-infra's `TestMain` returns errors
  instead of panicking and checks `Terminate`.
- conv-identity-documented: the doc comments of functions returning a
  sentinel name it, in conv-panic-shape, depguard, forbidigo,
  no-test-logic and ruleguard.
- conv-test-type-method: case names no longer repeat the test's words
  (paralleltest, test-names).
- conv-goroutine-groups: forbidigo, chan-size and goleak-present start
  goroutines with `wg.Go` and wait in `Close`; testifylint's go-require
  test waits in the test body.
- builders-a on conv-test-scope's `test/a`: the builder methods lost
  their doc comments.
