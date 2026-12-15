# testpackage

testpackage reports a test file that declares the package under test
instead of `package foo_test`, `export_test.go` included (catalog build
order 8, row a-test-pkg in `docs/guards/go-catalog.md`).

## Rule it enforces

- `languages/go.md`, heading "Packages and layout", rule **test-pkg**:
  tests are in `package foo_test`; no test file declares `package foo`,
  not even `export_test.go`.
- `strategies/public-api-surface-testing.md`, step
  **tests-outside-package**.

## Protocol handoff

- **Rule ids:**
  - a-test-pkg: `languages/go.md` test-pkg § Pattern mappings >
    Packages and layout; `strategies/public-api-surface-testing.md`
    tests-outside-package § Public API Surface Testing.
- **Guard covers:**
  - a-test-pkg: every test file not in `package foo_test`,
    `export_test.go` and `internal_test.go` included.
- **Protocol keeps:**
  - a-test-pkg: nothing.

## Run

From this directory:

```sh
golangci-lint run ./bad/...
golangci-lint run ./good/...
```

## Output on bad/

```text
$ golangci-lint run ./bad/...
bad/export_test.go:4:9: package should be `bad_test` instead of `bad` (testpackage)
package bad
        ^
bad/sum_test.go:5:9: package should be `bad_test` instead of `bad` (testpackage)
package bad
        ^
2 issues:
* testpackage: 2
(exit status 1)
```

## Output on good/

```text
$ golangci-lint run ./good/...
0 issues.
(exit status 0)
```

## Tried / didn't work

- The option name `skip-regexp` (marked "from memory" in the catalog)
  exists in golangci-lint 2.16.0; `golangci-lint config verify` accepts
  it and it takes effect.
- With testpackage's default settings only `bad/sum_test.go` is
  reported; `bad/export_test.go` is skipped by the default skip pattern,
  which covers `export_test.go` and `internal_test.go`. Setting `skip-regexp: '^$'`
  (a pattern no file name matches) is what makes it reported.
- `good/` has no `export_test.go` at all: under test-pkg it would have
  to be `package good_test`, where it can export nothing, so the
  compliant fix is to test through the real exports (or move the
  algorithm to an `internal/` package).
