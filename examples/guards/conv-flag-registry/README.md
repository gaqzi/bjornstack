# conv-flag-registry

The guard that convention **v-flag-registry** unlocks: a CI script
over the module that fails a rollout flag no test runs off and on, and
a flag with no expiry or a past one. Convention rank 20 in "Conventions
that unlock guards", `docs/guards/go-catalog.md`; it unlocks row
`c-flag-test` and gives `b-flag-expiry` the registration shape it was
waiting for.

## The convention

Rollout flags are constants in one package, read only through it, each
with its expiry, and each tested off and on through one helper:

```go
//bs:flag expires=2027-03-01
const VATIncluded Flag = "vat-included"

if flags.On(ctx, flags.VATIncluded) { ... }

flagtest.OffOn(t, flags.VATIncluded, flagtest.Case[int64]{
	Act: total(10000, 0), Off: is(10000), On: is(12500),
})
```

`flags/registry.go` (`Flag`, `With`, `On`) and `flagtest/flagtest.go`
(`Case`, `OffOn`) in `good/` are the package and helper a project
writes once. `Case` keeps the off and on assertions apart, so the test
body needs no `if` (b-no-test-logic).

## Rules enforced

- `languages/go.md`, rule **flag-test**, under "Flags": a helper runs
  one test body with the flag off and on, each with its own assertions.
- `languages/go.md`, rule **proto-flag-expiry**, under "For the
  protocols": a rollout flag carries a dated expiry marker that tooling
  can find and escalate when the date passes.
- Both serve `strategies/flag-your-changes.md`.

## What it reports

`check.sh [dir]` reads every non-test `.go` file under a directory
named `flags`. A flag constant is a line `Name Flag =` or `const Name
Flag =`. For each one:

- b-flag-expiry: no `//bs:flag expires=YYYY-MM-DD` on the line above
  fails, and so does a date before today (`TODAY=YYYY-MM-DD` overrides
  today).
- c-flag-test: no `_test.go` file under `dir` holding
  `flagtest.OffOn(<t>, flags.Name,` (or `OffOn[T](`) fails.

Exit 0 when clean, 1 when a flag is reported, 2 when `dir` is missing
or holds no `flags` package.

## Protocol handoff

- **Convention:** Declare each rollout flag as a constant of type
  `Flag` in the one `flags` package, with `//bs:flag expires=YYYY-MM-DD`
  on the line above, and read it only through that package. Test every
  flag off and on through `flagtest.OffOn`, with its own assertions per
  run.

  ```go
  //bs:flag expires=2027-03-01
  const VATIncluded Flag = "vat-included"

  flagtest.OffOn(t, flags.VATIncluded, flagtest.Case[int64]{
  	Act: total(10000, 0), Off: is(10000), On: is(12500),
  })
  ```

- **Rule ids:**
  - c-flag-test: `languages/go.md` flag-test § Pattern mappings >
    Flags; `strategies/flag-your-changes.md` wire-behind-flag-off §
    Flag Your Changes.
  - b-flag-expiry: `languages/go.md` proto-flag-expiry § For the
    protocols; `strategies/flag-your-changes.md` name-and-classify-flag,
    remove-rollout-flags § Flag Your Changes.
- **Guard covers:**
  - c-flag-test: a flag constant in `flags` that no test under the
    directory passes to `flagtest.OffOn`.
  - b-flag-expiry: a flag constant with no expiry marker on the line
    above, or a malformed one, and a marker past its date.
- **Protocol keeps:**
  - c-flag-test: what each run asserts; reading flags only through the
    package (a flag read by its string or a flag service called
    directly passes).
  - b-flag-expiry: removing the flag, or moving the date with a reason,
    once CI escalates.

## Commands

Run from this directory:

```sh
TODAY=2026-12-15 sh check.sh bad
TODAY=2026-12-15 sh check.sh good
go test -count=1 ./...
```

Output on `bad/` (verbatim, exit 1):

```
bad/flags/flags.go:16: flag FreeShipping is never passed to flagtest.OffOn in a test (c-flag-test)
bad/flags/flags.go:19: flag NewBanner has no //bs:flag expires=YYYY-MM-DD marker on the line above (b-flag-expiry)
bad/flags/flags.go:19: flag NewBanner is never passed to flagtest.OffOn in a test (c-flag-test)
bad/flags/flags.go:25: flag OldRounding expired on 2026-06-01: remove the flag or move the date with a reason (b-flag-expiry)
bad/flags/flags.go:25: flag OldRounding is never passed to flagtest.OffOn in a test (c-flag-test)
```

Output on `good/`: nothing, exit 0 (also with no `TODAY`, run on
2026-12-15). With `TODAY=2027-04-01` it prints
`good/flags/flags.go:6: flag VATIncluded expired on 2027-03-01: remove
the flag or move the date with a reason (b-flag-expiry)`, exit 1, so
the date check escalates as the clock moves.

`go test -count=1 ./...` passes both `checkout` packages: in `good/`
each flag's off and on runs assert their own totals; in `bad/`
`FreeShipping` is tested by hand with the flag on only, which passes
`go test` and is what the script catches.

## False positives and negatives

- False negative: the script does not check "read only through it". A
  flag read through a string (`flags.On(ctx, "free-shipping")`) or a
  flag service called directly passes. A `forbidigo` or `depguard` rule
  on the flag client outside `flags` would cover that; not built here.
- False negative: a test that passes the flag to `OffOn` with
  assertions that prove nothing passes; what each run asserts stays
  judgment.
- False negative: `OffOn` in a test outside `dir`, or a call split over
  lines with the flag on the next line, is not found (a false positive
  for that flag, which is reported untested).
- False positive: any constant of a type named `Flag` under a `flags`
  directory is read as a rollout flag, a command-line flag type
  included.
- A malformed marker (`expires=2027-3-1`) counts as no marker.

## Cost and conflict

Cost: medium; one flags package and one test helper per project, and a
project on a flag service wraps its client in `flags`. Conflict: none.

## Tried / didn't work

- The first version used an awk variable named `exp`, which is awk's
  built-in exponent function: awk failed with a syntax error, and the
  script still exited 0 on `bad/` because the loop read no flags. The
  variable is now `expiry`, a failing awk exits 2, and a directory with
  no `flags` package exits 2 instead of passing.
