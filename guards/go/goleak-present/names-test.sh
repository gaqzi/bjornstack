#!/bin/sh
# names-test.sh: check.sh reads every file go list names, spaces and
# "=" included, and exits 2 when go list cannot read a file, or when a
# newline in a name splits it into pieces grep cannot find. Each case is
# a module of its own in a temporary directory.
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

# module <case>: start a module with a package work and enter it.
module() {
	mkdir -p "$work/$1/work"
	cd "$work/$1" || exit 1
	printf 'module example.com/tiny\n\ngo 1.27\n' >go.mod
}

# expect <name> <want> <needle>: check.sh ./... exits <want> and prints
# <needle>.
expect() {
	out=$(sh "$here/check.sh" ./... 2>&1)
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

starts='package work\n\nfunc Run(f func()) {\n\tgo f()\n}\n'

module goroutine
printf "$starts" >'work/run it.go'
expect "a goroutine in a file with a space is flagged" 1 \
	'example.com/tiny/work: starts a goroutine (run it.go:4)'

# A local stand-in for go.uber.org/goleak, as there is no network.
module verified
mkdir goleak
printf 'package goleak\n\nfunc VerifyNone() {}\n' >goleak/goleak.go
printf "$starts" >work/run.go
printf 'package work_test\n\nimport (\n\t"testing"\n\n\t"example.com/tiny/goleak"\n)\n\nfunc TestRun(t *testing.T) {\n\tgoleak.VerifyNone()\n}\n' >'work/leak v=1_test.go'
expect "goleak in a test file with a space counts" 0 ''

module newline
printf "$starts" >'work/run
it.go'
expect "a newline in a Go file name exits 2" 2 'work/run'

if [ "$(id -u)" -eq 0 ]; then
	echo "skip a file go list cannot read exits 2: root reads any file"
else
	module unreadable
	printf "$starts" >work/run.go
	printf 'package work_test\n' >work/run_test.go
	chmod 000 work/run_test.go
	expect "a file go list cannot read exits 2" 2 'run_test.go'
fi

exit "$status"
