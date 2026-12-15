# mock-test-t

A go/analysis analyzer that reports a testify mock set up with `.On`
that is never given `.Test(t)`. Catalog row `b-mock-test-t`, build
order 29, in `docs/guards/go-catalog.md`.

## Rule enforced

`languages/go.md`, rule **coord-doubles**, under "Unit tests and
coordinators": a `testify/mock` double "calls `.Test(t)` before use, so
an unexpected call fails instead of panicking".

## What it reports

Per top-level function (closures inside it included), a local variable
whose `On` method is testify's `(*mock.Mock).On`, with no
`.Test(...)` call on the same variable anywhere in that function. The
report sits on the first `On` call. A variable assigned from a call
that is passed a `*testing.T`, such as `m := newMailer(t)` or
mockery's `NewMockMailer(t)`, counts as tested, since such a
constructor calls `Test` itself.

## Protocol handoff

- **Rule ids:**
  - b-mock-test-t: `languages/go.md` coord-doubles § Pattern mappings >
    Unit tests and coordinators.
- **Guard covers:**
  - b-mock-test-t: a local testify mock set up with `On` in a function
    that never calls `Test` on it and did not get it from a call passed
    a `*testing.T`.
- **Protocol keeps:**
  - b-mock-test-t: that a constructor passed `t` really calls `Test`;
    mocks held in struct fields or returned from a call without `t`;
    that `Test` comes before the code under test calls the mock.

## Commands

```sh
go test ./analyzer/...
go run ./cmd/mock-test-t ./bad/...
go run ./cmd/mock-test-t ./good/...
```

Output on `bad/` (verbatim; exit code 1 from `go run`, the analyzer
exits 3):

```
/home/ba/workspace/bjornstack/.claude/worktrees/agent-a483e042216e36fd9/examples/guards/mock-test-t/bad/notifier_test.go:24:2: mock m is set up with On but never given .Test(t): an unexpected call panics instead of failing the test (coord-doubles)
exit status 3
```

Output on `good/`: nothing, exit code 0. `good/` has both forms: a
`newMailer(t)` helper and an inline `m.Test(t)`.

`go test ./analyzer/...` prints `ok  	example.com/guards/mock-test-t/analyzer`.

## What the flagged code does

Both tests pass as written. In a scratch copy where `Welcome` is
called with `eve@example.com` instead of the address the mock was set
up with, `go test ./bad/` panics:

```
--- FAIL: TestWelcome (0.00s)
panic: 
	
	mock: Unexpected Method Call
```

and a panic ends the whole test binary, so later tests in the package
do not run. The same change in `good/` fails only that test, through
`t`, with the mock's diff:

```
--- FAIL: TestWelcome (0.00s)
    mock.go:361: 
        
        mock: Unexpected Method Call
```

## Known false positives and negatives

- False negative: any call passed a `*testing.T` counts as a
  constructor that calls `Test`, whether or not it does.
- False negative: a mock held in a struct field (`s.mailer.On(...)`)
  or returned from a call without `t` is not judged; only local
  variables are tracked.
- False positive: a mock built in one function and given `.Test(t)` in
  another (say, set up in a helper that takes the mock, not `t`) is
  reported in the function that calls `On`.
- A `Test` call after `On` counts; the rule says "before use", and
  what matters is that it comes before the code under test calls the
  mock, which the analyzer does not order.

## Plugging into golangci-lint (module plugin system)

Same as the trial recorded on branch `guards/no-test-logic`
(`examples/guards/no-test-logic/README.md`): add `plugin/plugin.go`
calling `register.Plugin("mocktestt", New)`, list the module in
`.custom-gcl.yml`, enable `mocktestt` under `linters.settings.custom`.
Not run for this analyzer.

## Tried / didn't work

- The catalog row's "in a `Build(t)` it came from" was widened to any
  call passed a `*testing.T`, since a mock constructor is not always
  named `Build` (mockery generates `NewMockX(t)`); the cost is the
  first false negative above.
- The analysistest data uses a stub of testify's `mock` package; the
  real one is exercised by `bad/` and `good/`.
