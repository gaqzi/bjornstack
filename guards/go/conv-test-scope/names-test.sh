#!/bin/sh
# names-test.sh: check.sh reads every test file, whatever its name, and
# exits 2 on one it cannot read.
#
# Usage: names-test.sh
# Exit:  0 when every case passes, 1 when any fails.

set -u

here=$(cd "$(dirname "$0")" && pwd)
work=$(mktemp -d "${TMPDIR:-/tmp}/names-test.XXXXXX")
trap 'rm -rf "$work"' EXIT
status=0

# tests <case>: start a test directory for the case and enter the case.
tests() {
	mkdir -p "$work/$1/internal/test"
	cd "$work/$1" || exit 1
}

# expect <name> <want> <needle>: check.sh internal/test exits <want> and
# prints <needle>.
expect() {
	out=$(sh "$here/check.sh" internal/test 2>&1)
	got=$?
	case $got:$out in
	"$2":*"$3"*) printf 'ok %s\n' "$1" ;;
	*)
		printf 'FAIL %s: exit %s (want %s with: %s)\n' "$1" "$got" "$2" "$3"
		printf '%s\n' "$out" | tail -n 15
		status=1
		;;
	esac
}

unscoped='package test\n\nimport "testing"\n\nfunc TestPlaced(t *testing.T) {\n}\n'
scoped='package test\n\nimport "testing"\n\nfunc TestPlaced(t *testing.T) {\n\tnewScope(t)\n}\n'

# Split on the space, the name is the file a and the awk assignment
# v=1_test.go.
tests assignment
: >internal/test/a
printf "$unscoped" >'internal/test/a v=1_test.go'
expect "an unscoped test in a file with a space is flagged" 1 \
	'internal/test/a v=1_test.go:5: TestPlaced never calls newScope(t)'

tests spaced
printf "$scoped" >'internal/test/orders placed_test.go'
expect "a scoped test in a file with a space passes" 0 ''

if [ "$(id -u)" -eq 0 ]; then
	echo "skip an unreadable test file exits 2: root reads any file"
else
	tests unreadable
	printf "$scoped" >internal/test/orders_test.go
	chmod 000 internal/test/orders_test.go
	expect "an unreadable test file exits 2" 2 'orders_test.go'
fi

exit "$status"
