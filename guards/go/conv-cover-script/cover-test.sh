#!/bin/sh
# cover-test.sh: black-box test of good/script/cover.
#
# - A run exits 0, and cover.out counts code that only the black-box
#   test reaches, through the built binary: price.Gross shows 100.0% and
#   the function nothing calls 0.0%.
# - A run of packages without the black-box test exits 0.
# - A failing test run exits non-zero.
# - No run leaves anything new in good/ besides cover.out.
#
# Usage: cover-test.sh
# Exit:  0 when every scenario passes, 1 when any fails.

set -u

here=$(cd "$(dirname "$0")" && pwd)
good="$here/good"
export GOTMPDIR="${GOTMPDIR:-$HOME/.cache/go-tmp}"
mkdir -p "$GOTMPDIR"
work=$(mktemp -d "${TMPDIR:-/tmp}/cover-test.XXXXXX")
trap 'rm -rf "$work"; rm -f "$good/cover.out"' EXIT
status=0

pass() {
	echo "ok $1"
}

# fail <name> <why> <text>
fail() {
	echo "FAIL $1: $2"
	printf '%s\n' "$3" | tail -n 15
	status=1
}

# tree: what git sees as new or changed in good/, ignored files
# included, leaving out cover.out.
tree() {
	git -C "$good" status --porcelain --untracked-files=all --ignored -- . |
		grep -v '/good/cover\.out$'
}

# cover <name> <want> [arg...]: run script/cover with the args, from
# outside good/, after removing cover.out. <want> is 0, or nonzero for
# any failure. Leaves its output in $out, and checks that the run left
# good/ as it was.
cover() {
	name=$1 want=$2
	shift 2
	rm -f "$good/cover.out"
	before=$(tree)
	out=$(cd "$work" && "$good/script/cover" "$@" 2>&1)
	got=$?
	case $want:$got in
	0:0) pass "$name" ;;
	0:*) fail "$name" "exit $got (want 0)" "$out" ;;
	*:0) fail "$name" "exit 0 (want non-zero)" "$out" ;;
	*) pass "$name" ;;
	esac
	after=$(tree)
	if [ "$before" = "$after" ]; then
		pass "$name, and leaves only cover.out"
	else
		fail "$name, and leaves only cover.out" "good/ changed" "$after"
	fi
}

# matches <name> <text> <regexp>: pass when a line of <text> matches the
# extended regular expression <regexp>.
matches() {
	if printf '%s\n' "$2" | grep -qE -- "$3"; then
		pass "$1"
	else
		fail "$1" "want a line matching: $3" "$2"
	fi
}

# A second run in a row must count the binary's code too: a cached test
# result would run no binary.
cover "script/cover exits 0" 0
cover "script/cover exits 0 when run again" 0
funcs=$(go -C "$good" tool cover -func=cover.out 2>&1)
matches "price.Gross, reached only through the binary, is covered" "$funcs" \
	'/good/price/price\.go:[0-9]+:[[:space:]]+Gross[[:space:]]+100\.0%$'
matches "a function of price that nothing calls is uncovered" "$funcs" \
	'/good/price/[^/]+\.go:[0-9]+:[[:space:]]+[^[:space:]]+[[:space:]]+0\.0%$'

cover "a run without the black-box test exits 0" 0 ./price/...

cover "a failing test run exits non-zero" nonzero -timeout=1ns ./...
matches "the failure is the test run's" "$out" 'test timed out after 1ns'

exit "$status"
