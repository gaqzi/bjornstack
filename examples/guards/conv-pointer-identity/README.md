# conv-pointer-identity

The guard that convention **v-pointer-identity** unlocks: a go/analysis
analyzer that reports an exported error type whose `Error()` is on a
value receiver, plus two checks golangci-lint already has for the
`errors.As` half. Convention rank 21 in "Conventions that unlock
guards", `docs/guards/go-catalog.md`; it unlocks row
`c-err-pitfalls-facts`, the err-as-pointer half only.

## The convention

Error types implement `Error()` on a pointer receiver and are always
returned as a pointer, so the `errors.As` target is always `*T`.

## Rule enforced

- `languages/go.md`, rule **err-as-pointer**, under "Go pitfalls":
  `errors.As` into a value type silently misses an error returned as a
  pointer.
- Serves `languages/go.md` **err-identity** ("Errors") and
  `strategies/failure-identity.md`.

## What it reports

- `pointer-identity` (the analyzer in `analyzer/`): a method
  `Error() string` on a value receiver of an exported named type. An
  unexported type is left alone, since no caller outside its package can
  name it as an `errors.As` target.
- `.golangci.yml`: `govet`'s `errorsas` and testifylint's `error-is-as`.
  Under the convention a value `T` has no `Error` method, so it does not
  implement `error`, and both reject `errors.As(err, &v)` and
  `require.ErrorAs(t, err, &v)` with `v` of type `T`. The catalog asked
  the analyzer to do this half too; these existing checks already do it
  once the receiver half holds, so the analyzer does not repeat it.

## Protocol handoff

- **Convention:** Declare `Error()` on a pointer receiver for every
  exported error type, and return it as a pointer, so the `errors.As`
  target is always `*T`.

  ```go
  type NotFoundError struct{ ID string }

  func (e *NotFoundError) Error() string { ... }

  var nf *NotFoundError
  errors.As(err, &nf)
  ```

- **Rule ids:**
  - c-err-pitfalls-facts (err-as-pointer only): `languages/go.md`
    err-as-pointer § Go pitfalls. The row's other sources,
    err-join-match, err-equate-errors and err-timeout-ctx § Go pitfalls,
    are facts this guard does not touch.
- **Guard covers:**
  - c-err-pitfalls-facts: an `Error()` on a value receiver of an
    exported named type (the analyzer), and with that `errors.As` or
    `require.ErrorAs` into a value of such a type (govet `errorsas`,
    testifylint `error-is-as`).
- **Protocol keeps:**
  - c-err-pitfalls-facts: imported error types that break the
    convention, and `errors.As` into a value of one, which pass; the
    err-join-match, err-equate-errors and err-timeout-ctx facts. The
    doc-comments line on "whether it comes as a pointer" says nothing
    new under the convention.

## Commands

Run from this directory:

```sh
go test ./analyzer/...
go run ./cmd/pointer-identity ./bad/...
go run ./cmd/pointer-identity ./good/...
golangci-lint run ./bad/...
golangci-lint run ./good/...
```

Output on `bad/` (verbatim; exit code 1 from `go run`, the analyzer
exits 3):

```
/home/ba/workspace/bjornstack/.claude/worktrees/agent-af9cff42238e9da21/examples/guards/conv-pointer-identity/bad/store.go:14:6: Error() on value receiver ConflictError: declare it on *ConflictError so the errors.As target is always *ConflictError (v-pointer-identity)
exit status 3
```

`golangci-lint run ./bad/...` (golangci-lint 2.16.0, exit 1):

```
bad/store.go:29:9: errorsas: second argument to errors.As must be a non-nil pointer to either a type that implements error, or to any interface type (govet)
	return errors.As(err, &nf)
	       ^
bad/store_test.go:15:2: error-is-as: second argument to require.ErrorAs must be a non-nil pointer to either a type that implements error, or to any interface type (testifylint)
	require.ErrorAs(t, bad.Get("a"), &nf, "expected a NotFoundError")
	^
2 issues:
* govet: 1
* testifylint: 1
```

`errorsas` is in the vet set `go test` runs, so `go test ./bad/...`
also fails: `FAIL example.com/guards/conv-pointer-identity/bad [build
failed]`, with the same errorsas line.

Output on `good/`: the analyzer prints nothing, exit 0;
`golangci-lint run ./good/...` prints `0 issues.`, exit 0;
`go test -count=1 ./good/...` prints
`ok  	example.com/guards/conv-pointer-identity/good`.

`go test ./analyzer/...` prints
`ok  	example.com/guards/conv-pointer-identity/analyzer`. Removing the
`// want` on `Errno` in `analyzer/testdata/src/a/a.go` made it fail with
"unexpected diagnostic", so the test pins the reports.

## False positives and negatives

- The standard library does not follow the convention:
  `./pointer-identity -test=false std` (after `go build -o
  pointer-identity ./cmd/pointer-identity`) reports 53 exported types,
  exit 3, among them `syscall.Errno`, `base64.CorruptInputError`,
  `x509.HostnameError` and `url.EscapeError`. Run it on the project's
  own module only; a project wrapping such a type still has to know
  that type's own form.
- By design, a scalar error type such as `type Errno int` with a value
  receiver is reported. Go idiom accepts it; the convention does not.
- False negative: an imported type that breaks the convention (the
  standard library's, a dependency's) is not checked, and `errors.As`
  into a value of it passes errorsas, since the value implements
  `error`. Converting such a type at the edge is the caller's job.
- Not covered: the "always returned as a pointer" half for values
  built in code, `return ConflictError{}` on a pointer-receiver type,
  does not compile when the result is `error`, so the compiler holds
  it.

## Cost and conflict

Cost: low, a receiver change per value-receiver error type. Conflict:
it narrows `languages/go.md` **doc-comments** ("Pattern mappings"),
which has a doc say "the type and whether it comes as a pointer, which
decides the `errors.As` target": under the convention the answer is
always pointer, so that part of the doc says nothing new.

## Tried / didn't work

- Reporting unexported types as well gave 93 reports on the standard
  library, 40 of them unexported types (`runtime.errorString`,
  `context.deadlineExceededError`) that no caller can name; the
  analyzer now skips them.
- Reimplementing the `errors.As` target check in the analyzer was
  dropped before it was built: a scratch run showed `go vet`'s errorsas
  and testifylint's error-is-as both already reject a value target whose
  type has only a pointer-receiver `Error`.
