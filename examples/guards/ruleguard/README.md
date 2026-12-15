# ruleguard: error wrapping, error text and test times

Catalog build-order entry 15 (`docs/guards/go-catalog.md`, list b): one
ruleguard rules file, loaded by gocritic's `ruleguard` checker inside
golangci-lint v2.

## Rules enforced

| Rule | Enforces | Source |
|---|---|---|
| b-errorf-one-w | at most one `%w` per `fmt.Errorf` | `languages/go.md` err-wrap-verb, under "Go pitfalls"; `languages/go.md` scrub-collect, under "Validation" |
| b-errorf-w-position | `%w` at the end of the format, or first for a category sentinel | `languages/go.md` err-wrap-where, under "Errors" |
| b-errmsg-no-failed-to | no "failed to", "couldn't", "could not", "unable to" in `fmt.Errorf` or `errors.New` text | `languages/go.md` err-wrap-where, under "Errors" |
| b-err-text-compare | no `require.Equal`/`assert.Equal` against `err.Error()` | `languages/go.md` err-test-identity, under "Errors"; `strategies/failure-identity.md` (Failure Identity step 6) |
| b-test-time-utc | in `_test.go` files and `test/a`, `time.Date` takes `time.UTC`, and `time.Local` is not used | `languages/go.md` test-time, under "Time" |

Files:

- `rules/rules.go`: the rules, behind the `ruleguard` build tag so
  `go build ./...` and golangci-lint's type check skip it.
- `.golangci.yml`: v2 config enabling only gocritic with only the
  `ruleguard` check. `failOn: all` makes a broken rules file fail the
  run instead of being skipped with a warning.
- `bad/`: one violation per rule, each with a comment naming the rule
  and its catalog source.
- `good/`: the same code written the way the rules want.

## Protocol handoff

- **Rule ids:**
  - b-errorf-one-w: `languages/go.md` err-wrap-verb § Go pitfalls;
    scrub-collect § Pattern mappings > Validation.
  - b-errorf-w-position: `languages/go.md` err-wrap-where § Pattern
    mappings > Errors.
  - b-errmsg-no-failed-to: `languages/go.md` err-wrap-where § Pattern
    mappings > Errors.
  - b-err-text-compare: `languages/go.md` err-test-identity § Pattern
    mappings > Errors.
  - b-test-time-utc: `languages/go.md` test-time § Go pitfalls.
- **Guard covers:**
  - b-errorf-one-w: more than one `%w` in a `fmt.Errorf` format literal.
  - b-errorf-w-position: a `%w` neither at the end nor at the start of a
    format literal.
  - b-errmsg-no-failed-to: "failed to", "couldn't", "could not" and
    "unable to" in a `fmt.Errorf` or `errors.New` literal.
  - b-err-text-compare: `require.Equal` or `assert.Equal` with
    `err.Error()` as an argument.
  - b-test-time-utc: `time.Date` without `time.UTC`, and any
    `time.Local`, in test files and `test/a`.
- **Protocol keeps:**
  - b-errorf-one-w: formats held in a constant, concatenated or built
    with `fmt.Sprintf`.
  - b-errorf-w-position: that a leading `%w` wraps a category sentinel;
    formats not written as a literal at the call.
  - b-errmsg-no-failed-to: that the text names the action, beyond the
    four phrases; formats not written as a literal; quoting another
    system's text, by nolint.
  - b-err-text-compare: `err.Error()` compared through a local, or with
    `EqualValues`, `Contains` or `strings.Contains`.
  - b-test-time-utc: `time.Unix` (which returns Local) and `t.In(loc)`.

## Command

Run from this directory:

```sh
golangci-lint run ./bad/...
golangci-lint run ./good/...
```

## Output on bad/ (golangci-lint 2.16.0, go 1.27.5)

```
bad/settings.go:18:9: ruleguard: b-errorf-one-w: more than one %w in fmt.Errorf; wrap one cause, format the rest with %v (go.md err-wrap-verb) (gocritic)
	return fmt.Errorf("load settings %w and %w", errOpen, errStat)
	       ^
bad/settings.go:25:9: ruleguard: b-errorf-w-position: %w goes at the end of the format, or first for a category sentinel (go.md err-wrap-where) (gocritic)
	return fmt.Errorf("load settings: %w, for %s", err, path)
	       ^
bad/settings.go:32:20: ruleguard: b-errmsg-no-failed-to: name the action that failed, without "failed to", "couldn't" or "unable to" (go.md err-wrap-where) (gocritic)
	return fmt.Errorf("failed to load settings for %s: %w", path, err)
	                  ^
bad/settings.go:37:28: ruleguard: b-errmsg-no-failed-to: name the action that failed, without "failed to", "couldn't" or "unable to" (go.md err-wrap-where) (gocritic)
var ErrUnable = errors.New("unable to reach the store")
                           ^
bad/settings_test.go:17:2: ruleguard: b-err-text-compare: compare which failure came back with require.ErrorIs or require.ErrorAs, not err.Error() (go.md err-test-identity) (gocritic)
	require.Equal(t, "bad header: empty", err.Error())
	^
bad/settings_test.go:26:47: ruleguard: b-test-time-utc: tests never use time.Local (go.md test-time) (gocritic)
	local := time.Date(2026, 12, 15, 9, 0, 0, 0, time.Local)
	                                             ^
bad/settings_test.go:27:48: ruleguard: b-test-time-utc: build test times with time.Date(..., time.UTC), not stockholm (go.md test-time) (gocritic)
	inZone := time.Date(2026, 12, 15, 9, 0, 0, 0, stockholm)
	                                              ^
7 issues:
* gocritic: 7
exit=1
```

## Output on good/

```
0 issues.
exit=0
```

## False positives and negatives

- False negative, all three `fmt.Errorf` rules: the format must be a
  string literal at the call. A named constant (`const f = "a %w b %w"`;
  `fmt.Errorf(f, a, b)`) or a concatenation (`"could not "+msg+": %w"`)
  is not flagged: `Text` is the source text at the call, and the DSL's
  `Value` gives only `Int()` for a constant (dsl v0.3.23 `dsl.go:206`).
  Both cases were run against these rules and gave no report.
- False negative, b-errorf-w-position: a raw-string format spanning
  lines is matched on its source text, so the end check works, but a
  format built with `fmt.Sprintf` first is not seen at all.
- False positive, b-errmsg-no-failed-to: an error that quotes another
  system's text verbatim (`errors.New("upstream said: unable to
  connect")`) is flagged; that takes `//nolint:gocritic // <why>`.
  The nolint is per linter, not per rule: ruleguard rules all report
  as `gocritic`, so a nolint silences every ruleguard rule on the line.
- False negative, b-err-text-compare: only `Equal` with `err.Error()`
  directly as an argument; `msg := err.Error()` then `require.Equal(t,
  want, msg)` passes, as do `EqualValues`, `Contains`, and
  `strings.Contains`. `require.EqualError` is a-no-equalerror's job
  (forbidigo), not this file's.
- False positive, b-test-time-utc: `time.Date(..., loc)` where `loc`
  is a variable that holds `time.UTC` is flagged, since the rule
  matches the source text `time.UTC`.
- False negative, b-test-time-utc: `time.Unix(...)` (which returns
  Local) and `t.In(loc)` are not checked. The `test/a` scope matches a
  package path ending in `/test/a` (checked with a scratch builder
  calling `time.Local`: flagged).
- Overlap: `time.Date(..., time.Local)` reports once, through the
  `time.Local` rule; the `time.Date` rule skips `time.Local` to avoid a
  double report.

## Tried / didn't work

- Reading a named constant's value: the DSL has no string value
  accessor (`ExprValue` has only `Int()`), and a `Filter` callback gets
  the type, not the value. Catching constants needs a go/analysis
  analyzer reading `types.Info.Types[expr].Value`.
- Per-rule nolint ids: not possible through gocritic; every rule
  reports as `gocritic` with the rule's message, so the rule id is put
  at the start of each message instead.
- Leaving `github.com/quasilyte/go-ruleguard/dsl` out of `go.mod`:
  golangci-lint does not bring its own copy. With the requirement
  removed, the run fails with `ruleguard init error: typechecker error:
  rules/rules.go:8:8: could not import
  github.com/quasilyte/go-ruleguard/dsl`, and `failOn: all` turns that
  into a run error rather than a silent skip. The module requires the
  DSL even though no built file imports it.
