#!/bin/sh
# run-all.sh: run every guard example's own checks, the commands its
# README documents, and print one line per guard.
#
# A guard passes when each of its bad/ checks exits with the expected
# code and prints the guard's marker (so a build error does not count
# as a finding), and each of its good/ checks exits 0.
#
# Usage: run-all.sh [guard...]   (default: every guard)
# Several guards run two at a time, each in its own child of this
# script, so the lines come out in no fixed order. A single guard runs
# in-process. The test cache is kept: go test passes -count=1 only
# where a replayed result is wrong (tz-matrix's zones, in its
# check.sh, the paralleltest -shuffle=<seed> replay, and tests that
# build the binary they drive).
# Logs:  LOGS=<dir> keeps the per-check logs (default: a temp dir).
# Exit:  0 when every guard passes, 1 when any fails.

set -u

here=$(cd "$(dirname "$0")" && pwd)
logs=${LOGS:-$(mktemp -d)}
# Builds of the larger examples overflow a small /tmp; go's temporary
# files go under $HOME unless GOTMPDIR is set.
export GOTMPDIR="${GOTMPDIR:-$HOME/.cache/go-tmp}"
mkdir -p "$GOTMPDIR"
bin="$logs/bin"
mkdir -p "$bin"

# quote <arg...>: print the args on one line, each shell-quoted unless
# it holds only [A-Za-z0-9_@%+=:,./-].
quote() {
	qsep=
	for qa in "$@"; do
		case $qa in
		'' | *[!A-Za-z0-9_@%+=:,./-]*) qa="'$(printf '%s' "$qa" | sed "s/'/'\\\\''/g")'" ;;
		esac
		printf '%s%s' "$qsep" "$qa"
		qsep=' '
	done
	printf '\n'
}

# Each check leaves <guard>.<n>.<kind>.log (its output), .cmd (its
# command line, quoted) and .exit (its exit status) in $logs; generate
# reads them.

# bad <exit> <marker> <cmd...>: the check must exit <exit> and print
# <marker>.
bad() {
	want=$1 marker=$2
	shift 2
	n=$((n + 1))
	base="$logs/$guard.$n.bad"
	log="$base.log"
	quote "$@" >"$base.cmd"
	"$@" >"$log" 2>&1
	got=$?
	echo "$got" >"$base.exit"
	if [ "$got" -ne "$want" ] || ! grep -qF -- "$marker" "$log"; then
		problems="$problems; bad: '$*' exited $got (want $want with '$marker'), see $log"
	fi
}

# good <cmd...>: the check must exit 0.
good() {
	n=$((n + 1))
	base="$logs/$guard.$n.good"
	log="$base.log"
	quote "$@" >"$base.cmd"
	"$@" >"$log" 2>&1
	got=$?
	echo "$got" >"$base.exit"
	if [ "$got" -ne 0 ]; then
		problems="$problems; good: '$*' exited non-zero, see $log"
	fi
}

# build <cmd> [<dir>]: build <dir> (default ./cmd/<cmd>) into the bin
# dir as <cmd>.
build() {
	src=${2:-./cmd/$1}
	n=$((n + 1))
	base="$logs/$guard.$n.build"
	log="$base.log"
	quote go build -o "$bin/$1" "$src" >"$base.cmd"
	go build -o "$bin/$1" "$src" >"$log" 2>&1
	got=$?
	echo "$got" >"$base.exit"
	if [ "$got" -ne 0 ]; then
		problems="$problems; build of $src failed, see $log"
		return 1
	fi
}

# analyzer <cmd> <marker>: a go/analysis singlechecker; its own tests
# pass, it exits 3 with findings on bad/ and 0 on good/.
analyzer() {
	good go test ./analyzer/...
	build "$1" || return
	bad 3 "$2" "$bin/$1" ./bad/...
	good "$bin/$1" ./good/...
}

# lint <marker>: golangci-lint with the guard's own .golangci.yml.
# --allow-parallel-runners: two guards run at a time and golangci-lint
# otherwise refuses to start beside another run.
lint() {
	bad 1 "$1" golangci-lint run --allow-parallel-runners ./bad/...
	good golangci-lint run --allow-parallel-runners ./good/...
}

g_baseline() {
	bad 1 'FAIL' ./check.sh ./bad
	good ./check.sh ./good
}
g_bb_file_header() { analyzer bb-file-header '(bb-file-header)'; }
g_bb_suite_require() {
	good go test ./bbsuiterequire/...
	build bb-suite-require || return
	bad 3 'not s.Assert()' "$bin/bb-suite-require" ./bad/...
	bad 3 'behaves like assert' "$bin/bb-suite-require" ./bad/...
	good "$bin/bb-suite-require" ./good/...
}
g_builders_a() {
	good go test ./builders/...
	bad 1 'b-builders-a' sh check.sh ./bad/...
	bad 1 'b-builders-static-ids' sh check.sh ./bad/...
	good sh check.sh ./good/...
}
g_chan_size() { analyzer chan-size '(chan-size)'; }
g_cleanup_not_defer() {
	analyzer cleanup-not-defer '(test-helper)'
	bad 1 'FAIL' go test ./bad/...
	good go test ./good/...
}
g_cmd_layout() {
	bad 1 'b-cmd-layout' sh check.sh bad
	bad 1 'b-grab-bag-pkg' sh check.sh bad
	good sh check.sh good
	good sh names-test.sh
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
	# Each layout rule has a finding of its own in bad/.
	bad 1 "from list 'production-no-testsetup'" golangci-lint run --allow-parallel-runners ./bad/...
	bad 1 "from list 'testsetup-no-production-import'" golangci-lint run --allow-parallel-runners ./bad/...
	good go test ./good/...
}
g_enum_start() {
	analyzer enum-start '(enum-start)'
	bad 1 'FAIL' go test ./bad/...
	good go test ./good/...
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
	good sh names-test.sh
	bad 1 'goleak: Errors' go test ./bad/...
	good go test ./good/...
}
g_mock_test_t() {
	analyzer mock-test-t '(coord-doubles)'
	good go test ./good/...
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
	bad 1 'FAIL' go test ./bad/...
	good go test ./good/...
}
g_require_in_tests() { analyzer require-in-tests '(test-require)'; }
g_revive() { lint '(revive)'; }
g_ruleguard() {
	good go test ./errwrap/...
	build errwrap || return
	bad 3 'b-errorf-one-w' "$bin/errwrap" ./bad/...
	bad 3 'b-errorf-w-position' "$bin/errwrap" ./bad/...
	bad 3 'b-errmsg-no-failed-to' "$bin/errwrap" ./bad/...
	bad 3 'b-err-text-compare' "$bin/errwrap" ./bad/...
	bad 3 'b-test-time-utc' "$bin/errwrap" ./bad/...
	good "$bin/errwrap" ./good/...
}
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
	bad 1 '(usetesting)' golangci-lint run --allow-parallel-runners ./bad/...
	bad 1 '(containedctx)' golangci-lint run --allow-parallel-runners ./bad/...
	good golangci-lint run --allow-parallel-runners ./good/...
}

# The conv-* guards: checks a project convention unlocks
# (guards/go/catalog.md, "Conventions that unlock guards").
g_conv_agreed_deviation() {
	good go test ./agreeddeviation/...
	build bs-guards-go ../cmd/bs-guards-go || return
	bad 1 'c-pbp-review' "$bin/bs-guards-go" agreed-deviation bad
	good "$bin/bs-guards-go" agreed-deviation good
}
g_conv_bb_real_infra() {
	good go test ./infracheck/...
	build bb-real-infra || return
	bad 1 'c-bb-infra-real' "$bin/bb-real-infra" bad
	# bad/ and good/testdata/shop are modules of their own: the go.mod is
	# part of the example, and the guards' module must not require
	# testcontainers or a database driver. The shop's tests need Docker, so
	# its README runs only go vet and the lint on it.
	good "$bin/bb-real-infra" good/testdata/shop
	bad 1 '(depguard)' sh -c 'cd bad && golangci-lint run --allow-parallel-runners ./...'
	good sh -c 'cd good/testdata/shop && golangci-lint run --allow-parallel-runners ./...'
	good go -C good/testdata/shop vet ./...
}
g_conv_compliance_names() {
	good go test ./...
	bad 1 'has 2 implementations' ./check.sh ./bad/...
	good ./check.sh ./good/...
}
g_conv_conventions_record() {
	good go test ./record/...
	build conventions-record || return
	bad 1 'c-old-forms-review' "$bin/conventions-record" -today 2026-12-15 bad/.bjornstack/conventions.md
	good "$bin/conventions-record" -today 2026-12-15 good/.bjornstack/conventions.md
}
g_conv_cover_script() {
	bad 1 'c-tool-coverage' ./check.sh bad
	good ./check.sh good
	good sh names-test.sh
	good sh cover-test.sh
	good go test -count=1 ./good/...
}
g_conv_ctx_value_packages() { lint '(forbidigo)'; }
g_conv_double_names() {
	analyzer double-names '(v-double-names)'
	good go test ./...
}
g_conv_err_attr() { analyzer conv-err-attr '(log-style)'; }
g_conv_errors_is_as() {
	good go test ./...
	bad 1 'is an error identity that no errors.Is' ./check.sh ./bad/...
	good ./check.sh ./good/...
}
g_conv_event_store_writer() {
	bad 1 '(depguard)' sh check.sh bad
	good sh check.sh good
	good sh names-test.sh
}
g_conv_external_tests() {
	good go test ./...
	bad 1 'only tests reach it' ./check.sh ./bad/...
	good ./check.sh ./good/...
}
g_conv_flag_registry() {
	bad 1 'b-flag-expiry' env TODAY=2026-12-15 sh check.sh bad
	bad 1 'c-flag-test' env TODAY=2026-12-15 sh check.sh bad
	good env TODAY=2026-12-15 sh check.sh good
	good sh names-test.sh
	good go test ./...
}
g_conv_goroutine_groups() {
	analyzer goroutine-groups '(v-goroutine-groups)'
	good go test ./good/...
}
g_conv_identity_documented() { analyzer conv-identity-documented '(doc-comments)'; }
g_conv_option_interface() { analyzer conv-option-interface '(func-options)'; }
g_conv_outside_interface() {
	analyzer outside-interface '(ifaceconsumer)'
	build ifacegrow || return
	bad 1 '(ifacegrow)' "$bin/ifacegrow" -baseline bad/testdata/release -current bad ./...
	good "$bin/ifacegrow" -baseline good/testdata/release -current good ./...
}
g_conv_panic_shape() { analyzer panic-shape 'c-fail-loud'; }
g_conv_pointer_identity() {
	analyzer pointer-identity '(v-pointer-identity)'
	bad 1 '(govet)' golangci-lint run --allow-parallel-runners ./bad/...
	bad 1 '(testifylint)' golangci-lint run --allow-parallel-runners ./bad/...
	good golangci-lint run --allow-parallel-runners ./good/...
}
g_conv_role_directives() {
	analyzer role-directives '(coorddoubles)'
	good go test -count=1 ./good/...
}
g_conv_scrub_shape() {
	analyzer scrub-shape '(v-scrub-shape)'
	lint '(gosec)'
}
g_conv_test_a_builders() { analyzer test-a-builders '(wholevalue)'; }
g_conv_test_scope() {
	bad 1 'c-test-isolation-identity' sh check.sh bad/internal/test
	good sh check.sh good/internal/test
	good sh names-test.sh
	bad 1 'order exists' go test -count=2 ./bad/...
	good go test -count=2 ./good/...
}
g_conv_test_type_method() { analyzer conv-test-type-method '(test-case-names)'; }
g_conv_test_writes() { analyzer test-writes 'c-test-artifacts'; }
g_conv_time_unit_names() { analyzer time-unit-names 'is named for a time'; }
g_conv_xxx_context() { analyzer conv-xxx-context '(ctx-retrofit)'; }

# One guard, in-process. With RUN_ALL_CHILD set (by the parent below)
# print only the ok/FAIL line, no footer.
run_guard() {
	guard=$1
	fn="g_$(echo "$guard" | tr - _)"
	if ! command -v "$fn" >/dev/null 2>&1; then
		echo "FAIL $guard: run-all.sh has no checks for it"
		return 1
	fi
	n=0 problems=''
	cd "$here/$guard" || exit 2
	"$fn"
	if [ -z "$problems" ]; then
		printf 'ok   %-24s %d checks\n' "$guard" "$n"
	else
		printf 'FAIL %-24s%s\n' "$guard" "$problems"
		return 1
	fi
}

if [ -n "${RUN_ALL_CHILD:-}" ]; then
	run_guard "$1"
	exit 0
fi

all=false
if [ "$#" -eq 0 ]; then
	all=true
	set -- $(cd "$here" && for d in */; do [ -d "$d/good" ] && echo "${d%/}"; done)
fi

passed=0 failed=0
if [ "$#" -eq 1 ]; then
	if run_guard "$1"; then passed=1; else failed=1; fi
else
	export LOGS="$logs" RUN_ALL_CHILD=1
	results="$logs/results.txt"
	printf '%s\n' "$@" | xargs -P2 -I{} sh "$0" {} | tee "$results"
	passed=$(grep -c '^ok ' "$results")
	failed=$(grep -c '^FAIL ' "$results")
	# A child that died before printing its line counts as failed.
	failed=$((failed + $# - passed - failed))
fi

# multichecker is not a guard: it combines the analyzers into one binary,
# and its own tests run only with the full list.
if $all; then
	log="$logs/multichecker.test.log"
	cd "$here/cmd/bs-guards-go" || exit 2
	if GOWORK=off go test ./... >"$log" 2>&1; then
		echo "ok   multichecker (tests of the combined analyzer binary)"
	else
		echo "FAIL multichecker: tests fail, see $log"
		failed=$((failed + 1))
	fi
	if sh "$here/check-test.sh" >"$logs/check-test.log" 2>&1; then
		echo "ok   check (exit codes)"
	else
		echo "FAIL check: exit-code test fails, see $logs/check-test.log"
		failed=$((failed + 1))
	fi
	if sh "$here/ci-test.sh" >"$logs/ci-test.log" 2>&1; then
		echo "ok   ci (black-box scenarios)"
	else
		echo "FAIL ci: black-box scenarios fail, see $logs/ci-test.log"
		failed=$((failed + 1))
	fi
	if sh "$here/analysis-findings-test.sh" >"$logs/analysis-findings-test.log" 2>&1; then
		echo "ok   analysis-findings"
	else
		echo "FAIL analysis-findings: test fails, see $logs/analysis-findings-test.log"
		failed=$((failed + 1))
	fi
	if sh "$here/golangci-core/config-test.sh" >"$logs/golangci-core-config-test.log" 2>&1; then
		echo "ok   golangci-lint configs that match the test layout's paths (black-box scenarios)"
	else
		echo "FAIL golangci-lint configs that match the test layout's paths: black-box scenarios fail, see $logs/golangci-core-config-test.log"
		failed=$((failed + 1))
	fi
fi

echo "run-all: $passed passed, $failed failed (logs in $logs)"
[ "$failed" -eq 0 ]
