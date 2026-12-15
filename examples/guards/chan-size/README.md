# chan-size

A go/analysis analyzer that reports a buffered channel whose size is
neither 0 nor 1 and carries no comment. Catalog row `b-chan-size`,
build order 16, in `docs/guards/go-catalog.md`.

## Rule enforced

`languages/go.md`, rule **chan-size**, under "Go style": a channel is
unbuffered or has a buffer of one; any other size carries a comment
saying how the size was chosen, what keeps the channel from filling
under load, and what its writers do when it is full. It serves
`tenets/fail-early-and-loud.md`: a large buffer hides backpressure
until load makes it stall far from its cause.

## What it reports

Every `make(C, n)` where `C`'s underlying type is a channel and `n` is
not the constant 0 or 1 (a named constant, an expression or a variable
counts as "not 0 or 1"), unless a comment ends on the line above the
call or sits on the call's first or last line. It runs on test files
too.

## Protocol handoff

- **Rule ids:**
  - b-chan-size: `languages/go.md` chan-size § Go style.
- **Guard covers:**
  - b-chan-size: every `make` of a channel whose size is not the
    constant 0 or 1 and has no comment above it or on its line, test
    files included.
- **Protocol keeps:**
  - b-chan-size: what the comment says (how the size was chosen, what
    keeps the channel from filling, what writers do when it is full),
    since any comment passes, even one about something else; sizes
    passed through a helper that wraps `make`, or `reflect.MakeChan`.

## Commands

```sh
go test ./analyzer/...
go run ./cmd/chan-size ./bad/...
go run ./cmd/chan-size ./good/...
```

Output on `bad/` (verbatim; exit code 1 from `go run`, the analyzer
exits 3):

```
/home/ba/workspace/bjornstack/.claude/worktrees/agent-ac354aefa6cb61250/examples/guards/chan-size/bad/pool.go:19:12: channel buffer is not 0 or 1: add a comment on how the size was chosen and what writers do when it is full (chan-size)
/home/ba/workspace/bjornstack/.claude/worktrees/agent-ac354aefa6cb61250/examples/guards/chan-size/bad/pool.go:20:12: channel buffer is not 0 or 1: add a comment on how the size was chosen and what writers do when it is full (chan-size)
exit status 3
```

Output on `good/`: nothing, exit code 0.

`go test ./analyzer/...` prints `ok  	example.com/guards/chan-size/analyzer`.

On the standard library (`go build -o chansize ./cmd/chan-size &&
./chansize -test=false std`) it reports 6 calls, among them
`net/http/transport.go:1792` (`errc := make(chan error, 2)`, one slot
per sending goroutine) and two `make(chan ..., 8)` in the bundled
http2 server; a grep for `make(chan T, <not 0 or 1>)` over the
non-test sources of `$GOROOT/src` finds 22, so most of the standard
library's large buffers already carry a comment.

## Known false positives and negatives

- False negative: any comment counts. The analyzer cannot tell whether
  the comment says how the size was chosen and what writers do when the
  channel is full; `// TODO` passes. That half stays with review.
- False negative: a comment on the line above that is about something
  else silences the report. A blank line between the comment and the
  call breaks the link, so a comment two lines up does not count.
- False negative: a comment whose text starts with `want ` is ignored,
  so `// want room for bursts` does not count as a size comment and
  the call is still reported (see Tried / didn't work).
- False positive under the rule's intent but true under its text:
  `make(chan error, 2)` for exactly two senders is reported; the rule
  asks for a one-line comment there too.
- Not seen: a channel built by reflection (`reflect.MakeChan`) or a
  size computed in a helper that wraps `make`.

## Plugging into golangci-lint (module plugin system)

Same as the trial recorded on branch `guards/no-test-logic`
(`examples/guards/no-test-logic/README.md`), which built a custom
golangci-lint v2.16.0 with `golangci-lint custom` and ran it. For this
analyzer: add `plugin/plugin.go` to this module calling
`register.Plugin("chansize", New)` with `BuildAnalyzers` returning
`analyzer.Analyzer` and `GetLoadMode` returning
`register.LoadModeTypesInfo`; list
`example.com/guards/chan-size/plugin` in `.custom-gcl.yml`; enable
`chansize` under `linters.settings.custom` with `type: module`. Not run
for this analyzer.

## Tried / didn't work

- First version accepted any comment on the call's line, as the
  catalog row says. Every `// want` expectation in the analysistest
  testdata then sat on the very line it expected a report for and
  silenced it: all six expected reports went missing. The analyzer now
  skips comments that start with `want `; the cost is the false
  negative listed above. Requiring the comment above the call only
  would also have fixed the test, but would report the trailing
  comments the catalog row accepts.
- The analyzer's `Name` is `chansize`: go/analysis needs a Go
  identifier, so `chan-size` is not allowed.
