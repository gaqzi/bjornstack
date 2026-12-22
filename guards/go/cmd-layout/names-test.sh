#!/bin/sh
# names-test.sh: check.sh names a pkg/ directory by its whole path,
# spaces included.
#
# Usage: names-test.sh
# Exit:  0 when every case passes, 1 when any fails.

set -u

here=$(cd "$(dirname "$0")" && pwd)
export GOTMPDIR="${GOTMPDIR:-$HOME/.cache/go-tmp}"
mkdir -p "$GOTMPDIR"
export GOWORK=off GOPROXY=off
work=$(mktemp -d "${TMPDIR:-/tmp}/names-test.XXXXXX")
trap 'rm -rf "$work"' EXIT

cd "$work" || exit 1
printf 'module example.com/tiny\n\ngo 1.27\n' >go.mod
printf 'package tiny\n' >tiny.go
mkdir -p 'my tools/pkg'

name="a pkg directory under a directory with a space is named whole"
want='my tools/pkg: a pkg/ directory'
out=$(sh "$here/check.sh" . 2>&1)
got=$?
case $got:$out in
1:*"$want"*) printf 'ok %s\n' "$name" ;;
*)
	printf 'FAIL %s: exit %s (want 1 with: %s)\n' "$name" "$got" "$want"
	printf '%s\n' "$out" | tail -n 15
	exit 1
	;;
esac
