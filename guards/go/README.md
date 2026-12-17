# Go guard examples

One directory per guard from `guards/go/catalog.md`. Each is its
own Go module with a `bad/` the guard flags, a `good/` it passes, and a
README with the commands to run, their output, and what the guard
misses.

## Run everything

From this directory:

```sh
./run-all.sh       # every guard's own checks, one line per guard
./cross-check.sh   # every guard over every guard's good/
```

`run-all.sh` runs the commands each README documents. A `bad/` check
counts only when it exits with the expected code and prints the guard's
finding, so a build error is not mistaken for one. It exits non-zero
when any `bad/` is not flagged or any `good/` is not clean. Name guards
to run only those: `./run-all.sh chan-size forbidigo`.

`cross-check.sh` runs, over every `good/`, once for all of them through
the workspace `cross-check.work`:

- every go/analysis analyzer, as the one multichecker `bin/guards`
  (`-json`; the analyzer's name is the checker in a finding);
- `gofmt -l` and `go vet` (checker `baseline`);
- `go test` in three time zones (tz-matrix) and once under
  `-race -shuffle=on -count=2` (shuffle), except conv-bb-real-infra's
  `good/test/orders`, which needs Docker.

These report as the target `all`. Per target it runs:

- golangci-lint with `.golangci.yml` here, every guard's golangci-lint
  config merged into one, two targets at a time and without a
  workspace;
- the script guards cmd-layout, goleak-present, test-sections and
  `go fix -diff`;
- the conv-* tools and scripts that take any module (the header of
  `cross-check.sh` lists which run where). conv-outside-interface's
  `ifacegrow` needs a module's own release baseline, so it runs only in
  `run-all.sh`.

A `good/` that another guard flags is a conflict. Where the rules
agreed, the `good/` code was changed. Where two guards contradict each
other, both stay on: `CONFLICTS.md` records the conflict and a proposed
resolution, and `known-conflicts.txt` lists the findings it explains,
which the run counts but does not fail on. The multichecker build and
the runs over every `good/` use `cross-check.work`, a workspace of every
module; golangci-lint does not.

Both scripts take `LOGS=<dir>` to keep their logs. Neither clears the
test cache. `run-all.sh` passes `-count=1` only where a replayed result
would be wrong: tz-matrix's zones (the cache ignores TZ) and the
paralleltest `-shuffle=<seed>` replay. `cross-check.sh` passes it only
for the two non-UTC zones of tz-matrix. `run-all.sh` runs two guards at
a time, so its lines come out in no fixed order. Both put go's
temporary files under `$HOME/.cache/go-tmp` unless `GOTMPDIR` is set,
since the larger builds overflow a small `/tmp`. conv-agreed-deviation
needs `bd` and `jq`.

Without names it also runs `check-test.sh` (the exit codes of `check`)
and `analysis-findings-test.sh` (the helper that turns the
multichecker's `-json` into finding lines).

## Run on a project

From inside a project, run the guards beside `go test`:

```sh
guards/go/check [package pattern...]   # default ./...
```

`check` builds the multichecker into `guards/go/bin/guards`, runs
`go vet -vettool=guards/go/bin/guards` and then
`golangci-lint run -c guards/go/.golangci.yml`, both over the patterns,
and exits 0 only when both are clean, 1 when either has findings, and 2
when the build, a config or a package load fails. `bin/` is git-ignored; `check`
builds it, and go's build cache makes a rebuild fast when nothing
changed. To run only the analyzers, build once with `check` and run
`go vet -vettool=guards/go/bin/guards ./...`.

tz-matrix and paralleltest's shuffle are CI-only: they cannot use the
test cache, so `check` leaves them out (`check -h`).

## Timings

`bench <check|cross-check|run-all>` times a command and prints the
median of 3 runs. Warm means one earlier run of the same command, with
no edits since (check's one-line edit aside), has filled the Go build
cache, the Go test cache and the golangci-lint cache; bench does that
run first. `check` runs on rogpeppe/go-internal (commit f8a0a97) with
one line added to `cmd/testscript/main.go` before each timed run. The
limits hold on a box where `nproc` prints 2.

| Command | Limit | Median of 3 | Runs (s) | Available memory (MB) |
| --- | --- | --- | --- | --- |
| `bench check` | 10s | 1.25s | 1.25, 1.26, 1.20 | 1066-1105 |
| `bench cross-check` | 300s | 207.87s | 207.87, 206.82, 213.80 | 1258-1287 |
| `bench run-all` | 120s | 106.61s | 106.61, 113.11, 105.73 | 1059-1110 |

Measured 2026-12-17 on a 2-core box that other sessions share, so it
was not quiet: available memory was 1.1 to 1.3 GB of 3.8 GB, with
swap in use. The cross-check reports the same findings as before the
change (same guard, `file:line` and rule id as a cross-check run on
8801655).

## Guards

Kind: lint is a golangci-lint config, analyzer a go/analysis analyzer
under `cmd/`, script a shell check. Status: works means every rule named fires on `bad/` and `good/`
is clean, with the false negatives the README lists; partial means part
of the catalog row is not covered, as the README says.

| Guard | Kind | Rule it enforces | Status |
| --- | --- | --- | --- |
| baseline | script | gofmt, `go vet`, tests and `-race` all pass | works |
| bb-file-header | analyzer | a black-box test file starts with a header comment, not the package doc | works |
| bb-suite-require | analyzer | testify suite assertions go through `s.Require()` | works |
| builders-a | analyzer + lint | `test/a` builders: no doc comments, `Build()` takes nothing and returns a value, static ids | works |
| chan-size | analyzer | a channel buffer is 0 or 1, or carries a comment on its size | works |
| cleanup-not-defer | analyzer | a test helper registers teardown with `t.Cleanup`, not `defer` | works |
| cmd-layout | script | `package main` only under `cmd/<name>/`, no `pkg/`, no grab-bag package names | works |
| ctx-keys | analyzer + lint | ctx key types are unexported; no `context.Background()` outside main, init and TestMain | works |
| defer-close-written | analyzer | no bare `defer f.Close()` on a file opened for writing | works |
| depguard | lint | no go-cmp in production, no cmpopts in tests, the new stdlib, black-box tests import no production code | works |
| enum-start | analyzer | an `iota` enum does not start at zero | works |
| err-pointer | analyzer | no `errors.Is` against a fresh pointer; return `error`, not `*XxxError` | works |
| errorlint | lint | compare and assert errors with `errors.Is` and `errors.As` | works |
| flag-names | analyzer | flag names are kebab-case; flags are defined only in package main | works |
| forbidigo | lint | no real clock, sleep, `context.TODO`, `testing.Testing`, fmt or log printing, `slog.Default`, `errors.Unwrap`, `EqualError`, `httptest.NewRequest`, `os.Chdir` in tests | partial: package-level `slog.Info` and friends are left to sloglint |
| go-fix | script | `go fix -diff` is empty: code is in the forms go fix writes | works |
| golangci-core | lint | the base set: errcheck, forcetypeassert, nilerr, govet, staticcheck, thelper, paralleltest, testifylint, revive, goimports | works |
| goleak-present | script | a package that starts a goroutine runs goleak in its tests | works |
| mock-test-t | analyzer | a testify mock set up with `.On` is given `.Test(t)` | works |
| no-test-logic | analyzer | no `if`, `switch` or non-table loop in a test body | works |
| nolint-reason | lint | every `//nolint` names its linter and a reason, and silences something | works |
| one-line-enables | lint | errname, nilerr, errcheck `check-blank`, musttag, embeddedstructfieldcheck, sloglint `static-msg` | works |
| paralleltest | lint + script | black-box tests call `t.Parallel`; tests pass shuffled under `-race` | works |
| proto-compare | analyzer | protobuf messages are compared with `cmp.Diff(..., protocmp.Transform())` | works |
| require-in-tests | analyzer | `require` in test code, `assert` in doubles and goroutines | works |
| revive | lint | deep-exit, dot-imports, context-as-argument, context-keys-type, exported | works |
| ruleguard | analyzer | one `%w` at the end, no "failed to", no `err.Error()` compare, UTC test times | works |
| t-scope | analyzer | no parent `t` in a subtest, no `t.Context()` in cleanup | works |
| test-names | analyzer | tests are named `Test<Type>_<Method>`, case names hold no `/` | works |
| test-sections | script | no Arrange/Act/Assert or Given/When/Then comments in tests | works |
| testifylint | lint | every testifylint checker, suite assertions through `s.Require()` | partial: two parts of the catalog row are only partly covered |
| testpackage | lint | tests are in `package foo_test`, `export_test.go` included | works |
| tz-matrix | script | tests pass with `TZ` set to UTC, east of UTC and west of it | works |
| usetesting-containedctx | lint | tests use `t.Context()`; no struct stores a `context.Context` | works |

### Guards a convention unlocks

The `conv-*` guards check a rule only once a project adopts a
convention (`guards/go/catalog.md`, "Conventions that unlock
guards"). Their `good/` follows the convention; the other guards'
`good/` mostly does not, so a conv guard finding nothing there is
expected.

| Guard | Kind | Rule it enforces | Status |
| --- | --- | --- | --- |
| conv-agreed-deviation | script | a deviating nolint names a closed agreement bead | works (needs bd and jq) |
| conv-bb-real-infra | tool + lint | black-box tests start real infrastructure in TestMain, never an in-memory fake | partial: the TestMain half fits only services whose black-box tests need infrastructure; `good/test/orders` needs Docker and is only vetted |
| conv-compliance-names | script | an interface with two implementations has a `<pkg>test` compliance suite that each runs | works |
| conv-conventions-record | tool | `.bjornstack/conventions.md` entries are well formed and not past review | partial: `b-old-forms-sync` is not built |
| conv-cover-script | script | coverage runs only through `script/cover`, with the flags tool-coverage asks for | works |
| conv-ctx-value-packages | lint | only listed packages call `context.WithValue` | works |
| conv-double-names | analyzer | no test double exported from production code; `<pkg>test` exports only its suite and helpers | works |
| conv-err-attr | analyzer | an error logged under `err` is not also returned | works |
| conv-errors-is-as | script | an exported error identity is handled by some `errors.Is` or `errors.As` | works |
| conv-event-store-writer | lint + script | only the event store and `//bs:projector` packages import the database driver | works |
| conv-external-tests | script | no exported function that only tests reach (application modules) | works |
| conv-flag-registry | script | each rollout flag is tested off and on and carries an unexpired marker | works |
| conv-goroutine-groups | analyzer | no bare `go`; every goroutine group is waited for | works |
| conv-identity-documented | analyzer | a function's doc names the error identities it returns | works |
| conv-option-interface | analyzer | `Option` is an interface with `apply(*options)`; no option struct as last parameter | works |
| conv-outside-interface | analyzer + tool | interfaces are consumer-defined unless marked `//bs:implemented-outside`, and marked ones never grow | works |
| conv-panic-shape | analyzer | panics name an invariant or say unreachable | works |
| conv-pointer-identity | analyzer + lint | an exported error type's `Error()` is on a pointer receiver | works |
| conv-role-directives | analyzer | `//bs:edge`, `//bs:domain` and `//bs:coordinator` roles keep their rules | works |
| conv-scrub-shape | analyzer + lint | wire input is validated, `scrub*` returns plain errors, G115 at the boundary | works |
| conv-test-a-builders | analyzer | `test/a` builders have `With*`, `Modify` and `EdgeCases()` | works |
| conv-test-scope | script | each black-box test takes its identity from `newScope(t)`; no literal ids | works |
| conv-test-type-method | analyzer | a case name does not repeat the type or method | works |
| conv-test-writes | analyzer | tests write only under `t.TempDir()` or `t.ArtifactDir()` | works (many false positives on the standard library, per its README) |
| conv-time-unit-names | analyzer | an integer named for a time names its unit | works |
| conv-xxx-context | analyzer | an `Xxx` beside `XxxContext` is a deprecated one-line shim | works |
