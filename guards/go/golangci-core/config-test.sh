#!/bin/sh
# config-test.sh: black-box scenarios of golangci-core/.golangci.yml.
# Each scenario builds a throwaway module under $TMPDIR and runs
# golangci-lint with the shipped config on it. Two scenarios are the
# whole budget: the happy path (a unit test is left alone) and the
# unhappy path (a black-box test is still asked for t.Parallel()).
#
# Usage: config-test.sh
# Exit:  0 when every scenario passes, 1 when any fails.

set -u

here=$(cd "$(dirname "$0")" && pwd)
config="$here/.golangci.yml"
export GOTMPDIR="${GOTMPDIR:-$HOME/.cache/go-tmp}"
mkdir -p "$GOTMPDIR"
work=$(mktemp -d "${TMPDIR:-/tmp}/golangci-core-config-test.XXXXXX")
trap 'rm -rf "$work"' EXIT
status=0

# module <name> <file> <test function>: create a module whose <file>
# holds <test function> with no t.Parallel() call; sets dir.
module() {
	dir="$work/$1"
	mkdir -p "$dir/$(dirname "$2")"
	printf 'module example.com/%s\n\ngo 1.24\n' "$1" >"$dir/go.mod"
	pkg=$(basename "$(dirname "$2")")
	printf '// Package %s is a scratch package.\npackage %s\n\nimport "testing"\n\nfunc %s(t *testing.T) {\n\tif 1+1 != 2 {\n\t\tt.Fatal("arithmetic")\n\t}\n}\n' \
		"$pkg" "$pkg" "$3" >"$dir/$2"
}

# lint: run golangci-lint with the shipped config in $dir; sets out.
lint() {
	out=$(cd "$dir" && GOWORK=off golangci-lint run -c "$config" ./... 2>&1)
}

module unit internal/order/order_test.go TestTotal
lint
if printf '%s\n' "$out" | grep -e '(paralleltest)' -e '(tparallel)' >/dev/null; then
	echo "FAIL a unit test without t.Parallel() passes: output holds a parallel finding:"
	printf '%s\n' "$out"
	status=1
else
	echo "ok a unit test without t.Parallel() passes"
fi

module blackbox internal/test/order_test.go TestOrder
lint
want="Function TestOrder missing the call to method parallel (paralleltest)"
if printf '%s\n' "$out" | grep -F "$want" >/dev/null; then
	echo "ok a black-box test without t.Parallel() is reported"
else
	echo "FAIL a black-box test without t.Parallel() is reported: want \"$want\", got:"
	printf '%s\n' "$out"
	status=1
fi

exit "$status"
