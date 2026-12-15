# golangci-core

The base golangci-lint v2 configuration every other golangci guard adds to
(catalog build order 1, row a-golangci-core in `docs/guards/go-catalog.md`).

## Rule it enforces

`languages/go.md`, heading "Tooling", rule **tool-guards**: golangci-lint
in a `.golangci.yml` at the module root with at least errcheck,
forcetypeassert, nilerr, govet, staticcheck, thelper, paralleltest,
testifylint, revive and goimports.

`bad/` has one file per linter; `good/` is the same code made compliant.
paralleltest and testifylint are enabled here because the rule lists
them, but their examples live on the branches that own them
(`guards/paralleltest`, `guards/testifylint`), so `bad/` has no file for
them.

## Protocol handoff

- **Rule ids:**
  - a-golangci-core: `languages/go.md` tool-guards § Tooling.
  - a-forcetypeassert: `languages/go.md` tool-guards § Tooling;
    `tenets/fail-early-and-loud.md` § Fail Early and Loud.
  - a-nilerr: `tenets/fail-early-and-loud.md`
    silent-default-substitution § Fail Early and Loud.
- **Guard covers:**
  - a-golangci-core: one `.golangci.yml` enabling errcheck,
    forcetypeassert, nilerr, govet, staticcheck, thelper, paralleltest,
    testifylint, revive and goimports, at their defaults.
  - a-forcetypeassert: every unchecked type assertion.
  - a-nilerr: returning nil while holding a non-nil error.
- **Protocol keeps:**
  - a-golangci-core: nothing; each linter's tuned settings are their
    own guards' (errcheck `check-blank` in one-line-enables, revive,
    testifylint, paralleltest's black-box scope, which C5 says this
    config lacks).
  - a-forcetypeassert: nothing.
  - a-nilerr: nothing.

## Run

From this directory:

```sh
golangci-lint run ./bad/...
golangci-lint run ./good/...
```

## Output on bad/

```text
$ golangci-lint run ./bad/...
bad/errcheck.go:10:11: Error return value of `os.Remove` is not checked (errcheck)
	os.Remove(path)
	         ^
bad/forcetypeassert.go:8:9: type assertion must be checked (forcetypeassert)
	return v.(string)
	       ^
bad/goimports.go:7:1: File is not properly formatted (goimports)
	"strings"
^
bad/govet.go:10:28: printf: fmt.Sprintf format %d has arg name of wrong type string (govet)
	return fmt.Sprintf("hello %d", name)
	                          ^
bad/nilerr.go:13:3: error is not nil (line 11) but it returns nil (nilerr)
		return 0, nil
		^
bad/revive.go:7:5: var-naming: var UserId should be UserID (revive)
var UserId = 1
    ^
bad/staticcheck.go:10:2: SA4006: this value of out is never used (staticcheck)
	out := strings.TrimSpace(s)
	^
bad/thelper_test.go:8:6: test helper function should start from t.Helper() (thelper)
func mustPositive(t *testing.T, n int) {
     ^
8 issues:
* errcheck: 1
* forcetypeassert: 1
* goimports: 1
* govet: 1
* nilerr: 1
* revive: 1
* staticcheck: 1
* thelper: 1
(exit status 1)
```

## Output on good/

```text
$ golangci-lint run ./good/...
0 issues.
(exit status 0)
```

## Tried / didn't work

- A rule comment placed directly above `package` becomes the package
  doc comment, and revive's default `package-comments` rule then reports
  "package comment should be of the form "Package bad ..."" on every
  file. Each example file therefore has a blank line between its header
  comment and `package`, and `doc.go` carries the real package comment.
- With no `rules:` block revive runs its default rule set (var-naming,
  package-comments, exported and others); the tuned set is on
  `guards/revive`.
- goimports is a formatter in v2: it goes under `formatters.enable`, not
  `linters.enable`, and reports "File is not properly formatted" without
  saying what is wrong; `golangci-lint fmt` or `golangci-lint run --fix`
  shows or applies the change.
- staticcheck in v2 includes the former gosimple and stylecheck checks;
  there is no separate `gosimple` or `stylecheck` linter to enable.
