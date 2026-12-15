# goleak-present: goleak in every package that starts goroutines

Catalog build-order entry 17 (`docs/guards/go-catalog.md`, list b,
b-goleak-present, with a-goleak): a CI script over `go list` that fails
a package whose code starts a goroutine and whose tests never run
goleak. goleak itself (a-goleak) then fails the test run on a leak.

## Rule enforced

- `languages/go.md` tool-guards, under "Tooling":
  `go.uber.org/goleak` in every package whose code starts goroutines,
  as `goleak.VerifyTestMain(m)` or `defer goleak.VerifyNone(t)`.
- `languages/go.md` goroutines, under "Go style": code that starts a
  goroutine has a way to wait for it to exit, which goleak checks.

Files:

- `check.sh`: POSIX sh. `go list -f` gives each package's non-test
  files (`GoFiles`) and test files (`TestGoFiles`, `XTestGoFiles`); a
  package is flagged when a non-test file has a line starting with the
  `go` keyword and no test file calls `goleak.VerifyTestMain(` or
  `goleak.VerifyNone(`.
- `bad/worker`: starts a goroutine that never exits; its tests have no
  goleak. Flagged by `check.sh`.
- `bad/leaky`: the same leak, with `goleak.VerifyTestMain`. `check.sh`
  passes it (goleak is present) and `go test` fails it (a-goleak).
- `good/worker`: the goroutine stops on `Close`, the test registers
  `t.Cleanup(w.Close)`, and `VerifyTestMain` passes.
- `good/pricing`: no goroutine, no goleak, not flagged.

## Protocol handoff

- **Rule ids:**
  - b-goleak-present: `languages/go.md` tool-guards § Tooling;
    goroutines § Go style.
  - a-goleak: `languages/go.md` tool-guards § Tooling; goroutines § Go
    style.
- **Guard covers:**
  - b-goleak-present: a package whose non-test code has a line starting
    with `go` and whose test files never call `goleak.VerifyTestMain`
    or `goleak.VerifyNone`.
  - a-goleak: at run time, a goroutine still running when the
    package's tests end, where goleak is present.
- **Protocol keeps:**
  - b-goleak-present: a `go` statement not at the start of a line (in a
    one-line func literal); goleak called through a shared helper,
    which is flagged; goroutines started only in test files.
  - a-goleak: `VerifyNone` in some tests but not others, which leaves
    the rest unchecked (prefer `VerifyTestMain`); the signal that stops
    a goroutine (c-goroutines-lifetime).

## Command

Run from this directory:

```sh
sh check.sh ./bad/...
sh check.sh ./good/...
go test -count=1 ./bad/...
go test -count=1 ./good/...
```

## Output on bad/ (go 1.27.5, goleak v1.3.0)

`sh check.sh ./bad/...`:

```
example.com/guards/goleak-present/bad/worker: starts a goroutine (worker.go:15) but no test calls goleak.VerifyTestMain or goleak.VerifyNone (b-goleak-present, languages/go.md tool-guards)
exit=1
```

`go test -count=1 ./bad/...` (a-goleak catching the leak in
`bad/leaky`; `bad/worker` leaks the same goroutine and passes):

```
PASS
goleak: Errors on successful test run: found unexpected goroutines:
[Goroutine 22 in state select, with example.com/guards/goleak-present/bad/leaky.(*Worker).run on top of the stack:
example.com/guards/goleak-present/bad/leaky.(*Worker).run(...)
	/home/ba/workspace/bjornstack/.claude/worktrees/agent-af444d917743b80cb/examples/guards/goleak-present/bad/leaky/leaky.go:28
created by example.com/guards/goleak-present/bad/leaky.Start in goroutine 21
	/home/ba/workspace/bjornstack/.claude/worktrees/agent-af444d917743b80cb/examples/guards/goleak-present/bad/leaky/leaky.go:15 +0xd6
]
FAIL	example.com/guards/goleak-present/bad/leaky	0.463s
ok  	example.com/guards/goleak-present/bad/worker	0.004s
FAIL
exit=1
```

## Output on good/

`sh check.sh ./good/...`:

```
exit=0
```

`go test -count=1 ./good/...`:

```
ok  	example.com/guards/goleak-present/good/pricing	0.006s
ok  	example.com/guards/goleak-present/good/worker	0.004s
exit=0
```

## False positives and negatives

Both checked on a scratch module:

- False negative: a go statement inside a one-line func literal,
  `func Run() { defer func() { go f() }() }`, which gofmt leaves on one
  line. The line does not start with `go`, so the package is not
  flagged.
- False positive: a raw string whose line starts with `go `, such as a
  usage text holding `go build ./...`, is read as a go statement.
  A line in a `/* */` comment starting with `go ` is the same.
- False positive: a package whose tests call goleak through a shared
  helper (`leakcheck.VerifyNone(t)` wrapping goleak) is flagged; the
  script looks for the `goleak.` call in the package's own test files.
- Not covered: goroutines started only in test files (a double that
  runs a server) are not counted; the rule names "code that starts
  goroutines", and `go list`'s `GoFiles` excludes tests. A package with
  no test files at all is flagged when it starts a goroutine, as it
  should be.
- Presence is not use: `goleak.VerifyNone(t)` in one test of ten
  satisfies the script, while the other nine may leak. That is why
  `VerifyTestMain` is the form to prefer.

An analyzer walking the AST for `*ast.GoStmt` would remove the first
two; the script stays a script because the catalog row names one and it
needs no build step.

## Tried / didn't work

- No approach failed outright; the limits above come from reading Go
  with grep. A pattern for `go func` alone, the form most examples
  show, finds nothing in `bad/worker` (its goroutine is `go w.run()`),
  so the script matches the keyword followed by any whitespace.
