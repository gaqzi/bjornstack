# tz-matrix: run the tests east and west of UTC

Catalog build-order entry 14 (`guards/go/catalog.md`, list b,
b-tz-matrix): a CI step that runs `go test` with the machine's zone set
to UTC, to `Pacific/Auckland` (UTC+12/+13) and to
`America/Los_Angeles` (UTC-8/-7).

CI only: tz-matrix cannot use the test cache (Go's test cache ignores
`TZ`), so it runs with `-count=1` and is not part of `guards/go/check`.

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

## Command

Run from this directory:

```sh
sh check.sh ./bad/...
sh check.sh ./good/...
```

In CI, one step running `sh check.sh ./...` from the module root, for
example in GitHub Actions (not run here):

```yaml
- name: Tests east and west of UTC (b-tz-matrix)
  run: sh guards/go/tz-matrix/check.sh ./...
```

A job matrix over `TZ` does the same with parallel jobs; the script
keeps it to one step and one place that lists the zones.

## Output on bad/ (go 1.27.5)

```
== TZ=UTC
ok  	example.com/guards/tz-matrix/bad	0.004s
== TZ=Pacific/Auckland
--- FAIL: TestDayKey_LateEveningUTC (0.00s)
    daykey_test.go:19: 
        	Error Trace:	/home/ba/workspace/bjornstack/.claude/worktrees/agent-af444d917743b80cb/guards/go/tz-matrix/bad/daykey_test.go:19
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
FAIL	example.com/guards/tz-matrix/bad	0.005s
FAIL
== TZ=America/Los_Angeles
--- FAIL: TestDayKey_EarlyMorningUTC (0.00s)
    daykey_test.go:29: 
        	Error Trace:	/home/ba/workspace/bjornstack/.claude/worktrees/agent-af444d917743b80cb/guards/go/tz-matrix/bad/daykey_test.go:29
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
FAIL	example.com/guards/tz-matrix/bad	0.007s
FAIL
b-tz-matrix: tests fail with TZ set to: Pacific/Auckland America/Los_Angeles (strategies/utc-computation.md run-tests-in-other-zones)
exit=1
```

## Output on good/

```
== TZ=UTC
ok  	example.com/guards/tz-matrix/good	0.004s
== TZ=Pacific/Auckland
ok  	example.com/guards/tz-matrix/good	0.004s
== TZ=America/Los_Angeles
ok  	example.com/guards/tz-matrix/good	0.004s
b-tz-matrix: tests pass in every zone: UTC Pacific/Auckland America/Los_Angeles
exit=0
```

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
