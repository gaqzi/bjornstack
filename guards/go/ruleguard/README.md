# ruleguard: error wrapping, error text and test times

Catalog build-order entry 15 (`guards/go/catalog.md`, list b): one
go/analysis analyzer, `errwrap`, built into the multichecker
(`guards/go/multichecker`) and runnable alone from `cmd/errwrap`.

It was ported from a gocritic ruleguard rules file: gocritic's
ruleguard cost about two minutes per edit on a real repository. The
analyzer keeps the old rules' behaviour: a format is judged by the
type checker's constant value and by the regexes on its source text.

## Rules enforced

| Rule | Enforces | Source |
|---|---|---|
| b-errorf-one-w | at most one `%w` per `fmt.Errorf` | `languages/go.md` err-wrap-verb, under "Go pitfalls"; `languages/go.md` scrub-collect, under "Validation" |
| b-errorf-w-position | `%w` at the end of the format, or first for a category sentinel | `languages/go.md` err-wrap-where, under "Errors" |
| b-errmsg-no-failed-to | no "failed to", "couldn't", "could not", "unable to" in `fmt.Errorf` or `errors.New` text | `languages/go.md` err-wrap-where, under "Errors" |
| b-err-text-compare | no `require.Equal`/`assert.Equal` against `err.Error()` | `languages/go.md` err-test-identity, under "Errors"; `strategies/failure-identity.md` (Failure Identity step 6) |
| b-test-time-utc | in `_test.go` files and `test/a`, `time.Date` takes `time.UTC`, and `time.Local` is not used | `languages/go.md` test-time, under "Time" |

Files:

- `errwrap/errwrap.go`: the analyzer, with its analysistest tests and
  `errwrap/testdata/`.
- `cmd/errwrap/`: the analyzer as a command.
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
  - b-errorf-one-w: more than one `%w` in a constant `fmt.Errorf` format.
  - b-errorf-w-position: a `%w` neither at the end nor at the start of a
    constant format.
  - b-errmsg-no-failed-to: "failed to", "couldn't", "could not" and
    "unable to" in a constant `fmt.Errorf` or `errors.New` text.
  - b-err-text-compare: `require.Equal` or `assert.Equal` with
    `err.Error()` as an argument.
  - b-test-time-utc: `time.Date` without `time.UTC`, and any
    `time.Local`, in test files and `test/a`.
- **Protocol keeps:**
  - b-errorf-one-w: formats that are not constants: variables,
    concatenations with a variable, `fmt.Sprintf`, calls; a format held in
    a named constant.
  - b-errorf-w-position: that a leading `%w` wraps a category sentinel;
    formats that are not constants.
  - b-errmsg-no-failed-to: that the text names the action, beyond the
    four phrases; formats that are not constants; quoting another
    system's text.
  - b-err-text-compare: `err.Error()` compared through a local, or with
    `EqualValues`, `Contains` or `strings.Contains`.
  - b-test-time-utc: `time.Unix` (which returns Local) and `t.In(loc)`.

## Command

Run from this directory:

```sh
go build -o errwrap ./cmd/errwrap
./errwrap ./bad/...
./errwrap ./good/...
```

The multichecker runs it too: `go vet -vettool=guards/go/bin/guards ./...`.

## Output on bad/ (go 1.27.5)

```
bad/settings.go:18:9: b-errorf-one-w: more than one %w in fmt.Errorf; wrap one cause, format the rest with %v (go.md err-wrap-verb)
bad/settings.go:25:9: b-errorf-w-position: %w goes at the end of the format, or first for a category sentinel (go.md err-wrap-where)
bad/settings.go:32:20: b-errmsg-no-failed-to: name the action that failed, without "failed to", "couldn't" or "unable to" (go.md err-wrap-where)
bad/settings.go:37:28: b-errmsg-no-failed-to: name the action that failed, without "failed to", "couldn't" or "unable to" (go.md err-wrap-where)
bad/settings_test.go:17:2: b-err-text-compare: compare which failure came back with require.ErrorIs or require.ErrorAs, not err.Error() (go.md err-test-identity)
bad/settings_test.go:26:47: b-test-time-utc: tests never use time.Local (go.md test-time)
bad/settings_test.go:27:48: b-test-time-utc: build test times with time.Date(..., time.UTC), not stockholm (go.md test-time)
exit=3
```

## Output on good/

```
exit=0
```

## False positives and negatives

- Constants: a format the type checker knows as a constant is checked:
  a literal, a named constant, or a concatenation of constants
  (`"a: %w"+" b: %w"`). The `%w` and "failed to" tests then read the
  source text of the whole expression, as the old rules did, so a named
  constant (`const f = "a %w b %w"`; `fmt.Errorf(f, a, b)`) is flagged
  by none of them: its text is `f`. Parentheses count as text:
  `("load: %w")` is flagged by b-errorf-w-position.
- False negative, all three `fmt.Errorf` rules: a format that is not a
  constant (a variable, `"could not "+msg+": %w"`, `fmt.Sprintf(...)`,
  any call) is not flagged; the testdata holds these cases.
- False positive, b-errorf-w-position: the exempt `%w` positions are
  read from the source text: it must start `"%w` or end `%w"` or
  `` %w` ``. A backtick format starting with `%w` (`` `%w: sentinel` ``)
  is therefore flagged.
- False positive, b-errmsg-no-failed-to: an error that quotes another
  system's text verbatim (`errors.New("upstream said: unable to
  connect")`) is flagged. The analyzer has no per-line suppression.
- False negative, b-err-text-compare: only `Equal` with `err.Error()`
  directly as an argument; `msg := err.Error()` then `require.Equal(t,
  want, msg)` passes, as do `EqualValues`, `Contains`, and
  `strings.Contains`. `require.EqualError` is a-no-equalerror's job
  (forbidigo), not this file's.
- False positive, b-test-time-utc: `time.Date(..., loc)` is flagged unless the last
  argument is written `time.UTC` or `time.Local`, even if `loc` holds
  `time.UTC`.
- False negative, b-test-time-utc: `time.Unix(...)` (which returns
  Local) and `t.In(loc)` are not checked. The `test/a` scope matches a
  package path ending in `/test/a` (checked with a scratch builder
  calling `time.Local`: flagged).
- Overlap: `time.Date(..., time.Local)` reports once, through the
  `time.Local` rule; the `time.Date` rule skips `time.Local` to avoid a
  double report.
