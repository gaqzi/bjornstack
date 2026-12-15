# defer-close-written

A go/analysis analyzer that reports a bare `defer f.Close()` on a file
the same function opened for writing. Catalog row
`b-defer-close-written`, build order 29, in
`docs/guards/go-catalog.md`.

## Rule enforced

`languages/go.md`, rule **err-check**, under "Go pitfalls": a bare
`defer f.Close()` discards Close's error, which for a file that was
written can be the only report that the write failed; use it only for
a file that was only read, and close a written file explicitly on the
success path or in a deferred function that returns the error.

## What it reports

`defer x.Close()` (no arguments) where `x` is a local variable assigned
in the same function from `os.Create`, `os.CreateTemp`, or `os.OpenFile`
whose flag is a constant with `O_WRONLY` or `O_RDWR` set. A deferred
closure that checks Close's error, and any file from `os.Open`, are
not reported.

## Protocol handoff

- **Rule ids:**
  - b-defer-close-written: `languages/go.md` err-check § Go pitfalls.
- **Guard covers:**
  - b-defer-close-written: a bare `defer x.Close()` where `x` is a
    local assigned in the same function from `os.Create`,
    `os.CreateTemp`, or `os.OpenFile` with a constant `O_WRONLY` or
    `O_RDWR` flag.
- **Protocol keeps:**
  - b-defer-close-written: files opened elsewhere (a parameter, a
    helper's result, a struct field, a flag computed at run time); a
    deferred closure that discards `Close`'s error
    (`defer func() { _ = f.Close() }()`); a non-deferred discarded
    `Close`, which errcheck reports today but would not under C1's
    proposal until this guard is widened.

## Commands

```sh
go test ./analyzer/...
go run ./cmd/defer-close-written ./bad/...
go run ./cmd/defer-close-written ./good/...
```

Output on `bad/` (verbatim; exit code 1 from `go run`, the analyzer
exits 3):

```
/home/ba/workspace/bjornstack/.claude/worktrees/agent-a483e042216e36fd9/examples/guards/defer-close-written/bad/report.go:19:2: defer f.Close() discards the error of closing a file opened with os.Create: close it on the success path and return the error (err-check)
/home/ba/workspace/bjornstack/.claude/worktrees/agent-a483e042216e36fd9/examples/guards/defer-close-written/bad/report.go:33:2: defer f.Close() discards the error of closing a file opened with os.OpenFile: close it on the success path and return the error (err-check)
exit status 3
```

Output on `good/`: nothing, exit code 0. `good/report.go` keeps a bare
`defer f.Close()` in `ReadReport`, on a file from `os.Open`, which is
not reported.

`go test ./analyzer/...` prints `ok  	example.com/guards/defer-close-written/analyzer`.

## Known false positives and negatives

- False negative: files opened elsewhere are not traced (catalog
  "med"): a file passed in as a parameter, returned by a helper, held
  in a struct field, or opened with a flag computed at run time.
- False negative: `defer func() { f.Close() }()` and
  `defer func() { _ = f.Close() }()` discard the error just as well
  but are not matched; only the bare form is.
- False positive: a file opened for writing but, on that path, never
  written to (say, created only to reserve a name) is reported.
- The write-flag test uses the `os.O_WRONLY|os.O_RDWR` values of the
  platform the analyzer runs on; they are the same on Linux and
  macOS, not checked on Windows.

## Plugging into golangci-lint (module plugin system)

Same as the trial recorded on branch `guards/no-test-logic`
(`examples/guards/no-test-logic/README.md`): add `plugin/plugin.go`
calling `register.Plugin("deferclosewritten", New)`, list the module
in `.custom-gcl.yml`, enable `deferclosewritten` under
`linters.settings.custom`. Not run for this analyzer.

## Tried / didn't work

- errcheck (golangci-lint 2.16.0, default settings) already reports a
  bare `defer f.Close()`, but on every file, read-only ones included.
  `golangci-lint run --enable-only errcheck ./good/...` reports the
  read-only `ReadReport`:

  ```text
  good/report.go:52:15: Error return value of `f.Close` is not checked (errcheck)
  	defer f.Close()
  	             ^
  1 issues:
  * errcheck: 1
  ```

  So errcheck cannot express "only for a written file": with it on,
  the read-only case the rule allows needs `_ =` in a closure or a
  `//nolint:errcheck // <why>`. This analyzer is the narrow half that
  stays useful where errcheck's `Close` reports are excluded.
