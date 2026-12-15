#!/usr/bin/env bash
# The go.md tool-finish checks as one CI step: gofmt clean, go vet clean,
# tests pass, and tests pass under the race detector. Every step runs so
# one report shows all failures; the script fails if any step failed.
#
# Usage: ./check.sh <package dir>, for example ./check.sh ./bad
set -u
dir=${1:?usage: check.sh <package dir>}
status=0

step() {
	echo "== $*"
	if ! "$@"; then
		status=1
	fi
}

gofmt_clean() {
	local out
	out=$(gofmt -l "$dir")
	if [ -n "$out" ]; then
		echo "gofmt would reformat:"
		echo "$out"
		return 1
	fi
}

step gofmt_clean
step go vet "$dir/..."
step go test -count=1 "$dir/..."
step go test -count=1 -race "$dir/..."
exit $status
