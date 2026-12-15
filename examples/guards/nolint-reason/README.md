# nolint-reason

nolintlint makes every `//nolint` escape hatch name the linter it
silences and the reason, and removes directives that silence nothing
(catalog build order 2, row a-nolint-reason in
`docs/guards/go-catalog.md`).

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

## Run

From this directory:

```sh
golangci-lint run ./bad/...
golangci-lint run ./good/...
```

errcheck is enabled only so there is something to silence.

## Output on bad/

```text
$ golangci-lint run ./bad/...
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

## Output on good/

```text
$ golangci-lint run ./good/...
0 issues.
(exit status 0)
```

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
