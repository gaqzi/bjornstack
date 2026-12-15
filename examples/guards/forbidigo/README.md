# forbidigo block

Catalog build order 5 (`a-forbidigo pack`) in `docs/guards/go-catalog.md`
on branch `guards/catalog`. Result: **works**. One forbidigo config holds
all nine rows; the test-only and production-only rows are scoped with
three `linters.exclusions.rules` entries, so no second config is needed.

## What it enforces

All rules are in `languages/go.md`:

| File in bad/ and good/ | Catalog row | go.md rule (heading) |
|---|---|---|
| `real_clock.go` | a-no-real-clock | clock-inject (`### Time`); also `strategies/time-in-tests.md` clock-in-coordination-only |
| `sleep_in_tests_test.go` | a-no-sleep-in-tests | clock-inject (`### Time`), test-eventually (`### Unit tests and coordinators`) |
| `ctx_todo.go` | a-ctx-todo | ctx-sources (`### Context`) |
| `testing_testing.go` | a-no-testing-testing | bb-setup (`### Black-box tests`) |
| `slog_only.go` | a-slog-only | log-style (`## Go style`), ctx-scope (`### Context`) |
| `errors_unwrap.go` | a-no-errors-unwrap | err-compare (`## Go pitfalls`) |
| `equal_error_test.go` | a-no-equalerror | err-test-identity (`### Errors`) |
| `handler_req_ctx_test.go` | a-handler-req-ctx | test-ctx (`### Unit tests and coordinators`), test-http (`### Black-box tests`) |
| `os_chdir_test.go` | a-no-os-chdir | test-isolation (`### Unit tests and coordinators`) |

`worker.go`, `health.go` and `config.go` are the production code the
tests call. `good/clock/` is the one package allowed to read the real
clock. `good/config.go` `EnterWorkDir` calls `os.Chdir` in production
code, which the rule allows: it shows the test-only scope working.

## Scoping

`analyze-types: true` matches on the resolved package, so
`wall.Now()` through `import wall "time"` is caught
(`bad/real_clock.go:29`). Scoping is by exclusion rules on the message
text:

- path `(^|/)clock/`: `time.Now`/`Since`/`Until` allowed.
- path-except `_test\.go$`: `time.Sleep` and `os.Chdir` allowed (they are
  forbidden in tests only).
- path `_test\.go$`: `testing.Testing` allowed (forbidden in production
  code only).

## Protocol handoff

- **Rule ids:**
  - a-no-real-clock: `languages/go.md` clock-inject § Pattern mappings >
    Time; `strategies/time-in-tests.md` clock-in-coordination-only §
    Time in Tests.
  - a-no-sleep-in-tests: `languages/go.md` clock-inject § Pattern
    mappings > Time; test-eventually § Pattern mappings > Unit tests and
    coordinators.
  - a-ctx-todo: `languages/go.md` ctx-sources § Pattern mappings >
    Context.
  - a-no-testing-testing: `languages/go.md` bb-setup § Pattern mappings
    > Black-box tests.
  - a-slog-only: `languages/go.md` log-style § Go style; ctx-scope §
    Pattern mappings > Context.
  - a-no-errors-unwrap: `languages/go.md` err-compare § Go pitfalls.
  - a-no-equalerror: `languages/go.md` err-test-identity § Pattern
    mappings > Errors.
  - a-handler-req-ctx: `languages/go.md` test-ctx § Pattern mappings >
    Unit tests and coordinators; test-http § Pattern mappings >
    Black-box tests.
  - a-no-os-chdir: `languages/go.md` test-isolation § Pattern mappings
    > Unit tests and coordinators.
- **Guard covers:**
  - a-no-real-clock: `time.Now`, `Since` and `Until`, called or taken as
    a value, outside the `clock` package.
  - a-no-sleep-in-tests: `time.Sleep` in test files.
  - a-ctx-todo: every `context.TODO`.
  - a-no-testing-testing: `testing.Testing` in production code.
  - a-slog-only: `fmt.Print*`, `log.Print*`, `log.Fatal*`,
    `log.Panic*` and `slog.Default`.
  - a-no-errors-unwrap: every `errors.Unwrap`.
  - a-no-equalerror: `require` and `assert` `EqualError` and
    `EqualErrorf`.
  - a-handler-req-ctx: every `httptest.NewRequest`.
  - a-no-os-chdir: `os.Chdir` in test files.
- **Protocol keeps:**
  - a-no-real-clock: placing the clock package (one path exclusion per
    project).
  - a-no-sleep-in-tests: nothing.
  - a-ctx-todo: nothing.
  - a-no-testing-testing: nothing.
  - a-slog-only: the package-level `slog.Info` and friends, left to
    sloglint `no-global`, which this block does not run; printing with
    `fmt.Fprint*` to `os.Stderr`.
  - a-no-errors-unwrap: nothing.
  - a-no-equalerror: the `require.Equal(t, ..., err.Error())` form,
    which is b-err-text-compare.
  - a-handler-req-ctx: nothing.
  - a-no-os-chdir: `os.Setenv` in tests, left to usetesting.

## Run

From this directory:

```sh
golangci-lint run ./bad/...
golangci-lint run ./good/...
```

### Output on bad/ (exit 1)

```text
bad/ctx_todo.go:10:15: use of `context.TODO` forbidden because "pass the caller's ctx (go.md ctx-sources)" (forbidigo)
	return fetch(context.TODO(), id)
	             ^
bad/equal_error_test.go:16:2: use of `require.EqualError` forbidden because "use require.ErrorIs, or ErrorContains for the facts (go.md err-test-identity)" (forbidigo)
	require.EqualError(t, err, "load user ada: not found", "expected not found")
	^
bad/errors_unwrap.go:21:9: use of `errors.Unwrap` forbidden because "use errors.Is or errors.As (go.md err-compare)" (forbidigo)
	return errors.Unwrap(err) == ErrNotFound
	       ^
bad/handler_req_ctx_test.go:17:9: use of `httptest.NewRequest` forbidden because "use httptest.NewRequestWithContext(t.Context(), ...) (go.md test-ctx)" (forbidigo)
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	       ^
bad/os_chdir_test.go:18:21: use of `os.Chdir` forbidden because "use t.Chdir (go.md test-isolation)" (forbidigo)
	require.NoError(t, os.Chdir(dir), "expected to enter the directory")
	                   ^
bad/real_clock.go:14:9: use of `time.Now` forbidden because "take a clock (go.md clock-inject)" (forbidigo)
	return time.Now().After(deadline)
	       ^
bad/real_clock.go:19:9: use of `time.Since` forbidden because "take a clock (go.md clock-inject)" (forbidigo)
	return time.Since(start)
	       ^
bad/real_clock.go:24:9: use of `time.Until` forbidden because "take a clock (go.md clock-inject)" (forbidigo)
	return time.Until(deadline)
	       ^
bad/real_clock.go:29:9: use of `wall.Now` forbidden because "take a clock (go.md clock-inject)" (forbidigo)
	return wall.Now().Unix()
	       ^
bad/sleep_in_tests_test.go:17:2: use of `time.Sleep` forbidden because "tests never sleep (go.md clock-inject, test-eventually)" (forbidigo)
	time.Sleep(50 * time.Millisecond)
	^
bad/slog_only.go:14:2: use of `fmt.Println` forbidden because "log with the slog logger from ctx (go.md log-style)" (forbidigo)
	fmt.Println("processed", n)
	^
bad/slog_only.go:15:2: use of `log.Printf` forbidden because "log with the slog logger from ctx (go.md log-style)" (forbidigo)
	log.Printf("processed %d", n)
	^
bad/slog_only.go:16:2: use of `slog.Default` forbidden because "take the logger from ctx (go.md log-style, ctx-scope)" (forbidigo)
	slog.Default().Info("processed", "count", n)
	^
bad/testing_testing.go:10:5: use of `testing.Testing` forbidden because "production code never branches on testing.Testing (go.md bb-setup)" (forbidigo)
	if testing.Testing() {
	   ^
14 issues:
* forbidigo: 14
```

### Output on good/ (exit 0)

```text
0 issues.
```

Both packages' tests pass (`go test ./...`): the guard is about form,
`bad/` works by luck (the sleep, the shared working directory).

### The exclusions do work

The same config with the `exclusions:` block removed, run on a copy of
`good/` plus a file `p/p.go` of known gaps (see below):

```text
good/clock/clock.go:17:40: use of `time.Now` forbidden because "take a clock (go.md clock-inject)" (forbidigo)
func (System) Now() time.Time { return time.Now().UTC() }
                                       ^
good/config.go:14:9: use of `os.Chdir` forbidden because "use t.Chdir (go.md test-isolation)" (forbidigo)
	return os.Chdir(dir)
	       ^
p/p.go:13:9: use of `time.Now` forbidden because "take a clock (go.md clock-inject)" (forbidigo)
	now := time.Now
	       ^
3 issues:
* forbidigo: 3
```

So without the rules, the clock package and the production `os.Chdir`
are flagged; with them, `good/` is clean.

## Tried / didn't work

- **`slog.Info(...)` and the other package-level slog functions are not
  caught.** They log through the global logger without naming
  `slog.Default`; `p/p.go` above calls `slog.Info` and it is not in the
  output. The catalog row pairs this with `sloglint` `no-global: all`,
  which is not part of this block; adding `^slog\.(Debug|Info|Warn|Error|Log)(Context|Attrs)?$`
  to forbidigo works: on the same copy it reports
  ``p/p.go:11:2: use of `slog.Info` forbidden`` (not added here, as the
  catalog row names sloglint for it).
- **`fmt.Fprintln(os.Stderr, ...)` is not caught** by `^fmt\.Print`;
  forbidding `Fprint` would also flag a CLI writing its real output to
  `os.Stdout`, so it is left out.
- A function value (`now := time.Now`) is caught, not only a call.
- Exclusions match the message text, which holds both the forbidden
  name and the `msg`. A `msg` that named a function another exclusion
  matches (say "use time.Sleep" on the `time.Now` pattern) would be
  excluded by the wrong rule, so no `msg` here names `time.Now`,
  `time.Sleep`, `os.Chdir` or `testing.Testing`.
