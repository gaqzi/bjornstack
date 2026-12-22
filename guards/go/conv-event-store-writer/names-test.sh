#!/bin/sh
# names-test.sh: check.sh refuses a projector directory whose name it
# cannot put in the config: any character outside [A-Za-z0-9._~+/-]
# exits 2 and names the directory. Each case is a module of its own in a
# temporary directory, as some of these names cannot be committed.
# app/signup imports the driver with no marker, so a case that exits 0
# there has lost that finding.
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
status=0

# module <case>: start a module for the case and enter it.
module() {
	mkdir -p "$work/$1/app"
	cd "$work/$1" || exit 1
	cp "$here/.golangci.yml" .
	printf 'module example.com/app\n\ngo 1.27\n' >go.mod
}

# package <dir> [marker]: a package in <dir> that imports the driver.
package() {
	mkdir -p "$1"
	printf '// Package p writes state.\n//\n%s\npackage p\n\nimport _ "database/sql"\n' "${2:-//}" >"$1/p.go"
}

# expect <name> <want> <needle>: check.sh app exits <want> and prints
# <needle>.
expect() {
	out=$(sh "$here/check.sh" app 2>&1)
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

# refused <name> <dir> [needle]: a projector in <dir>, beside the
# unmarked app/signup, exits 2 and names <needle> (default: <dir>).
refused() {
	module "$1"
	package app/signup
	package "$2" '//bs:projector'
	expect "$1" 2 "${3:-$2}"
}

module allowed
package 'app/v1.2_a~b+c-d' '//bs:projector'
expect "a projector directory with only allowed characters is excluded" 0 '0 issues.'

refused "a space in a projector directory exits 2" 'app/testdata/my views'
refused "a backslash-r in a projector directory exits 2" 'app/testdata/a\r'
# With its backslash escapes decoded twice, this name would add the line
# `- "!**/signup/**"` to the config.
refused "a name that adds an exclusion through a quote exits 2" \
	'app/testdata/x\"\\r\ \ \ \ \ \ \ \ \ \ \ \ -\ \"!**/signup'
# Read line by line, the second line of this name is the directory
# signup.
refused "a newline in a projector directory exits 2" 'app/testdata/x
signup' 'app/testdata/x'

exit "$status"
