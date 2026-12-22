#!/bin/sh
# b-goleak-present (guards/go/catalog.md, build order 17): every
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
# Exit: 0 when clean, 1 when a package is flagged, 2 when go list fails
# or a file cannot be read.

set -u

[ "$#" -eq 0 ] && set -- ./...

starts='^[[:space:]]*go[[:space:]]'
verifies='goleak\.(VerifyTestMain|VerifyNone)\('

# One "kind|value" line per package, directory and file, so a file name
# is read whole, spaces included.
listing=$(go list -f 'package|{{.ImportPath}}
dir|{{.Dir}}{{range .GoFiles}}
source|{{.}}{{end}}{{range .TestGoFiles}}
test|{{.}}{{end}}{{range .XTestGoFiles}}
test|{{.}}{{end}}' "$@") || exit 2

status=0

# report: flag the package just read if it starts a goroutine and none
# of its test files runs goleak.
report() {
	if [ -n "$goline" ] && [ "$leak" = no ]; then
		echo "$pkg: starts a goroutine ($goline) but no test calls goleak.VerifyTestMain or goleak.VerifyNone (b-goleak-present, languages/go.md tool-guards)"
		status=1
	fi
}

pkg='' dir='' goline='' leak=no
while IFS='|' read -r kind value; do
	case $kind in
	package)
		report
		pkg=$value goline='' leak=no
		;;
	dir) dir=$value ;;
	source)
		[ -z "$goline" ] || continue
		grep_status=0
		hit=$(grep -nE "$starts" "$dir/$value") || grep_status=$?
		[ "$grep_status" -le 1 ] || exit 2
		[ -z "$hit" ] || goline="$value:${hit%%:*}"
		;;
	test)
		[ -n "$goline" ] && [ "$leak" = no ] || continue
		grep_status=0
		grep -qE "$verifies" "$dir/$value" || grep_status=$?
		[ "$grep_status" -le 1 ] || exit 2
		[ "$grep_status" -ne 0 ] || leak=yes
		;;
	esac
done <<LIST
$listing
LIST
report

exit "$status"
