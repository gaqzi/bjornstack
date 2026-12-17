#!/bin/sh
# cross-check.sh: run every guard over every guard's good/, so a good/
# that another guard flags shows up as a conflict.
#
# Run once, over every good/ at the same time, from this directory
# through the workspace cross-check.work:
#
# - every go/analysis analyzer, as the one multichecker bin/guards
#   (`bin/guards -json`; the analyzer's name is the checker)
# - gofmt -l and go vet, as checker "baseline"
# - go test in three time zones (tz-matrix) and once under -race
#   -shuffle=on -count=2 (shuffle); conv-bb-real-infra's good/test/orders
#   starts Postgres through Docker, so its tests are not run, as its
#   README says
# These are findings of the target "all", since they do not name a guard.
#
# Run per target, each in the target's module over ./good/...:
#
# - golangci-lint with .golangci.yml here, every guard's golangci-lint
#   config merged into one, two targets at a time and without a workspace
# - the script guards cmd-layout, goleak-present, test-sections and go fix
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
# A finding is "<target> <checker>: <message>". A finding that matches a
# line of known-conflicts.txt is a known conflict between two guards,
# recorded in CONFLICTS.md, and is counted but does not fail the run;
# any other finding, or a checker that errors, fails it. An analyzer
# that errors in the multichecker's -json output is a finding
# "all multichecker: analyzer error: ..." that no known conflict matches.
#
# Usage: cross-check.sh [guard...]   (default: every guard with good/)
# Logs:  LOGS=<dir> keeps the logs and the findings (default: a temp dir).
# Exit:  0 when every finding is a known conflict, 1 otherwise.

set -u

here=$(cd "$(dirname "$0")" && pwd)
logs=${LOGS:-$(mktemp -d)}
tools="$logs/tools"
mkdir -p "$tools"
# Builds of the larger examples overflow a small /tmp; go's temporary
# files go under $HOME unless GOTMPDIR is set.
export GOTMPDIR="${GOTMPDIR:-$HOME/.cache/go-tmp}"
mkdir -p "$GOTMPDIR"
known="$here/known-conflicts.txt"
findings="$logs/findings.txt"
: >"$findings"

# The workspace makes every guard's module resolvable from the others,
# for the multichecker build and the runs over every good/. The
# per-target checks do not use it.
work="$here/cross-check.work"

status=0

if [ "$#" -eq 0 ]; then
	set -- $(cd "$here" && for d in */; do [ -d "$d/good" ] && echo "${d%/}"; done)
fi

# Build only what the runs need: the multichecker, and the two tools
# that are not analyzers. Everything else is a script or go run.
build() {
	dir=$1 out=$2 pkg=$3
	name=$(basename "$out")
	if ! (cd "$here/$dir" && GOWORK="$work" go build -o "$out" "$pkg") >"$logs/build.$name.log" 2>&1; then
		echo "FAIL build of $dir/$pkg, see $logs/build.$name.log"
		status=1
		return 1
	fi
}

mkdir -p "$here/bin"
build . "$here/bin/guards" ./multichecker && multichecker=ok
build conv-bb-real-infra "$tools/bb-real-infra" ./cmd/bb-real-infra
build conv-conventions-record "$tools/conventions-record" ./cmd/conventions-record

# record <target> <checker> <findings file>: prefix each finding.
record() {
	sed -e "s#$here/##" -e "s#^#$1 $2: #" "$3" >>"$findings"
}

# classify <target> <checker> <finding-exit> <exit> <log>: exit 0 is
# clean; <finding-exit> means findings (lines holding .go:<line>:, or
# every line when none does); any other exit is an error and is recorded
# as one finding.
classify() {
	target=$1 checker=$2 fexit=$3 got=$4 log=$5
	[ "$got" -eq 0 ] && return
	if [ "$got" -eq "$fexit" ]; then
		if grep -qE '\.go:[0-9]+:' "$log"; then
			grep -E '\.go:[0-9]+:' "$log" >"$log.findings"
		else
			grep -v '^[[:space:]]*$' "$log" >"$log.findings"
		fi
	else
		echo "exited $got, see $log" >"$log.findings"
	fi
	record "$target" "$checker" "$log.findings"
}

# check <target> <checker> <finding-exit> <cmd...>: run cmd in the
# target's module and classify its exit.
check() {
	target=$1 checker=$2 fexit=$3
	shift 3
	log="$logs/$target.$checker.log"
	(cd "$here/$target" && "$@") >"$log" 2>&1
	classify "$target" "$checker" "$fexit" "$?" "$log"
}

# whole <checker> <what> <cmd...>: run cmd here, through the workspace.
# A failing run is one finding of the target "all", "<what>, see <log>".
whole() {
	checker=$1 what=$2
	shift 2
	log="$logs/all.$checker.$(echo "$what" | tr -c 'A-Za-z0-9\n' _).log"
	if ! (cd "$here" && GOWORK="$work" "$@") >"$log" 2>&1; then
		echo "all $checker: $what, see $log" >>"$findings"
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

# A good/ with no Go code (conv-conventions-record holds only a
# conventions file) gets only the conv checks.
gotargets=''
for target in "$@"; do
	[ -n "$(find "$here/$target/good" -name '*.go')" ] && gotargets="$gotargets $target"
done

# golangci-lint, two targets at a time, then classified in order.
for target in $gotargets; do echo "$target"; done |
	xargs -P2 -I{} sh -c 'cd "$1/$2" && GOWORK=off golangci-lint run --allow-parallel-runners -c "$1/.golangci.yml" ./good/... >"$3/$2.golangci-lint.log" 2>&1; echo $? >"$3/$2.golangci-lint.exit"' _ "$here" {} "$logs"
for target in $gotargets; do
	classify "$target" golangci-lint 1 "$(cat "$logs/$target.golangci-lint.exit")" "$logs/$target.golangci-lint.log"
done

for target in "$@"; do
	case " $gotargets " in
	*" $target "*)
		check "$target" cmd-layout 1 sh "$here/cmd-layout/check.sh" good
		check "$target" test-sections 1 sh "$here/test-sections/check.sh" good
		check "$target" goleak-present 1 sh "$here/goleak-present/check.sh" ./good/...
		check "$target" go-fix 1 go fix -diff -atomictypes=false ./good/...
		;;
	esac
	conv "$target"
done
[ -n "$beads" ] && rm -rf "$beads"

# The runs over every good/ at once.
patterns=''
dirs=''
for target in $gotargets; do
	patterns="$patterns ./$target/good/..."
	dirs="$dirs ./$target/good"
done

if [ -n "$patterns" ]; then
	if [ -n "${multichecker:-}" ]; then
		log="$logs/all.multichecker.json"
		if (cd "$here" && GOWORK="$work" "$here/bin/guards" -json $patterns) >"$log" 2>"$log.err"; then
			# An analyzer that errors is a finding no known conflict matches.
			"$here/analysis-findings" "$here" <"$log" >"$log.findings"
			case $? in
			0) ;;
			1) sed -i -e 's/^analyzer error: /all multichecker: analyzer error: /' "$log.findings" ;;
			*) echo "all multichecker: analyzer error: analysis-findings cannot read $log" >>"$log.findings" ;;
			esac
			cat "$log.findings" >>"$findings"
		else
			echo "all multichecker: exited, see $log.err" >>"$findings"
		fi
	fi

	# gofmt -l and go vet.
	# shellcheck disable=SC2086
	(cd "$here" && gofmt -l $dirs) >"$logs/all.baseline.gofmt.log" 2>&1
	if [ -s "$logs/all.baseline.gofmt.log" ]; then
		sed -e "s#^#gofmt would reformat #" "$logs/all.baseline.gofmt.log" >"$logs/all.baseline.gofmt.findings"
		record all baseline "$logs/all.baseline.gofmt.findings"
	fi
	# shellcheck disable=SC2086
	whole baseline "go vet fails" go vet $patterns

	# Tests: every good/ package, but conv-bb-real-infra's good/test/orders.
	pkgs=$(cd "$here" && GOWORK="$work" go list $patterns 2>"$logs/all.go-list.log" | grep -vx 'example.com/guards/conv-bb-real-infra/good/test/orders')
	if [ -z "$pkgs" ]; then
		echo "all baseline: go list found no packages, see $logs/all.go-list.log" >>"$findings"
	else
		# The test cache ignores TZ, so only UTC may be cached.
		# shellcheck disable=SC2086
		{
			whole tz-matrix "tests fail with TZ=UTC" env TZ=UTC go test $pkgs
			whole tz-matrix "tests fail with TZ=Pacific/Auckland" env TZ=Pacific/Auckland go test -count=1 $pkgs
			whole tz-matrix "tests fail with TZ=America/Los_Angeles" env TZ=America/Los_Angeles go test -count=1 $pkgs
			whole shuffle "tests fail" go test -race -shuffle=on -count=2 $pkgs
		}
	fi
fi

# Split the findings into known conflicts and new ones.
patterns="$logs/known.patterns"
grep -v -e '^#' -e '^[[:space:]]*$' "$known" | sed 's/^[^ ]* //' >"$patterns"
grep -vE -f "$patterns" "$findings" >"$logs/new.txt"
for target in "$@" all; do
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
