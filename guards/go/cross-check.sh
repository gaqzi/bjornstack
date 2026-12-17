#!/bin/sh
# cross-check.sh: run every guard over every guard's good/, so a good/
# that another guard flags shows up as a conflict.
#
# The checkers, each run from inside a guard's module over ./good/...:
#
# - golangci-lint with .golangci.yml here, every guard's golangci-lint
#   config merged into one
# - every go/analysis analyzer (a guard's cmd/<name> built on
#   singlechecker or multichecker), built once
# - every script guard: baseline, cmd-layout, goleak-present,
#   test-sections, tz-matrix, paralleltest's shuffle.sh and go fix
# - the conv-* tools and scripts that take any module: bb-real-infra,
#   compliance-names, errors-is-as, cover-script and agreed-deviation
#   everywhere; external-tests where good/ holds a main package,
#   flag-registry where it has a flags package, test-scope where it has
#   a test/ directory, and conventions-record where it has
#   .bjornstack/conventions.md.
#   conv-outside-interface's ifacegrow compares against a module's own
#   release baseline and runs only in run-all.sh. conv-event-store-writer
#   runs through its depguard rule in .golangci.yml.
#
# A finding is "<guard> <checker>: <message>". A finding that matches a
# line of known-conflicts.txt is a known conflict between two guards,
# recorded in CONFLICTS.md, and is counted but does not fail the run;
# any other finding, or a checker that errors, fails it.
#
# Usage: cross-check.sh [guard...]   (default: every guard with good/)
# Logs:  LOGS=<dir> keeps the logs and the findings (default: a temp dir).
# Exit:  0 when every finding is a known conflict, 1 otherwise.

set -u

here=$(cd "$(dirname "$0")" && pwd)
logs=${LOGS:-$(mktemp -d)}
bin="$logs/bin"
tools="$logs/tools"
mkdir -p "$bin" "$tools"
# Builds of the larger examples overflow a small /tmp; go's temporary
# files go under $HOME unless GOTMPDIR is set.
export GOTMPDIR="${GOTMPDIR:-$HOME/.cache/go-tmp}"
mkdir -p "$GOTMPDIR"
known="$here/known-conflicts.txt"
findings="$logs/findings.txt"
: >"$findings"

# The ruleguard rules files import the ruleguard DSL, which golangci-lint
# resolves from the module being linted; the workspace makes it
# resolvable from every guard's module. Only golangci-lint uses it.
work="$here/cross-check.work"

status=0

for cmd in "$here"/*/cmd/*/; do
	guard=${cmd#"$here"/}
	guard=${guard%%/*}
	name=$(basename "$cmd")
	out="$tools/$name"
	grep -qE 'singlechecker|multichecker' "$cmd/main.go" && out="$bin/$name"
	if ! (cd "$here/$guard" && go build -o "$out" "./cmd/$name") >"$logs/build.$name.log" 2>&1; then
		echo "FAIL build of $guard/cmd/$name, see $logs/build.$name.log"
		status=1
	fi
done

# record <target> <checker> <findings file>: prefix each finding.
record() {
	sed -e "s#$here/##" -e "s#^#$1 $2: #" "$3" >>"$findings"
}

# check <target> <checker> <finding-exit> <cmd...>: run cmd in the
# target's module. Exit 0 is clean; <finding-exit> means findings
# (lines holding .go:<line>:, or every line when none does); any other
# exit is an error and is recorded as one finding.
check() {
	target=$1 checker=$2 fexit=$3
	shift 3
	log="$logs/$target.$checker.log"
	(cd "$here/$target" && "$@") >"$log" 2>&1
	got=$?
	[ "$got" -eq 0 ] && return
	if [ "$got" -eq "$fexit" ]; then
		if grep -qE '\.go:[0-9]+:' "$log"; then
			grep -E '\.go:[0-9]+:' "$log" >"$log.findings"
		else
			grep -v '^[[:space:]]*$' "$log" >"$log.findings"
		fi
		record "$target" "$checker" "$log.findings"
	else
		echo "exited $got, see $log" >"$log.findings"
		record "$target" "$checker" "$log.findings"
	fi
}

# whole <target> <checker> <cmd...>: a test-running checker fails as a
# whole.
whole() {
	target=$1 checker=$2
	shift 2
	log="$logs/$target.$checker.log"
	if ! (cd "$here/$target" && "$@") >"$log" 2>&1; then
		echo "$target $checker: tests fail, see $log" >>"$findings"
	fi
}

# conv-agreed-deviation reads its beads from the demo database its
# demo-beads.sh creates; without bd the check is recorded as an error.
beads=$(cd "$here/conv-agreed-deviation" && sh demo-beads.sh 2>/dev/null) || beads=''

# conv <target>: the conv-* checks that apply to the target's good/.
conv() {
	target=$1
	c="$here/conv"
	check "$target" bb-real-infra 1 "$tools/bb-real-infra" good
	check "$target" compliance-names 1 sh "$c-compliance-names/check.sh" ./good/...
	check "$target" errors-is-as 1 sh "$c-errors-is-as/check.sh" ./good/...
	check "$target" cover-script 1 sh "$c-cover-script/check.sh" good
	check "$target" agreed-deviation 1 env LINTERS='enumstart gochecknoglobals' BEADS_DIR="${beads:-/nonexistent}" sh "$c-agreed-deviation/check.sh" good
	if (cd "$here/$target" && go list -f '{{.Name}}' ./good/... 2>/dev/null | grep -qx main); then
		check "$target" external-tests 1 sh "$c-external-tests/check.sh" ./good/...
	fi
	if [ -n "$(find "$here/$target/good" -path '*/flags/*.go' ! -name '*_test.go')" ]; then
		check "$target" flag-registry 1 sh "$c-flag-registry/check.sh" good
	fi
	if [ -d "$here/$target/good/test" ]; then
		check "$target" test-scope 1 sh "$c-test-scope/check.sh" good/test
	fi
	if [ -f "$here/$target/good/.bjornstack/conventions.md" ]; then
		check "$target" conventions-record 1 "$tools/conventions-record" good/.bjornstack/conventions.md
	fi
}

if [ "$#" -eq 0 ]; then
	set -- $(cd "$here" && for d in */; do [ -d "$d/good" ] && echo "${d%/}"; done)
fi

for target in "$@"; do
	# A good/ with no Go code (conv-conventions-record holds only a
	# conventions file) gets only the conv checks.
	if [ -z "$(find "$here/$target/good" -name '*.go')" ]; then
		conv "$target"
		continue
	fi
	check "$target" golangci-lint 1 env GOWORK="$work" golangci-lint run -c "$here/.golangci.yml" ./good/...
	for a in "$bin"/*; do
		check "$target" "$(basename "$a")" 3 "$a" ./good/...
	done
	check "$target" cmd-layout 1 sh "$here/cmd-layout/check.sh" good
	check "$target" test-sections 1 sh "$here/test-sections/check.sh" good
	check "$target" goleak-present 1 sh "$here/goleak-present/check.sh" ./good/...
	check "$target" go-fix 1 go fix -diff -atomictypes=false ./good/...
	if [ "$target" = conv-bb-real-infra ]; then
		# Its good/test/orders starts Postgres through Docker, so its
		# tests are not run, as its README says; vet still is.
		check "$target" vet 1 go vet ./good/...
	else
		whole "$target" baseline sh "$here/baseline/check.sh" ./good
		whole "$target" tz-matrix sh "$here/tz-matrix/check.sh" ./good/...
		whole "$target" shuffle sh "$here/paralleltest/shuffle.sh" ./good/...
	fi
	conv "$target"
done
[ -n "$beads" ] && rm -rf "$beads"

# Split the findings into known conflicts and new ones.
patterns="$logs/known.patterns"
grep -v -e '^#' -e '^[[:space:]]*$' "$known" | sed 's/^[^ ]* //' >"$patterns"
grep -vE -f "$patterns" "$findings" >"$logs/new.txt"
for target in "$@"; do
	new=$(grep -c "^$target " "$logs/new.txt")
	all=$(grep -c "^$target " "$findings")
	if [ "$new" -gt 0 ]; then
		printf 'FAIL %-24s %d new findings, %d known conflicts\n' "$target" "$new" "$((all - new))"
		grep "^$target " "$logs/new.txt" | sed 's/^/     /'
		status=1
	elif [ "$all" -gt 0 ]; then
		printf 'ok   %-24s clean but for %d known conflicts\n' "$target" "$all"
	else
		printf 'ok   %-24s clean\n' "$target"
	fi
done

# Each known conflict, with how many findings it holds back.
grep -v -e '^#' -e '^[[:space:]]*$' "$known" | while read -r id pattern; do
	printf 'known %-4s %d findings\n' "$id" "$(grep -cE -- "$pattern" "$findings")"
done

echo "cross-check: findings in $findings"
exit "$status"
