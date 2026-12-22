#!/bin/sh
# Convention v-test-scope (guards/go/catalog.md, "Conventions that
# unlock guards"): each black-box test takes its identity from one
# helper in the black-box package, newScope(t), and ids in requests
# come from it. Checks row c-test-isolation-identity (languages/go.md
# test-isolation, builders-ids):
#
# - a top-level func Test...(t *testing.T) whose body never calls
#   newScope(<t>) fails;
# - a string literal passed to a builder's WithID fails.
#
# Reads the _test.go files under the black-box directory. A body runs from the func
# line to the first line that is a lone "}", as gofmt writes it.
#
# Usage: check.sh <test dir>
# Exit: 0 when clean, 1 when a test is flagged, 2 on a usage error or a
# file that cannot be read.

set -u

dir=${1:-}
[ -n "$dir" ] && [ -d "$dir" ] || { echo "usage: check.sh <test dir>" >&2; exit 2; }

# find passes the names to awk whole. awk exits 0 when it finds
# something, so a non-zero status means a file was not read.
out=$(find "$dir" -name '*_test.go' -exec awk '
	match($0, /^func Test[A-Z0-9_][A-Za-z0-9_]*\([A-Za-z_][A-Za-z0-9_]* \*testing\.T\) \{$/) || /^func Test\([A-Za-z_][A-Za-z0-9_]* \*testing\.T\) \{$/ {
		name = $2
		sub(/\(.*/, "", name)
		param = $0
		sub(/^[^(]*\(/, "", param)
		sub(/ .*/, "", param)
		start = FNR
		scoped = 0
		inbody = 1
		next
	}
	inbody && index($0, "newScope(" param ")") { scoped = 1 }
	inbody && /^}$/ {
		if (!scoped) {
			printf "%s:%d: %s never calls newScope(%s): take the test identity from the scope helper (c-test-isolation-identity)\n", FILENAME, start, name, param
		}
		inbody = 0
	}
	/WithID\([[:space:]]*["`]/ {
		printf "%s:%d: string literal passed to WithID: derive the id from the scope, s.ID(...) (c-test-isolation-identity)\n", FILENAME, FNR
	}
' {} +) || exit 2

[ -n "$out" ] || exit 0
printf '%s\n' "$out" | sort -t: -k1,1 -k2,2n
exit 1
