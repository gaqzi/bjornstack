#!/bin/sh
# b-goleak-present (docs/guards/go-catalog.md, build order 17): every
# package whose non-test code starts a goroutine runs goleak in its
# tests. Enforces languages/go.md tool-guards ("go.uber.org/goleak in
# every package whose code starts goroutines") and goroutines.
#
# A package starts a goroutine when one of its non-test files (go list's
# GoFiles) has a line that begins, after indentation, with the `go`
# keyword. gofmt puts every go statement at the start of a line, except
# inside a one-line func literal. A package runs goleak when one of its
# test files calls goleak.VerifyTestMain or goleak.VerifyNone.
#
# Usage: check.sh [package pattern...]   (default: ./...)
# Exit: 0 when clean, 1 when a package is flagged, 2 when go list fails.

set -u

[ "$#" -eq 0 ] && set -- ./...

starts='^[[:space:]]*go[[:space:]]'
verifies='goleak\.(VerifyTestMain|VerifyNone)\('

listing=$(go list -f '{{.ImportPath}}|{{.Dir}}|{{join .GoFiles " "}}|{{join .TestGoFiles " "}} {{join .XTestGoFiles " "}}' "$@") || exit 2

status=0
# Each line: import path | dir | non-test files | test files.
while IFS='|' read -r pkg dir gofiles testfiles; do
	[ -n "$gofiles" ] || continue

	goline=''
	for f in $gofiles; do
		hit=$(grep -nE "$starts" "$dir/$f" | head -n 1)
		if [ -n "$hit" ]; then
			goline="$f:${hit%%:*}"
			break
		fi
	done
	[ -n "$goline" ] || continue

	leak=no
	for f in $testfiles; do
		if grep -qE "$verifies" "$dir/$f"; then
			leak=yes
			break
		fi
	done

	if [ "$leak" = no ]; then
		echo "$pkg: starts a goroutine ($goline) but no test calls goleak.VerifyTestMain or goleak.VerifyNone (b-goleak-present, languages/go.md tool-guards)"
		status=1
	fi
done <<LIST
$listing
LIST

exit "$status"
