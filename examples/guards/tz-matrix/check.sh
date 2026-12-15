#!/bin/sh
# b-tz-matrix (docs/guards/go-catalog.md, build order 14): the tests
# pass with the machine's zone set to UTC, east of UTC and west of it.
# Enforces strategies/utc-computation.md run-tests-in-other-zones and
# test-east-and-west, and languages/go.md test-time.
#
# Usage: check.sh [package pattern...]   (default: ./...)
# Exit: 0 when every zone passes, 1 when any zone fails.
#
# -count=1 is required: the go test cache does not key on TZ, so
# without it a pass cached under UTC is replayed for the other zones.

set -u

zones='UTC Pacific/Auckland America/Los_Angeles'

[ "$#" -eq 0 ] && set -- ./...

failed=''
for zone in $zones; do
	echo "== TZ=$zone"
	if ! TZ="$zone" go test -count=1 "$@"; then
		failed="$failed $zone"
	fi
done

if [ -n "$failed" ]; then
	echo "b-tz-matrix: tests fail with TZ set to:$failed (strategies/utc-computation.md run-tests-in-other-zones)"
	exit 1
fi
echo "b-tz-matrix: tests pass in every zone: $zones"
exit 0
