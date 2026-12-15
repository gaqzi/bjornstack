#!/bin/sh
# run-all.sh: run every guard example's own checks, the commands its
# README documents, and print one line per guard.
#
# A guard passes when each of its bad/ checks exits with the expected
# code and prints the guard's marker (so a build error does not count
# as a finding), and each of its good/ checks exits 0.
#
# Usage: run-all.sh [guard...]   (default: every guard)
# Logs:  LOGS=<dir> keeps the per-check logs (default: a temp dir).
# Exit:  0 when every guard passes, 1 when any fails.

set -u

here=$(cd "$(dirname "$0")" && pwd)
logs=${LOGS:-$(mktemp -d)}
bin="$logs/bin"
mkdir -p "$bin"

# bad <exit> <marker> <cmd...>: the check must exit <exit> and print
# <marker>.
bad() {
	want=$1 marker=$2
	shift 2
	n=$((n + 1))
	log="$logs/$guard.$n.bad.log"
	"$@" >"$log" 2>&1
	got=$?
	if [ "$got" -ne "$want" ] || ! grep -qF -- "$marker" "$log"; then
		problems="$problems; bad: '$*' exited $got (want $want with '$marker'), see $log"
	fi
}

# good <cmd...>: the check must exit 0.
good() {
	n=$((n + 1))
	log="$logs/$guard.$n.good.log"
	if ! "$@" >"$log" 2>&1; then
		problems="$problems; good: '$*' exited non-zero, see $log"
	fi
}

# build <cmd>: build ./cmd/<cmd> into the bin dir.
build() {
	n=$((n + 1))
	log="$logs/$guard.$n.build.log"
	if ! go build -o "$bin/$1" "./cmd/$1" >"$log" 2>&1; then
		problems="$problems; build of ./cmd/$1 failed, see $log"
		return 1
	fi
}

# analyzer <cmd> <marker>: a go/analysis singlechecker; its own tests
# pass, it exits 3 with findings on bad/ and 0 on good/.
analyzer() {
	good go test -count=1 ./analyzer/...
	build "$1" || return
	bad 3 "$2" "$bin/$1" ./bad/...
	good "$bin/$1" ./good/...
}

# lint <marker>: golangci-lint with the guard's own .golangci.yml.
lint() {
	bad 1 "$1" golangci-lint run ./bad/...
	good golangci-lint run ./good/...
}

g_baseline() {
	bad 1 'FAIL' ./check.sh ./bad
	good ./check.sh ./good
}
g_bb_file_header() { analyzer bb-file-header '(bb-file-header)'; }
g_bb_suite_require() { lint '(gocritic)'; }
g_builders_a() {
	good go test -count=1 ./builders/...
	bad 1 'b-builders-a' sh check.sh ./bad/...
	bad 1 'b-builders-static-ids' sh check.sh ./bad/...
	good sh check.sh ./good/...
}
g_chan_size() { analyzer chan-size '(chan-size)'; }
g_cleanup_not_defer() {
	analyzer cleanup-not-defer '(test-helper)'
	bad 1 'FAIL' go test -count=1 ./bad/...
	good go test -count=1 ./good/...
}
g_cmd_layout() {
	bad 1 'b-cmd-layout' sh check.sh bad
	bad 1 'b-grab-bag-pkg' sh check.sh bad
	good sh check.sh good
}
g_ctx_keys() {
	bad 1 'b-ctx-key-unexported' sh check.sh ./bad/...
	bad 1 'b-ctx-background' sh check.sh ./bad/...
	good sh check.sh ./good/...
	lint '(contextcheck)'
}
g_defer_close_written() { analyzer defer-close-written '(err-check)'; }
g_depguard() {
	lint '(depguard)'
	good go test -count=1 ./good/...
}
g_enum_start() {
	analyzer enum-start '(enum-start)'
	bad 1 'FAIL' go test -count=1 ./bad/...
	good go test -count=1 ./good/...
}
g_err_pointer() { analyzer err-pointer '(err-identity)'; }
g_errorlint() { lint '(errorlint)'; }
g_flag_names() {
	bad 1 'b-flag-names' sh check.sh ./bad/...
	bad 1 'b-flags-in-main' sh check.sh ./bad/...
	good sh check.sh ./good/...
}
g_forbidigo() { lint '(forbidigo)'; }
g_go_fix() {
	bad 1 '+++' go fix -diff -atomictypes=false ./bad/...
	good go fix -diff -atomictypes=false ./good/...
}
g_golangci_core() { lint 'issues:'; }
g_goleak_present() {
	bad 1 'b-goleak-present' sh check.sh ./bad/...
	good sh check.sh ./good/...
	bad 1 'goleak: Errors' go test -count=1 ./bad/...
	good go test -count=1 ./good/...
}
g_mock_test_t() {
	analyzer mock-test-t '(coord-doubles)'
	good go test -count=1 ./good/...
}
g_no_test_logic() { analyzer no-test-logic '(no-test-logic)'; }
g_nolint_reason() { lint '(nolintlint)'; }
g_one_line_enables() { lint 'issues:'; }
g_paralleltest() {
	lint '(paralleltest)'
	# A random order passes bad/ about once in 24 runs (README), so
	# replay the order its README records.
	bad 1 'FAIL' go test -count=1 -shuffle=1797343072854370891 ./bad/
	good ./shuffle.sh ./good/...
}
g_proto_compare() {
	analyzer proto-compare '(test-protobuf)'
	bad 1 'FAIL' go test -count=1 ./bad/...
	good go test -count=1 ./good/...
}
g_require_in_tests() { analyzer require-in-tests '(test-require)'; }
g_revive() { lint '(revive)'; }
g_ruleguard() { lint '(gocritic)'; }
g_t_scope() { analyzer t-scope '(t-context-cleanup)'; }
g_test_names() { analyzer test-names '(test-names)'; }
g_test_sections() {
	bad 1 'b-test-sections' sh check.sh bad
	good sh check.sh good
}
g_testifylint() { lint '(testifylint)'; }
g_testpackage() { lint '(testpackage)'; }
g_tz_matrix() {
	bad 1 'b-tz-matrix: tests fail' sh check.sh ./bad/...
	good sh check.sh ./good/...
}
g_usetesting_containedctx() {
	bad 1 '(usetesting)' golangci-lint run ./bad/...
	bad 1 '(containedctx)' golangci-lint run ./bad/...
	good golangci-lint run ./good/...
}

if [ "$#" -eq 0 ]; then
	set -- $(cd "$here" && for d in */; do [ -f "$d/go.mod" ] && echo "${d%/}"; done)
fi

passed=0 failed=0
for guard in "$@"; do
	fn="g_$(echo "$guard" | tr - _)"
	if ! command -v "$fn" >/dev/null 2>&1; then
		echo "FAIL $guard: run-all.sh has no checks for it"
		failed=$((failed + 1))
		continue
	fi
	n=0 problems=''
	cd "$here/$guard" || exit 2
	"$fn"
	if [ -z "$problems" ]; then
		printf 'ok   %-24s %d checks\n' "$guard" "$n"
		passed=$((passed + 1))
	else
		printf 'FAIL %-24s%s\n' "$guard" "$problems"
		failed=$((failed + 1))
	fi
done

echo "run-all: $passed passed, $failed failed (logs in $logs)"
[ "$failed" -eq 0 ]
