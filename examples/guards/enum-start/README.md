# enum-start

A go/analysis analyzer that reports an `iota` enum of a named integer
type whose first member is zero. Catalog row `b-enum-start`, build
order 29, in `docs/guards/go-catalog.md`.

## Rule enforced

`languages/go.md`, rule **enum-start**, under "Go style": an `iota`
enum starts at one, `Add Operation = iota + 1`, so an unset value is
not a valid member and is caught (`tenets/fail-early-and-loud.md`).
Start at zero only where the zero value is the right default.

## What it reports

A `const` declaration whose first spec has the single value `iota`
(parentheses allowed) and whose first name is a constant of a named
type with an integer underlying type. Not reported: `iota + 1`,
`1 << iota`, a first name `_` (the skip-zero idiom), untyped
constants, and named non-integer types.

## Protocol handoff

- **Rule ids:**
  - b-enum-start: `languages/go.md` enum-start § Go style.
- **Guard covers:**
  - b-enum-start: a const block of a named integer type whose first
    member is a bare `iota`.
- **Protocol keeps:**
  - b-enum-start: whether zero is the right default, or a zero member
    that names the unset state (`Invalid`, `Unknown`), each taken by
    `//nolint:enumstart // <why>`; enums offset another way
    (`iota + 2`, `iota * 10`).

## Commands

```sh
go test ./analyzer/...
go run ./cmd/enum-start ./bad/...
go run ./cmd/enum-start ./good/...
```

Output on `bad/` (verbatim; exit code 1 from `go run`, the analyzer
exits 3):

```
/home/ba/workspace/bjornstack/.claude/worktrees/agent-a483e042216e36fd9/examples/guards/enum-start/bad/order.go:14:2: enum Status starts at zero, so an unset Status reads as Pending: start at iota + 1, or add //nolint:enumstart // <why zero is the right default> (enum-start)
exit status 3
```

Output on `good/`: nothing, exit code 0.

`go test ./analyzer/...` prints `ok  	example.com/guards/enum-start/analyzer`.

## What the flagged code does

`bad/` and `good/` differ only in `iota` versus `iota + 1`. The same
test, an order built without a status must fail `Validate`, fails on
`bad/` (`go test ./bad/`):

```
--- FAIL: TestOrder_Validate (0.00s)
    order_test.go:14: 
        	Error Trace:	.../bad/order_test.go:14
        	Error:      	An error is expected but got nil.
```

(path shortened) and passes on `good/`.

## Known false positives and negatives

- False positive, the largest class: a zero member that names the
  unset state, `Invalid Kind = iota` as in `reflect`. The rule's intent
  (an unset value is caught) holds there, but the text asks for
  `iota + 1`. On the standard library (`go build -o enumstart
  ./cmd/enum-start && ./enumstart -test=false std`) the analyzer
  reports 124 enums; in 49 the first member's name contains `Invalid`,
  `Unknown`, `None`, `Zero`, `Nil`, `Undef`, `Unset`, `No`, `Illegal`
  or `Bad`. Such enums take `//nolint:enumstart // <why>` once plugged
  into golangci-lint; the standalone command has no escape hatch.
- False positive: an enum whose zero is the right default, which the
  rule allows; the analyzer cannot tell, so it needs the same nolint.
- False negative: an enum whose iota is offset another way
  (`iota + 2`, `iota - 1`) or starts at zero through an expression
  (`0 << iota`, `iota * 10`) is not judged.

## Plugging into golangci-lint (module plugin system)

Same as the trial recorded on branch `guards/no-test-logic`
(`examples/guards/no-test-logic/README.md`): add `plugin/plugin.go`
calling `register.Plugin("enumstart", New)`, list the module in
`.custom-gcl.yml`, enable `enumstart` under `linters.settings.custom`.
Not run for this analyzer.

## Tried / didn't work

- Skipping first members named like a sentinel (`Invalid`, `Unknown`,
  `None`) would cut the standard library's reports by about 40%, but
  turns the name into the escape hatch with no reason written down;
  not done, so the nolint reason carries the "why zero" the rule asks
  for. Not decided by the owner.
