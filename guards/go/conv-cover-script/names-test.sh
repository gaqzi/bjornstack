#!/bin/sh
# names-test.sh: check.sh reads every script, whatever its name, and
# exits 2 on one it cannot read.
#
# Usage: names-test.sh
# Exit:  0 when every case passes, 1 when any fails.

set -u

here=$(cd "$(dirname "$0")" && pwd)
work=$(mktemp -d "${TMPDIR:-/tmp}/names-test.XXXXXX")
trap 'rm -rf "$work"' EXIT
status=0

# root <case>: start a repository root for the case and enter it.
root() {
	mkdir -p "$work/$1/script"
	cd "$work/$1" || exit 1
}

# expect <name> <want> <needle>: check.sh . exits <want> and prints
# <needle>.
expect() {
	out=$(sh "$here/check.sh" . 2>&1)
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

# silent <name>: check.sh . exits 0 and prints nothing.
silent() {
	out=$(sh "$here/check.sh" . 2>&1)
	got=$?
	case $got:$out in
	0:) printf 'ok %s\n' "$1" ;;
	*)
		printf 'FAIL %s: exit %s (want 0 and no output)\n' "$1" "$got"
		printf '%s\n' "$out" | tail -n 15
		status=1
		;;
	esac
}

covers='#!/bin/sh\ngo test -cover ./...\n'

root spaced
printf "$covers" >'script/my cover.sh'
expect "a coverage flag in a script with a space is flagged" 1 \
	'script/my cover.sh:2: coverage flags outside script/cover'

# Joined across files, the backslash that ends one script would put the
# next one's "echo -cover" on a go test command.
root trailing-backslash
for name in a b c; do
	printf 'echo -cover\ngo test ./... \\\n' >"script/$name.sh"
done
silent "a trailing backslash does not join two files"

if [ "$(id -u)" -eq 0 ]; then
	echo "skip an unreadable script exits 2: root reads any file"
	echo "skip an unreadable script/cover exits 2: root reads any file"
else
	root unreadable
	printf "$covers" >script/lint.sh
	chmod 000 script/lint.sh
	expect "an unreadable script exits 2" 2 'lint.sh'

	root unreadable-cover
	printf "$covers" >script/cover
	chmod 000 script/cover
	expect "an unreadable script/cover exits 2" 2 'script/cover'
fi

exit "$status"
