#!/bin/sh
# Convention v-flag-registry (docs/guards/go-catalog.md, "Conventions
# that unlock guards"): rollout flags are constants of type Flag in one
# package named flags, each with an expiry marker on the line above it,
# `//bs:flag expires=YYYY-MM-DD`, and each tested off and on through
# flagtest.OffOn. Checks two rows:
#
# - c-flag-test (languages/go.md flag-test): a flag constant no test
#   file passes to flagtest.OffOn fails.
# - b-flag-expiry (languages/go.md proto-flag-expiry): a flag constant
#   with no marker, or with a marker whose date is before today, fails.
#
# A flag constant is a line in a non-test .go file under a directory
# named flags that reads `Name Flag =` or `const Name Flag =`, as gofmt
# writes it.
#
# Usage: check.sh [dir]   (default: .)
# TODAY=YYYY-MM-DD overrides today's date.
# Exit: 0 when clean, 1 when a flag is flagged, 2 on a usage error.

set -u

root=${1:-.}
today=${TODAY:-$(date +%F)}
[ -d "$root" ] || { echo "check.sh: no directory $root" >&2; exit 2; }

flagfiles=$(find "$root" -path '*/flags/*.go' ! -name '*_test.go' | sort)
testfiles=$(find "$root" -name '*_test.go' | sort)

# Each line: file:line name expiry (expiry is "-" when there is no
# marker on the line above).
[ -n "$flagfiles" ] || { echo "check.sh: no flags package under $root" >&2; exit 2; }

# Each line: file:line name expiry (expiry is "-" when there is no
# marker on the line above).
flags=$(awk '
	FNR == 1 { prev = "" }
	/^[[:space:]]*(const[[:space:]]+)?[A-Z][A-Za-z0-9_]*[[:space:]]+Flag[[:space:]]*=/ {
		line = $0
		sub(/^[[:space:]]*(const[[:space:]]+)?/, "", line)
		split(line, w, /[[:space:]]+/)
		expiry = "-"
		if (prev ~ /^[[:space:]]*\/\/bs:flag expires=[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]$/) {
			expiry = prev
			sub(/.*expires=/, "", expiry)
		}
		print FILENAME ":" FNR " " w[1] " " expiry
	}
	{ prev = $0 }
' $flagfiles) || exit 2

status=0
while read -r pos name exp; do
	[ -n "$name" ] || continue
	if [ "$exp" = "-" ]; then
		echo "$pos: flag $name has no //bs:flag expires=YYYY-MM-DD marker on the line above (b-flag-expiry)"
		status=1
	elif [ "$exp" \< "$today" ]; then
		echo "$pos: flag $name expired on $exp: remove the flag or move the date with a reason (b-flag-expiry)"
		status=1
	fi
	if [ -z "$testfiles" ] || ! grep -qE "flagtest\.OffOn(\[[^]]*\])?\([^,]+,[[:space:]]*flags\.$name[[:space:]]*[,)]" $testfiles; then
		echo "$pos: flag $name is never passed to flagtest.OffOn in a test (c-flag-test)"
		status=1
	fi
done <<FLAGS
$flags
FLAGS

exit "$status"
