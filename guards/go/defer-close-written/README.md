# defer-close-written

Kind: analyzer
Status: works
Summary: no discarded `Close` on a file opened for writing

A go/analysis analyzer that reports a discarded `Close` on a file the
same function opened for writing. Catalog row
`b-defer-close-written`, build order 29, in
`guards/go/catalog.md`.

## Rule enforced

`languages/go.md`, rule **err-check**, under "Go pitfalls": Close's
error, which for a file that was written can be the only report that
the write failed, is not discarded; close a written file on the success
path or in a deferred function that returns the error. A file that was
only read is closed with `defer func() { _ = f.Close() }()`, which
errcheck lets through.

## What it reports

A discarded `x.Close()` (no arguments) where `x` is a local variable
assigned in the same function from `os.Create`, `os.CreateTemp`, or
`os.OpenFile` whose flag is a constant with `O_WRONLY` or `O_RDWR` set:
a bare `defer x.Close()`, a bare `x.Close()` statement, or
`_ = x.Close()`, deferred, inside a deferred closure or not. A `Close`
whose error is used, and any file from `os.Open`, are not reported.

One discard passes: `_ = x.Close()` where the function is already
returning an earlier error.

```go
if _, err := io.Copy(f, src); err != nil {
	_ = f.Close()
	return err
}
return f.Close()
```

All of these must hold:

- The discard is a direct statement of the body of an `if` whose
  condition is `<variable> != nil`, where the variable's type implements
  `error`. A branch on any other condition, such as `err != nil && x`,
  `err == nil` or `s.err != nil`, is still reported.
- That body ends in a `return`, and every `return` in it, those in func
  literals aside, names a value for the function's last error result,
  other than the literal `nil`, or returns what one call returns. A
  naked `return` does not count.
- No `break`, `continue` or `goto` in that body goes to a place outside
  it.
- The discard is not inside a deferred func literal.
- After that `if`, the same function uses the error of an `x.Close()`
  that is not inside the body of any such `if`.

## Protocol handoff

- **Rule ids:**
  - b-defer-close-written: `languages/go.md` err-check § Go pitfalls.
- **Guard covers:**
  - b-defer-close-written: a discarded `Close` (a bare `defer
    x.Close()`, a bare `x.Close()`, or `_ = x.Close()`, deferred or not,
    except `_ = x.Close()` in an `err != nil` branch that returns an
    error, when a later `Close` is checked) where `x` is a local assigned
    in the same function from `os.Create`, `os.CreateTemp`, or
    `os.OpenFile` with a constant `O_WRONLY` or `O_RDWR` flag.
- **Protocol keeps:**
  - b-defer-close-written: files opened elsewhere (a parameter, a
    helper's result, a struct field, a flag computed at run time); a
    written writer that is not an `os` file, such as a `gzip.Writer`,
    closed with `_ = zw.Close()`; that the later `Close` which lets a
    discard pass runs on every path to success.

<!-- generated:run -->
## Run

Catalog rows: [b-defer-close-written](../catalog.md#b-implementable-ourselves)

```sh
$ go test ./analyzer/...
$ go build -o bin/defer-close-written ./cmd/defer-close-written
$ bin/defer-close-written ./bad/...
$ bin/defer-close-written ./good/...
```
<!-- /generated:run -->

<!-- generated:output-bad -->
## Output on bad/

```
$ bin/defer-close-written ./bad/...
./bad/report.go:19:2: defer f.Close() discards the error of closing a file opened with os.Create: close it on the success path and return the error (err-check)
./bad/report.go:33:2: defer f.Close() discards the error of closing a file opened with os.OpenFile: close it on the success path and return the error (err-check)
(exit status 3)
```
<!-- /generated:output-bad -->

<!-- generated:output-good -->
## Output on good/

```
$ go test ./analyzer/...
ok  	github.com/gaqzi/bjornstack/guards/go/defer-close-written/analyzer
(exit status 0)
```

```
$ bin/defer-close-written ./good/...
(exit status 0)
```
<!-- /generated:output-good -->

<!-- generated:code-bad -->
## Code: bad/

### bad/report.go

```go
// Package bad breaks languages/go.md err-check (catalog row
// b-defer-close-written, guards/go/catalog.md): a bare defer
// f.Close() on a file it writes. On a full disk or a network file
// system the write can succeed into a buffer and fail only at Close,
// so SaveReport returns nil for a report that was never stored.
package bad

import (
	"fmt"
	"os"
)

// SaveReport writes body to path.
func SaveReport(path, body string) error {
	f, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("create report: %w", err)
	}
	defer f.Close()

	if _, err := f.WriteString(body); err != nil {
		return fmt.Errorf("write report: %w", err)
	}
	return nil
}

// AppendLog adds line to the log at path.
func AppendLog(path, line string) error {
	f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY|os.O_CREATE, 0o600)
	if err != nil {
		return fmt.Errorf("open log: %w", err)
	}
	defer f.Close()

	_, err = fmt.Fprintln(f, line)
	return err
}
```
<!-- /generated:code-bad -->

<!-- generated:code-good -->
## Code: good/

### good/report.go

```go
// Package good follows languages/go.md err-check (catalog row
// b-defer-close-written, guards/go/catalog.md): a written file is
// closed on the success path, or in a deferred function that returns
// the error; a file only read may discard the error of Close with
// defer func() { _ = f.Close() }(). On the way out with an earlier
// error, _ = f.Close() may drop the second one.
package good

import (
	"errors"
	"fmt"
	"io"
	"os"
)

// SaveReport writes body to path.
func SaveReport(path, body string) error {
	f, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("create report: %w", err)
	}
	if _, err := f.WriteString(body); err != nil {
		return errors.Join(fmt.Errorf("write report: %w", err), f.Close())
	}
	if err := f.Close(); err != nil {
		return fmt.Errorf("close report: %w", err)
	}
	return nil
}

// CopyReport writes what src holds to path.
func CopyReport(path string, src io.Reader) error {
	f, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("create report: %w", err)
	}
	if _, err := io.Copy(f, src); err != nil {
		_ = f.Close()
		return fmt.Errorf("copy report: %w", err)
	}
	if err := f.Close(); err != nil {
		return fmt.Errorf("close report: %w", err)
	}
	return nil
}

// AppendLog adds line to the log at path.
func AppendLog(path, line string) (err error) {
	f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY|os.O_CREATE, 0o600)
	if err != nil {
		return fmt.Errorf("open log: %w", err)
	}
	defer func() {
		if cerr := f.Close(); cerr != nil && err == nil {
			err = fmt.Errorf("close log: %w", cerr)
		}
	}()

	_, err = fmt.Fprintln(f, line)
	return err
}

// ReadReport returns the report at path. The file is only read, so
// discarding the error of Close loses nothing.
func ReadReport(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", fmt.Errorf("open report: %w", err)
	}
	defer func() { _ = f.Close() }()

	body, err := io.ReadAll(f)
	if err != nil {
		return "", fmt.Errorf("read report: %w", err)
	}
	return string(body), nil
}
```
<!-- /generated:code-good -->

## Run notes

`go test ./analyzer/...` prints `ok  	github.com/gaqzi/bjornstack/guards/go/defer-close-written/analyzer`.

`good/report.go` closes the file in `ReadReport` with
`defer func() { _ = f.Close() }()`, on a file from `os.Open`, which is
not reported.

## Known false positives and negatives

- False negative: files opened elsewhere are not traced (catalog
  "med"): a file passed in as a parameter, returned by a helper, held
  in a struct field, or opened with a flag computed at run time.
- False negative: a writer that is not an `os` file opened in the same
  function (a `gzip.Writer` over a file, a file from a parameter)
  closed with `_ = zw.Close()` passes.
- False negative: a discard passes although the later checked `Close`
  is not on every path to success, or although the returned error
  variable or call gives nil when the program runs.
- False positive: a discard on the way out with an earlier error is
  reported when it sits in a nested block or an `else`, when the branch
  tests something other than `<variable> != nil`, such as
  `errors.Is(err, target)`, or when the branch's last statement is a
  `return` with a label.
- False positive: a file opened for writing but, on that path, never
  written to (say, created only to reserve a name) is reported.
- The write-flag test uses the `os.O_WRONLY|os.O_RDWR` values of the
  platform the analyzer runs on; they are the same on Linux and
  macOS, not checked on Windows.

## Plugging into golangci-lint (module plugin system)

Same as the trial recorded on branch `guards/no-test-logic`
(`guards/go/no-test-logic/README.md`): add `plugin/plugin.go`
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

  So errcheck cannot express "only for a written file". The guards'
  `.golangci.yml` instead lets `_ = x.Close()` through errcheck by its
  source line and this analyzer reports the
  discarded `Close` on a written file, in any of the three forms, except
  the one that passes under "What it reports".
