#!/bin/sh
# check-test.sh: contract test of the exit codes of check.
#
#   0  vet and golangci-lint are both clean
#   1  either tool has findings
#   2  a tool, its config or the build fails: the multichecker does not
#      build, golangci-lint cannot load its config, or a package does
#      not type-check
#
# check honours GUARDS_CONFIG (default $here/.golangci.yml) and
# GUARDS_MULTICHECKER_DIR (default $here/cmd/bs-guards-go), so the test
# injects failures without editing the repo. Each scenario runs check
# in a throwaway module under $TMPDIR.
#
# Usage: check-test.sh
# Exit:  0 when every scenario passes, 1 when any fails.

set -u

here=$(cd "$(dirname "$0")" && pwd)
export GOTMPDIR="${GOTMPDIR:-$HOME/.cache/go-tmp}"
mkdir -p "$GOTMPDIR"
work=$(mktemp -d "${TMPDIR:-/tmp}/check-test.XXXXXX")
trap 'rm -rf "$work"' EXIT
status=0

# project <name> <file body...>: a one-package module `go 1.27` without
# dependencies; the body comes from stdin. Prints its directory.
project() {
	dir="$work/$1"
	mkdir -p "$dir"
	printf 'module example.com/tiny\n\ngo 1.27\n' >"$dir/go.mod"
	# asdf resolves go and golangci-lint from the nearest .tool-versions.
	[ -f "$here/../../.tool-versions" ] && cp "$here/../../.tool-versions" "$dir/"
	cat >"$dir/tiny.go"
	echo "$dir"
}

# scenario <name> <want> <dir> [VAR=value...]: run check in <dir>.
scenario() {
	name=$1 want=$2 dir=$3
	shift 3
	out=$(cd "$dir" && env "$@" sh "$here/check" 2>&1)
	got=$?
	if [ "$got" -eq "$want" ]; then
		echo "ok $name"
	else
		echo "FAIL $name: exit $got (want $want)"
		echo "$out" | tail -n 15
		status=1
	fi
}

clean=$(project clean <<'GO'
// Package tiny is a throwaway package.
package tiny

// Add returns the sum of a and b.
func Add(a, b int) int {
	return a + b
}
GO
)

finding=$(project finding <<'GO'
// Package tiny is a throwaway package.
package tiny

// Make returns a channel.
func Make() chan int {
	return make(chan int, 5)
}
GO
)

syntax=$(project syntax <<'GO'
package tiny

func Broken( {
GO
)

printf 'linters: [\n' >"$work/broken.yml"
mkdir -p "$work/mc"
printf 'module example.com/mc\n\ngo 1.27\n' >"$work/mc/go.mod"
printf 'package main\n\nfunc main() { undefined() }\n' >"$work/mc/main.go"

scenario "clean package exits 0" 0 "$clean"
scenario "a multichecker finding exits 1" 1 "$finding"
scenario "a broken golangci-lint config exits 2" 2 "$clean" "GUARDS_CONFIG=$work/broken.yml"
scenario "a multichecker that does not build exits 2" 2 "$clean" "GUARDS_MULTICHECKER_DIR=$work/mc"
scenario "a package that does not type-check exits 2" 2 "$syntax"

exit "$status"
