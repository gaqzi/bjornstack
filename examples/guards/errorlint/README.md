# errorlint

errorlint reports error checks that break once the error is wrapped:
`==`, a type assertion, a type switch (catalog build order 6, row
a-errorlint in `docs/guards/go-catalog.md`).

## Rule it enforces

- `languages/go.md`, heading "Go pitfalls", rule **err-compare**:
  compare errors with `errors.Is`/`errors.As`, never `==`, a type
  assertion or a type switch.
- `strategies/failure-identity.md`, step **compare-identity-not-text**.

Settings: `comparison: true`, `asserts: true`, `errorf: false`.
`errorf` stays off because go.md **err-wrap-verb** wants `%v` at the
edge of a unit, and errorf would demand `%w` everywhere.

## Protocol handoff

- **Rule ids:**
  - a-errorlint: `languages/go.md` err-compare § Go pitfalls;
    `strategies/failure-identity.md` compare-identity-not-text §
    Failure Identity.
- **Guard covers:**
  - a-errorlint: comparing an error with `==`, a type assertion on an
    error and a type switch on one.
- **Protocol keeps:**
  - a-errorlint: a sentinel a project's own function documents as
    returned unwrapped, taken by `//nolint:errorlint // <why>`.

## Run

From this directory:

```sh
golangci-lint run ./bad/...
golangci-lint run ./good/...
```

`errors.go` in each package holds the shared sentinel and a function
returning a wrapped error; it is not an example itself.

## Output on bad/

```text
$ golangci-lint run ./bad/...
bad/asserts.go:10:15: type assertion on error will fail on wrapped errors. Use errors.As to check for specific errors (errorlint)
	if pe, ok := lookup().(*fs.PathError); ok {
	             ^
bad/comparison.go:9:9: comparing with == will fail on wrapped errors. Use errors.Is to check for a specific error (errorlint)
	return lookup() == ErrNotFound
	       ^
bad/typeswitch.go:10:9: type switch on error will fail on wrapped errors. Use errors.As to check for specific errors (errorlint)
	switch lookup().(type) {
	       ^
3 issues:
* errorlint: 3
(exit status 1)
```

## Output on good/

```text
$ golangci-lint run ./good/...
0 issues.
(exit status 0)
```

## Tried / didn't work

- With `errorf: true` the deliberate edge `fmt.Errorf("load: %v", err)`
  in `good/compare.go` is reported as "non-wrapping format verb for
  fmt.Errorf. Use `%w` to format errors", which contradicts
  err-wrap-verb; that is why the setting is off.
- `err == io.EOF` is reported too, unless the error comes straight from
  an `io.Reader.Read`-style call errorlint knows about (it carries an
  allow-list of stdlib functions that return bare sentinels). A
  project's own "returns the sentinel unwrapped" contract is not known
  to it and takes `//nolint:errorlint // <why>`.
- `errors.AsType` (Go 1.26) in `good/` is accepted; errorlint does not
  ask for the older `errors.As(err, &target)` form.
