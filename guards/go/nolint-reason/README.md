# nolint-reason

Kind: lint
Status: works
Summary: every `//nolint` names its linter and a reason, and silences something

nolintlint makes every `//nolint` escape hatch name the linter it
silences and the reason, and removes directives that silence nothing
(catalog build order 2, row a-nolint-reason in
`guards/go/catalog.md`).

## Rule it enforces

`tenets/practicality-beats-purity.md`, violation
**undocumented-deviation** (under "VIOLATIONS:"): a deviation from a rule
states why. The guard-designer skill's escape-hatch check asks the same
of every guard: its opt-out is scoped and carries a reason. Every later
golangci guard relies on this one for its `//nolint:<linter> // <why>`
escape hatch.

## Protocol handoff

- **Rule ids:**
  - a-nolint-reason: `tenets/practicality-beats-purity.md`
    undocumented-deviation § Practicality Beats Purity;
    `.claude/skills/guard-designer/SKILL.md` § Quality checks > Escape
    hatch check.
- **Guard covers:**
  - a-nolint-reason: every `//nolint` names its linter and carries a
    reason, and silences something for an enabled linter.
- **Protocol keeps:**
  - a-nolint-reason: whether the reason is a real one (`// x` passes;
    the agreement half is c-pbp-review); a `//nolint:<linter>` for a
    linter that is not enabled, which is not judged.

<!-- generated:run -->
## Run

Catalog rows: [a-nolint-reason](../catalog.md#a-installable-today)

```sh
$ golangci-lint run --allow-parallel-runners ./bad/...
$ golangci-lint run --allow-parallel-runners ./good/...
```
<!-- /generated:run -->

<!-- generated:output-bad -->
## Output on bad/

```
$ golangci-lint run --allow-parallel-runners ./bad/...
bad/no_explanation.go:11:18: directive `//nolint:errcheck` should provide explanation such as `//nolint:errcheck // this is why` (nolintlint)
	os.Remove(path) //nolint:errcheck
	                ^
bad/not_specific.go:11:19: directive `//nolint // the key may not be set` should mention specific linter such as `//nolint:my-linter` (nolintlint)
	os.Unsetenv(key) //nolint // the key may not be set
	                 ^
bad/unused.go:9:15: directive `//nolint:errcheck // nothing here returns an error` is unused for linter "errcheck" (nolintlint)
	return n * 2 //nolint:errcheck // nothing here returns an error
	             ^
3 issues:
* nolintlint: 3
(exit status 1)
```
<!-- /generated:output-bad -->

<!-- generated:output-good -->
## Output on good/

```
$ golangci-lint run --allow-parallel-runners ./good/...
0 issues.
(exit status 0)
```
<!-- /generated:output-good -->

<!-- generated:code-bad -->
## Code: bad/

### bad/no_explanation.go

```go
// Rule: nolintlint require-explanation. Catalog a-nolint-reason (T:
// practicality-beats-purity.md undocumented-deviation): a deviation
// names its reason.

package bad

import "os"

// Remove drops the error with no reason given.
func Remove(path string) {
	os.Remove(path) //nolint:errcheck
}
```

### bad/not_specific.go

```go
// Rule: nolintlint require-specific. Catalog a-nolint-reason (T:
// practicality-beats-purity.md undocumented-deviation): a deviation is
// scoped to the linter it silences.

package bad

import "os"

// Unset silences every linter on the line, not just errcheck.
func Unset(key string) {
	os.Unsetenv(key) //nolint // the key may not be set
}
```

### bad/unused.go

```go
// Rule: nolintlint allow-unused: false. Catalog a-nolint-reason (T:
// practicality-beats-purity.md undocumented-deviation): a directive
// that silences nothing is removed.

package bad

// Double has a nolint directive for a problem that is not there.
func Double(n int) int {
	return n * 2 //nolint:errcheck // nothing here returns an error
}
```
<!-- /generated:code-bad -->

<!-- generated:code-good -->
## Code: good/

### good/nolint.go

```go
// Rule: nolintlint (require-explanation, require-specific,
// allow-unused: false). Catalog a-nolint-reason.

// Package good carries only nolint directives that name a linter and a
// reason.
package good

import "os"

// Remove deletes a scratch file; a leftover file is harmless, so the
// error is dropped with the linter named and the reason stated.
func Remove(path string) {
	os.Remove(path) //nolint:errcheck // a leftover scratch file is harmless
}

// Unset returns the error instead of silencing it.
func Unset(key string) error {
	return os.Unsetenv(key)
}

// Double needs no directive.
func Double(n int) int {
	return n * 2
}
```
<!-- /generated:code-good -->

## Run notes

errcheck is enabled only so there is something to silence.

## Tried / didn't work

- The reason's quality is not checked: `//nolint:errcheck // x` passes.
  Whether the reason is a real one stays with review (catalog
  c-pbp-review).
- `//nolint:all // reason` is reported by `require-specific`, as wanted.
- `// nolint:errcheck // reason` (space after `//`) is still honoured by
  golangci-lint (errcheck stays quiet) and nolintlint reports it as
  "should be written without leading space", so the misspelt form
  cannot slip through either.
- `allow-unused: false` reports a directive only for a linter that is
  enabled and found nothing; a `//nolint:<linter>` for a linter that is
  not enabled is not judged.
