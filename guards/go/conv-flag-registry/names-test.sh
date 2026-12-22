#!/bin/sh
# names-test.sh: check.sh reads every flag file and test file, whatever
# its name, and exits 2 on one it cannot read.
#
# Usage: names-test.sh
# Exit:  0 when every case passes, 1 when any fails.

set -u

here=$(cd "$(dirname "$0")" && pwd)
work=$(mktemp -d "${TMPDIR:-/tmp}/names-test.XXXXXX")
trap 'rm -rf "$work"' EXIT
status=0

# root <case>: start a module root for the case and enter it.
root() {
	mkdir -p "$work/$1/flags" "$work/$1/checkout"
	cd "$work/$1" || exit 1
}

# expect <name> <want> <needle>: check.sh . exits <want> and prints
# <needle>.
expect() {
	out=$(TODAY=2026-12-15 sh "$here/check.sh" . 2>&1)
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

unmarked='package flags\n\ntype Flag string\n\nconst NewBanner Flag = "new-banner"\n'
marked='package flags\n\ntype Flag string\n\n//bs:flag expires=2027-01-01\nconst NewBanner Flag = "new-banner"\n'
offon='package checkout_test\n\nfunc TestBanner(t *testing.T) {\n\tflagtest.OffOn(t, flags.NewBanner)\n}\n'

# Split on the space, the name is the file a and the awk assignment
# v=1.go.
root flagfile
: >flags/a
printf "$unmarked" >'flags/a v=1.go'
expect "a flag in a file with a space is checked" 1 \
	'flags/a v=1.go:5: flag NewBanner has no //bs:flag'

root testfile
printf "$marked" >flags/flags.go
printf "$offon" >'checkout/off on_test.go'
expect "a flag tested in a file with a space passes" 0 ''

if [ "$(id -u)" -eq 0 ]; then
	echo "skip an unreadable flag file exits 2: root reads any file"
	echo "skip an unreadable test file exits 2: root reads any file"
else
	root unreadable-flags
	printf "$marked" >flags/flags.go
	printf "$offon" >checkout/checkout_test.go
	chmod 000 flags/flags.go
	expect "an unreadable flag file exits 2" 2 'flags.go'

	root unreadable-test
	printf "$marked" >flags/flags.go
	printf "$offon" >checkout/checkout_test.go
	chmod 000 checkout/checkout_test.go
	expect "an unreadable test file exits 2" 2 'checkout_test.go'
fi

exit "$status"
