# builders-a: test/a builder shape and static ids

Catalog build-order entry 22 (`docs/guards/go-catalog.md`, list b,
b-builders-a and b-builders-static-ids): a go/analysis analyzer scoped
to packages whose path ends in `/test/a`, plus a forbidigo rule scoped
to `test/a/` by path.

## Rules enforced

| Rule | Enforces | Source |
|---|---|---|
| b-builders-a | in `test/a`, `Build()` takes no parameters (no `*testing.T`) and returns one value, not a pointer; no method has a doc comment | `languages/go.md` builders-a, under "Test data builders" |
| b-builders-static-ids | in `test/a`, no `uuid.New`, `uuid.NewV4`, `uuid.NewV7` (the standard library's `uuid`, go ≥1.27) | `languages/go.md` builders-ids, under "Test data builders"; `strategies/isolated-test-execution.md` realistic-deterministic-defaults |

Files:

- `builders/builders.go`: the analyzer; `cmd/builders/main.go` runs it
  through `singlechecker`.
- `.golangci.yml`: v2, forbidigo with `analyze-types: true` and a
  `pkg: '^uuid$'` filter, excluded everywhere except `(^|/)test/a/` by a
  `path-except` exclusion rule.
- `check.sh`: runs the analyzer, then `golangci-lint run`; exits 1 if
  either reports.
- `bad/test/a/review.go`: a random `uuid.NewV7()` default, doc comments
  on `WithStars` and `Build`, and `Build(t *testing.T) *review.Review`.
- `good/test/a/review.go`: `uuid.MustParse` default, no method docs,
  `Build() review.Review`. `good/review/review_test.go` calls
  `uuid.NewV7()` outside `test/a` as a test's scope identity, which
  builders-ids allows and the path scope leaves alone.

## Protocol handoff

- **Rule ids:**
  - b-builders-a: `languages/go.md` builders-a § Pattern mappings >
    Test data builders.
  - b-builders-static-ids: `languages/go.md` builders-ids § Pattern
    mappings > Test data builders;
    `strategies/isolated-test-execution.md`
    realistic-deterministic-defaults § Isolated Test Execution.
- **Guard covers:**
  - b-builders-a: in a package whose path ends in `/test/a`, a `Build`
    method with parameters or a pointer (or more than one) result, and
    any method with a doc comment.
  - b-builders-static-ids: `uuid.New`, `uuid.NewV4` and `uuid.NewV7`
    of the standard library's `uuid` in `test/a/` files.
- **Protocol keeps:**
  - b-builders-a: builders outside a `test/a` path; the parts of
    builders-a not checked (one file per type, `With*` per field,
    `Modify`, delegating to other builders, panics for unwritten
    states); a `Build` or documented method on a non-builder type in
    `test/a`, such as a shared double (C7), by nolint. C2: revive
    `exported` reports the doc comments this rule forbids until it is
    excluded for `test/a/`.
  - b-builders-static-ids: random ids from a helper in another package
    or `crypto/rand`; `github.com/google/uuid` and
    `github.com/gofrs/uuid`, which need their own forbid entries.

## Command

Run from this directory:

```sh
sh check.sh ./bad/...
sh check.sh ./good/...
```

## Output on bad/ (go 1.27.5, golang.org/x/tools v0.54.0, golangci-lint 2.16.0)

```
== builders analyzer (b-builders-a)
/home/ba/workspace/bjornstack/.claude/worktrees/agent-af444d917743b80cb/examples/guards/builders-a/bad/test/a/review.go:26:1: b-builders-a: builder method WithStars has a doc comment; test/a methods carry none (go.md builders-a)
/home/ba/workspace/bjornstack/.claude/worktrees/agent-af444d917743b80cb/examples/guards/builders-a/bad/test/a/review.go:32:1: b-builders-a: builder method Build has a doc comment; test/a methods carry none (go.md builders-a)
/home/ba/workspace/bjornstack/.claude/worktrees/agent-af444d917743b80cb/examples/guards/builders-a/bad/test/a/review.go:34:30: b-builders-a: Build takes parameters; it takes no *testing.T or anything else (go.md builders-a)
/home/ba/workspace/bjornstack/.claude/worktrees/agent-af444d917743b80cb/examples/guards/builders-a/bad/test/a/review.go:34:45: b-builders-a: Build returns a pointer; return a value so each build is independent (go.md builders-a)
exit status 3
== golangci-lint forbidigo (b-builders-static-ids)
bad/test/a/review.go:20:14: use of `uuid.NewV7` forbidden because "b-builders-static-ids: a builder sets a static UUID with uuid.MustParse, never a random one (go.md builders-ids)" (forbidigo)
		ID:        uuid.NewV7(), // b-builders-static-ids: a random default id
		           ^
1 issues:
* forbidigo: 1
exit=1
```

`exit status 3` is `singlechecker` reporting findings.

## Output on good/

```
== builders analyzer (b-builders-a)
== golangci-lint forbidigo (b-builders-static-ids)
0 issues.
exit=0
```

## False positives and negatives

- The path scope matters: with the `exclusions` block removed,
  forbidigo also reports `good/review/review_test.go:15:11` (the scope
  identity in a test), which builders-ids allows. Checked by running
  without the block.
- False negative: a random id from a helper (`a.newID()` calling
  `uuid.NewV7()` in another package, or `crypto/rand` bytes) is not
  seen. `github.com/google/uuid` and `github.com/gofrs/uuid` need a
  second forbid entry with their package path (not added or run here;
  a-new-stdlib's depguard keeps new code off them).
- False negative: a builder outside a `test/a` package path (a
  `testutil` package of builders) is not checked by either rule.
- False positive: a `Build` method on a non-builder helper type in
  `test/a` (a `Build` that compiles a fixture and needs `t`) is
  flagged; the analyzer cannot tell builders from other types.
- Conflict to settle per project: revive's `exported` rule
  (a-doc-exported) wants a doc comment on every exported method, and
  builders-a forbids them in `test/a`. A project enabling both
  excludes revive's `exported` for `test/a/` paths.
- Not checked: one file per type, `With*` per field, `Modify`, a
  builder using another object's builder, panics for unwritten states.

## Tried / didn't work

- `path-except: '/test/a/'` first: it matched `bad/test/a/review.go`
  here but missed a `test/a/` at the module root, since golangci-lint
  matches against the path relative to the module root, which has no
  leading slash there. Checked on a scratch module with
  `test/a/a.go` calling `uuid.New()`: `0 issues` with `'/test/a/'`,
  one forbidigo report with `'(^|/)test/a/'`.
