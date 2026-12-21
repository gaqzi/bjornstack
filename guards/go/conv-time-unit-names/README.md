# conv-time-unit-names

Kind: analyzer
Status: works
Summary: an integer named for a time names its unit

The guard that convention **v-time-unit-names** unlocks: rank 18 under
"Conventions that unlock guards" in `guards/go/catalog.md`
(branch `guards/catalog-conventions`), catalog row `c-time-external`.
Result: **works**, with no false positive on the standard library.
Mechanism: a go/analysis analyzer, as the catalog names, with
analysistest tests, a unit test of the name matching, and a
singlechecker, laid out as `guards/no-test-logic`.

## The convention

Extends `languages/go.md` time-external, which already names the unit
of an integer that stands for a duration (`IntervalMillis`): every
integer field or parameter named for a time ends in its unit.

```go
type retryIn struct {
	TimeoutMillis int   `json:"timeout_millis"`
	CreatedUnix   int64 `json:"created_unix"`
}
```

## Rule enforced

- `languages/go.md`, rule **time-external**, under `### Time`: hold an
  instant in a `time.Time` and a period in a `time.Duration`, never a
  bare integer whose unit the reader must guess.

## What it reports

A struct field or a function parameter (functions, methods, func
literals, func types, interface methods) whose type is an unnamed
integer type, or a pointer to one, and whose name's last word is
`Timeout`, `Interval`, `Delay`, `TTL`, `Age`, `At`, `Deadline` or
`Expiry`, in any case. The last word is the last camel-case word
(`CreatedAt` ends in `At`, `HTTPTimeout` in `Timeout`, `maxTTL` in
`TTL`), the part after the last underscore, or the whole of an
all-lower name. A name ending in a unit (`Nanos`, `Micros`, `Millis`,
`Seconds`, `Minutes`, `Hours`, `Days`, `Unix`) has no time word last,
so it passes. Named types (`time.Duration`, a project's `type Millis
int64`) carry their meaning in the type and pass; an alias of `int`
does not. Results and local variables are not checked.

## Protocol handoff

- **Convention:** End the name of every integer field or parameter
  that stands for a time in its unit (`Nanos`, `Micros`, `Millis`,
  `Seconds`, `Minutes`, `Hours`, `Days`, `Unix`), or give it a named
  type; prefer `time.Time` and `time.Duration` where the wire allows.

  ```go
  type retryIn struct {
  	TimeoutMillis int   `json:"timeout_millis"`
  	CreatedUnix   int64 `json:"created_unix"`
  }
  ```

- **Rule ids:**
  - c-time-external: `languages/go.md` time-external § Pattern mappings
    > Time; `strategies/utc-computation.md` utc-unless-one-zone-matters,
    convert-to-utc-on-entry, compute-in-its-zone,
    local-time-only-for-people § UTC Computation.
- **Guard covers:**
  - c-time-external: a struct field or function parameter of an
    unnamed integer type whose last word is `Timeout`, `Interval`,
    `Delay`, `TTL`, `Age`, `At`, `Deadline` or `Expiry`.
- **Protocol keeps:**
  - c-time-external: integers named for time outside the word list
    (`when`, `period`); floats, named integer types that name no unit,
    results and locals; a unit the list cannot name, by a named type or
    nolint; the whole local-time-with-zone half and the UTC strategy
    steps.

<!-- generated:run -->
## Run

Catalog rows: [c-time-external](../catalog.md#c-not-mechanically-checkable)

```sh
$ go test ./analyzer/...
$ go build -o bin/time-unit-names ./cmd/time-unit-names
$ bin/time-unit-names ./bad/...
$ bin/time-unit-names ./good/...
```
<!-- /generated:run -->

<!-- generated:output-bad -->
## Output on bad/

```
$ bin/time-unit-names ./bad/...
./bad/retry.go:8:2: integer field Timeout is named for a time (timeout) but not its unit: use time.Time or time.Duration, or end the name in Nanos, Micros, Millis, Seconds, Minutes, Hours, Days, Unix (c-time-external, languages/go.md time-external)
./bad/retry.go:9:2: integer field CreatedAt is named for a time (at) but not its unit: use time.Time or time.Duration, or end the name in Nanos, Micros, Millis, Seconds, Minutes, Hours, Days, Unix (c-time-external, languages/go.md time-external)
./bad/retry.go:10:2: integer field MaxAge is named for a time (age) but not its unit: use time.Time or time.Duration, or end the name in Nanos, Micros, Millis, Seconds, Minutes, Hours, Days, Unix (c-time-external, languages/go.md time-external)
./bad/retry.go:14:24: integer parameter delay is named for a time (delay) but not its unit: use time.Time or time.Duration, or end the name in Nanos, Micros, Millis, Seconds, Minutes, Hours, Days, Unix (c-time-external, languages/go.md time-external)
(exit status 3)
```
<!-- /generated:output-bad -->

<!-- generated:output-good -->
## Output on good/

```
$ go test ./analyzer/...
ok  	github.com/gaqzi/bjornstack/guards/go/conv-time-unit-names/analyzer
(exit status 0)
```

```
$ bin/time-unit-names ./good/...
(exit status 0)
```
<!-- /generated:output-good -->

<!-- generated:code-bad -->
## Code: bad/

### bad/retry.go

```go
// Breaks c-time-external (guards/go/catalog.md, v-time-unit-names):
// integers named for a time whose unit the reader must guess.
// Source: languages/go.md time-external.
package bad

// RetryIn is the wire form of a retry policy.
type RetryIn struct {
	Timeout   int   `json:"timeout"`
	CreatedAt int64 `json:"created_at"`
	MaxAge    int   `json:"max_age"`
}

// Schedule waits delay before the next try.
func Schedule(attempt, delay int) int {
	return attempt * delay
}
```
<!-- /generated:code-bad -->

<!-- generated:code-good -->
## Code: good/

### good/retry.go

```go
// Package good passes c-time-external (v-time-unit-names): a wire
// integer names its unit, and inside the program a period is a
// time.Duration. Source: languages/go.md time-external.
package good

import "time"

// RetryIn is the wire form of a retry policy.
type RetryIn struct {
	TimeoutMillis int   `json:"timeout_millis"`
	CreatedUnix   int64 `json:"created_unix"`
	MaxAgeSeconds int   `json:"max_age_seconds"`
}

// Policy is the retry policy the program computes with.
type Policy struct {
	Timeout   time.Duration
	CreatedAt time.Time
	MaxAge    time.Duration
}

// Scrub turns the wire form into the policy.
func Scrub(in RetryIn) Policy {
	return Policy{
		Timeout:   time.Duration(in.TimeoutMillis) * time.Millisecond,
		CreatedAt: time.Unix(in.CreatedUnix, 0).UTC(),
		MaxAge:    time.Duration(in.MaxAgeSeconds) * time.Second,
	}
}

// Schedule waits delay before the next try.
func Schedule(attempt int, delay time.Duration) time.Duration {
	return time.Duration(attempt) * delay
}
```
<!-- /generated:code-good -->

## Run notes

`go test ./analyzer/...` prints
`ok  	github.com/gaqzi/bjornstack/guards/go/conv-time-unit-names/analyzer`.

## Measured on the standard library

`time-unit-names -test=false std` (Go 1.27.5): 15 reports, and each
one, read by hand, is an integer standing for a time with its unit
left to the reader, so a true hit under the convention:

- `runtime`: 9 (`timeout int64` in nanoseconds in four
  `blockUntilEmpty*` functions; `delay int64` in `netpoll` and four
  timer callbacks);
- `net/http/cookie.go:39` `MaxAge int` (seconds);
- `crypto/tls`: `obfuscatedTicketAge uint32` (milliseconds) and
  `createdAt uint64` (its comment says "seconds since UNIX epoch");
- vendored `dnsmessage`: `TTL` and `MinTTL uint32` (seconds);
- `image/gif/writer.go:230` `delay int` (hundredths of a second, a unit
  the suffix list cannot name).

No false positive: the word list's short words (`At`, `Age`) did not
match an index or an unrelated word, because only the last camel-case
word counts (`format`, `Stage` are one word each).

## Known false positives and negatives

- False negative: names outside the word list, which the convention
  leaves as judgment. In the same run, `runtime/time.go:394`
  `newTimer(when, period int64, ...)` passes: `when` and `period` are
  times but not listed words.
- False negative: floats (`TimeoutSeconds float64` is right, but
  `Timeout float64` passes too), named integer types that do not name a
  unit (`type Count int` used for a delay), results and locals.
- False negative: a unit the list cannot name, such as gif's
  hundredths of a second, has no passing name; such a field takes
  nolint or a named type.
- False positive in principle: a field named `At` that is an index (a
  parser's `At int`) is reported; none occurred in the standard
  library.

## Tried / didn't work

- Matching the word list as a plain case-insensitive suffix would
  report `format`, `Stage` and `page` (`...at`, `...age`); matching
  the last camel-case word instead is pinned by
  `analyzer/timeword_test.go`.
