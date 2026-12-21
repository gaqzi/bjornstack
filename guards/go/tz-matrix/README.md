# tz-matrix: run the tests east and west of UTC

Kind: script
Status: works
Summary: tests pass with `TZ` set to UTC, east of UTC and west of it

Catalog build-order entry 14 (`guards/go/catalog.md`, list b,
b-tz-matrix): a CI step that runs `go test` with the machine's zone set
to UTC, to `Pacific/Auckland` (UTC+12/+13) and to
`America/Los_Angeles` (UTC-8/-7).

CI only: tz-matrix cannot use the test cache (Go's test cache ignores
`TZ`), so it runs with `-count=1` and is not part of `bs-guards-go check`.

## Rule enforced

- `strategies/utc-computation.md` (UTC Computation), step 6
  run-tests-in-other-zones: run the tests of every path that reads the
  clock and turns it into a date with the machine's zone east of UTC
  and again west of it.
- Same file, step 5 test-east-and-west: each test's moment falls on
  different dates in the two zones.
- `languages/go.md` test-time, under "Time".

Files:

- `check.sh`: POSIX sh; runs `go test -count=1` once per zone with
  `TZ` set, and exits 1 naming each zone that failed.
- `bad/`: `DayKey` formats `time.Unix(...)`, which is in the machine's
  zone, without converting to UTC. Its two tests pass under `TZ=UTC`:
  23:30 UTC is already the next day in Auckland, 00:30 UTC is still the
  day before in Los Angeles.
- `good/`: the same function with `.UTC()` before formatting, and the
  same tests.

## Protocol handoff

- **Rule ids:**
  - b-tz-matrix: `strategies/utc-computation.md`
    run-tests-in-other-zones and test-east-and-west § UTC Computation;
    `languages/go.md` test-time § Go pitfalls.
- **Guard covers:**
  - b-tz-matrix: running the whole suite with `TZ` set to UTC,
    `Pacific/Auckland` and `America/Los_Angeles`, failing on any zone
    where a test fails.
- **Protocol keeps:**
  - b-tz-matrix: choosing each test's moment so it falls on different
    dates in the two zones (test-east-and-west), as the matrix catches
    only what the tests put across midnight; code paths no test runs;
    which packages to run when the matrix is scoped.

<!-- generated:run -->
## Run

Catalog rows: [b-tz-matrix](../catalog.md#b-implementable-ourselves)

```sh
$ sh check.sh ./bad/...
$ sh check.sh ./good/...
```
<!-- /generated:run -->

<!-- generated:output-bad -->
## Output on bad/

```
$ sh check.sh ./bad/...
== TZ=UTC
ok  	github.com/gaqzi/bjornstack/guards/go/tz-matrix/bad
== TZ=Pacific/Auckland
--- FAIL: TestDayKey_LateEveningUTC
    daykey_test.go:19: 
        	Error Trace:	./bad/daykey_test.go:19
        	Error:      	Not equal: 
        	            	expected: "2026-12-15"
        	            	actual  : "2026-12-16"
        	            	
        	            	Diff:
        	            	--- Expected
        	            	+++ Actual
        	            	@@ -1 +1 @@
        	            	-2026-12-15
        	            	+2026-12-16
        	Test:       	TestDayKey_LateEveningUTC
FAIL
FAIL	github.com/gaqzi/bjornstack/guards/go/tz-matrix/bad
FAIL
== TZ=America/Los_Angeles
--- FAIL: TestDayKey_EarlyMorningUTC
    daykey_test.go:29: 
        	Error Trace:	./bad/daykey_test.go:29
        	Error:      	Not equal: 
        	            	expected: "2026-12-16"
        	            	actual  : "2026-12-15"
        	            	
        	            	Diff:
        	            	--- Expected
        	            	+++ Actual
        	            	@@ -1 +1 @@
        	            	-2026-12-16
        	            	+2026-12-15
        	Test:       	TestDayKey_EarlyMorningUTC
FAIL
FAIL	github.com/gaqzi/bjornstack/guards/go/tz-matrix/bad
FAIL
b-tz-matrix: tests fail with TZ set to: Pacific/Auckland America/Los_Angeles (strategies/utc-computation.md run-tests-in-other-zones)
(exit status 1)
```
<!-- /generated:output-bad -->

<!-- generated:output-good -->
## Output on good/

```
$ sh check.sh ./good/...
== TZ=UTC
ok  	github.com/gaqzi/bjornstack/guards/go/tz-matrix/good
== TZ=Pacific/Auckland
ok  	github.com/gaqzi/bjornstack/guards/go/tz-matrix/good
== TZ=America/Los_Angeles
ok  	github.com/gaqzi/bjornstack/guards/go/tz-matrix/good
b-tz-matrix: tests pass in every zone: UTC Pacific/Auckland America/Los_Angeles
(exit status 0)
```
<!-- /generated:output-good -->

<!-- generated:code-bad -->
## Code: bad/

### bad/daykey.go

```go
// Package bad turns a stored Unix timestamp into a day key in the
// machine's zone. Its tests pass under TZ=UTC and fail east and west of
// UTC, which check.sh catches (b-tz-matrix, guards/go/catalog.md;
// strategies/utc-computation.md run-tests-in-other-zones).
package bad

import "time"

// DayKey returns the day a Unix timestamp falls on, as YYYY-MM-DD.
// time.Unix returns the time in the machine's zone, and nothing converts
// it to UTC before formatting.
func DayKey(unix int64) string {
	return time.Unix(unix, 0).Format(time.DateOnly)
}
```

### bad/daykey_test.go

```go
package bad_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/guards/go/tz-matrix/bad"
)

// b-tz-matrix: 23:30 UTC is already the next day east of UTC
// (Pacific/Auckland), so this passes only when the machine runs in UTC.
func TestDayKey_LateEveningUTC(t *testing.T) {
	moment := time.Date(2026, 12, 15, 23, 30, 0, 0, time.UTC).Unix()

	got := bad.DayKey(moment)

	require.Equal(t, "2026-12-15", got)
}

// b-tz-matrix: 00:30 UTC is still the day before west of UTC
// (America/Los_Angeles), so this passes only when the machine runs in UTC.
func TestDayKey_EarlyMorningUTC(t *testing.T) {
	moment := time.Date(2026, 12, 16, 0, 30, 0, 0, time.UTC).Unix()

	got := bad.DayKey(moment)

	require.Equal(t, "2026-12-16", got)
}
```
<!-- /generated:code-bad -->

<!-- generated:code-good -->
## Code: good/

### good/daykey.go

```go
// Package good turns a stored Unix timestamp into a UTC day key. Its
// tests pass under every machine zone check.sh sets.
package good

import "time"

// DayKey returns the day a Unix timestamp falls on, as YYYY-MM-DD.
// The time is converted to UTC before formatting, so the machine's zone
// does not leak into the key.
func DayKey(unix int64) string {
	return time.Unix(unix, 0).UTC().Format(time.DateOnly)
}
```

### good/daykey_test.go

```go
package good_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/guards/go/tz-matrix/good"
)

func TestDayKey_LateEveningUTC(t *testing.T) {
	moment := time.Date(2026, 12, 15, 23, 30, 0, 0, time.UTC).Unix()

	got := good.DayKey(moment)

	require.Equal(t, "2026-12-15", got)
}

func TestDayKey_EarlyMorningUTC(t *testing.T) {
	moment := time.Date(2026, 12, 16, 0, 30, 0, 0, time.UTC).Unix()

	got := good.DayKey(moment)

	require.Equal(t, "2026-12-16", got)
}
```
<!-- /generated:code-good -->

## Run notes

Recorded with go 1.27.5.

In CI, one step running `sh check.sh ./...` from the module root, for
example in GitHub Actions (not run here):

```yaml
- name: Tests east and west of UTC (b-tz-matrix)
  run: sh guards/go/tz-matrix/check.sh ./...
```

A job matrix over `TZ` does the same with parallel jobs; the script
keeps it to one step and one place that lists the zones.

## False positives and negatives

- False negative: a test whose moment falls on the same date in UTC and
  in the machine's zone passes in every zone even when the code leaks
  the machine zone. The matrix only catches what step 5's test values
  put on the other side of midnight; it cannot tell a missing test.
  With these zones, a moment between 00:00 and 10:59 UTC (Auckland
  +13) or 08:00 and 23:59 UTC (Los Angeles -8) lands on the same date.
- False negative: code that reads `time.Local` through a path the tests
  never run.
- False positive: a test that is meant to depend on the machine's zone
  (rare; a CLI that prints local time to its user) fails east or west.
  Such a test sets its zone itself with `t.Setenv("TZ", ...)`, or
  better the code takes the zone as an input
  (utc-unless-one-zone-matters).
- Cost: the suite runs three times. Scoping to the packages that turn
  times into dates (`sh check.sh ./billing/... ./report/...`) cuts it;
  then a new package that needs it is a false negative until added.

## Tried / didn't work

- Without `-count=1`, the second zone replays the cached result from the
  first. Run here: after `go clean -testcache`, `TZ=UTC go test
  ./bad/...` printed `ok ... 0.004s`, then `TZ=Pacific/Auckland go test
  ./bad/...` printed `ok ... (cached)`, a pass, though the test fails
  in that zone: the test cache does not count `TZ` as an input of a
  test that reads it only through the `time` package. (Why, in the go
  command's code, was not checked.)
- Per-test zone switching, step 6's other form: `t.Setenv("TZ",
  "Pacific/Auckland")` inside a test does change `time.Local` for that
  test (checked: `time.Unix(0, 0)` printed `1970-01-01T12:00:00+12:00`
  under `TZ=UTC`). It works, but `t.Setenv` rules out `t.Parallel`, and
  every clock-reading test must remember to do it; the whole-suite run
  needs no change to the tests.
