#!/bin/sh
# check-test.sh: contract test of `bs-guards-go check`.
#
#   0  every guard check runs is clean
#   1  a guard has findings
#   2  a tool, its config or the build fails: golangci-lint is not on
#      PATH, golangci-lint cannot load its config, or a package does
#      not type-check
#
# The test builds bs-guards-go once and runs its check subcommand in
# throwaway modules under $TMPDIR; GUARDS_CONFIG injects a broken
# config without editing the repo. It also runs -help, which is to name
# the commands. A last group installs the binary the
# way a project does, as a `tool` directive that resolves to this
# checkout, and runs `go tool bs-guards-go check` with no network.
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

bin="$work/bs-guards-go"
if ! (cd "$here" && GOWORK=off go build -o "$bin" ./cmd/bs-guards-go); then
	echo "FAIL build bs-guards-go"
	exit 1
fi

finding_line='tiny.go:6:9: channel buffer is not 0 or 1: add a comment on how the size was chosen and what writers do when it is full (chan-size)'

# A PATH that holds go and nothing else, so golangci-lint is not on it.
nolint="$work/nolint-bin"
mkdir -p "$nolint"
ln -s "$(command -v go)" "$nolint/go"

# project <name> <file body...>: a one-package module `go 1.27` without
# dependencies; the body comes from stdin. Prints its directory.
project() {
	dir="$work/$1"
	mkdir -p "$dir"
	printf 'module example.com/tiny\n\ngo 1.27\n' >"$dir/go.mod"
	cat >"$dir/tiny.go"
	echo "$dir"
}

# scenario <name> <want> <dir> <cmd> [VAR=value...]: run <cmd> in <dir>.
# Leaves stdout in $out and stderr in $err for contains.
scenario() {
	name=$1 want=$2 dir=$3 cmd=$4
	shift 4
	(cd "$dir" && env "$@" sh -c "$cmd" >"$work/stdout" 2>"$work/stderr")
	got=$?
	out=$(cat "$work/stdout")
	err=$(cat "$work/stderr")
	if [ "$got" -eq "$want" ]; then
		echo "ok $name"
	else
		echo "FAIL $name: exit $got (want $want)"
		{ echo "$out"; echo "$err"; } | tail -n 15
		status=1
	fi
}

# has_line <name> <text> <line>: pass when <text> holds <line> as a whole line.
has_line() {
	if printf '%s\n' "$2" | grep -qxF -- "$3"; then
		echo "ok $1"
	else
		echo "FAIL $1: want output to hold the line: $3"
		echo "$2" | tail -n 15
		status=1
	fi
}

# contains <name> <text> <needle>: pass when <text> holds <needle>.
contains() {
	case $2 in
	*"$3"*) echo "ok $1" ;;
	*)
		echo "FAIL $1: want output to contain: $3"
		echo "$2" | tail -n 15
		status=1
		;;
	esac
}

# lacks <name> <text> <needle>: pass when <text> does not hold <needle>.
lacks() {
	case $2 in
	*"$3"*)
		echo "FAIL $1: want output to lack: $3"
		echo "$2" | tail -n 15
		status=1
		;;
	*) echo "ok $1" ;;
	esac
}

# matches <name> <text> <regexp>: pass when a line of <text> matches the
# extended regular expression <regexp>.
matches() {
	if printf '%s\n' "$2" | grep -qE -- "$3"; then
		echo "ok $1"
	else
		echo "FAIL $1: want a line matching: $3"
		echo "$2" | tail -n 15
		status=1
	fi
}

# count_lines <name> <text> <want> <pattern>: pass when <text> holds
# exactly <want> lines that contain the fixed string <pattern>.
count_lines() {
	got=$(printf '%s\n' "$2" | grep -cF -- "$4")
	if [ "$got" -eq "$3" ]; then
		echo "ok $1"
	else
		echo "FAIL $1: want $3 lines containing: $4 (got $got)"
		echo "$2" | tail -n 15
		status=1
	fi
}

# only_lines <name> <text> <pattern> <want>: pass when the lines of
# <text> that contain the fixed string <pattern> are exactly <want>, in
# any order.
only_lines() {
	got=$(printf '%s\n' "$2" | grep -F -- "$3" | LC_ALL=C sort)
	if [ "$got" = "$4" ]; then
		echo "ok $1"
	else
		echo "FAIL $1: want exactly these lines:"
		echo "$4"
		echo "got:"
		echo "$got"
		status=1
	fi
}

# headers <name> <want>: pass when the "== " lines of $out are exactly
# <want>, in this order.
headers() {
	got=$(printf '%s\n' "$out" | grep '^== ')
	if [ "$got" = "$2" ]; then
		echo "ok $1"
	else
		echo "FAIL $1: want exactly these lines, in this order:"
		echo "$2"
		echo "got:"
		echo "$got"
		status=1
	fi
}

# section <name>: the part of $out under the "== <name>" line, up to the
# next "== " line.
section() {
	printf '%s\n' "$out" | awk -v header="== $1" '/^== /{ on = ($0 == header); next } on'
}

# empty_section <name> <guard>: pass when $out holds the "== <guard>" line
# with nothing under it.
empty_section() {
	has_line "$1: the guard ran" "$out" "== $2"
	body=$(section "$2")
	if [ -z "$body" ]; then
		echo "ok $1"
	else
		echo "FAIL $1: want nothing under == $2, got:"
		echo "$body" | tail -n 15
		status=1
	fi
}

# agreed <dir> <name>...: write <dir>'s conventions record with a
# deviation entry for each <name>.
agreed() {
	dir=$1
	shift
	mkdir -p "$dir/.bjornstack"
	for name in "$@"; do
		printf -- '- deviation: %s\n  packages: .\n  why: the code needs it\n  trigger: the code changes\n  review-by: 2099-01-01\n\n' "$name"
	done >"$dir/.bjornstack/conventions.md"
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
	return make(chan int, 2)
}
GO
)

syntax=$(project syntax <<'GO'
package tiny

func Broken( {
GO
)

# enum_project <name> <comment>: a zero-first enum whose first spec
# carries <comment>.
enum_project() {
	project "$1" <<GO
// Package tiny is a throwaway package.
package tiny

// Status is where a job stands.
type Status int

// The statuses; the first is the unset state.
const (
	Unset Status = iota $2
	Active
	Done
)
GO
}

bare_enum=$(enum_project enum-bare '')
nolinted_enum=$(enum_project enum-nolint '//nolint:enumstart // zero is the unset state (agreed enum-zero-unset)')
agreed "$nolinted_enum" enum-zero-unset

# The zero member is gone and its nolint stayed behind.
stale_enum=$(project enum-stale <<'GO'
// Package tiny is a throwaway package.
package tiny

// Status is where a job stands.
type Status int

// The statuses.
const (
	Active Status = iota + 1 //nolint:enumstart // zero is the unset state (agreed enum-zero-unset)
	Done
)
GO
)
stale_line='tiny\.go:9:[0-9]+: //nolint:enumstart silences nothing'

printf 'linters: [\n' >"$work/broken.yml"

scenario "-help exits 0" 0 "$clean" '"$BIN" -help' "BIN=$bin"
matches "-help names check on stdout" "$out" '^[[:space:]]*(bs-guards-go )?check[[:space:]]'
matches "-help names ci on stdout" "$out" '^[[:space:]]*(bs-guards-go )?ci[[:space:]]'
scenario "clean package exits 0" 0 "$clean" '"$BIN" check' "BIN=$bin"
scenario "a vet finding exits 1" 1 "$finding" '"$BIN" check' "BIN=$bin"
has_line "the finding is chan-size's line with its position" "$out" "$finding_line"
scenario "a zero-first enum exits 1" 1 "$bare_enum" '"$BIN" check' "BIN=$bin"
contains "the enumstart finding is reported" "$out" "enum Status starts at zero"
scenario "a zero-first enum with a nolint naming enumstart exits 0" 0 "$nolinted_enum" '"$BIN" check' "BIN=$bin"
scenario "a nolint naming enumstart where it finds nothing exits 1" 1 "$stale_enum" '"$BIN" check' "BIN=$bin"
matches "check reports the stale nolint at its line" "$out" "^$stale_line"
# The multichecker exits 3 on findings and writes them to stderr.
scenario "the multichecker fails on a stale nolint" 3 "$stale_enum" '"$BIN" ./...' "BIN=$bin"
matches "the multichecker reports the stale nolint at its line" "$err" "/$stale_line"
scenario "the multichecker passes a nolint that silences a finding" 0 "$nolinted_enum" '"$BIN" ./...' "BIN=$bin"

# The multichecker also makes a pass without a package's in-package
# test files; go vet, and so check, reports on the pass with them. The
# FetchContext that export_test.go declares is what ctxretrofit finds
# Fetch beside, so the nolint silences a finding only with that file.
test_only=$(project nolint-test-only <<'GO'
// Package tiny is a throwaway package.
package tiny

// Fetch returns one.
func Fetch() int { return 1 } //nolint:ctxretrofit // callers outside this module (agreed fetch-ctx)
GO
)
cat >"$test_only/export_test.go" <<'GO'
package tiny //nolint:testpackage // reaches into the package (agreed export-test)

import "context"

// FetchContext returns one.
func FetchContext(context.Context) int { return 1 }
GO
agreed "$test_only" fetch-ctx export-test

# A stale nolint beside in-package tests, and beside only an external
# test package.
stale_internal="$work/enum-stale-internal"
cp -r "$stale_enum" "$stale_internal"
printf '%s\n' 'package tiny //nolint:testpackage // reaches into the package (agreed export-test)' >"$stale_internal/tiny_test.go"
stale_external="$work/enum-stale-external"
cp -r "$stale_enum" "$stale_external"
printf 'package tiny_test\n' >"$stale_external/tiny_test.go"

scenario "check passes a nolint whose finding needs the in-package tests" 0 "$test_only" '"$BIN" check' "BIN=$bin"
scenario "the multichecker passes a nolint whose finding needs the in-package tests" 0 "$test_only" '"$BIN" ./...' "BIN=$bin"
scenario "check fails on a stale nolint beside in-package tests" 1 "$stale_internal" '"$BIN" check' "BIN=$bin"
matches "check reports the stale nolint beside in-package tests" "$out" "^$stale_line"
scenario "the multichecker fails on a stale nolint beside in-package tests" 3 "$stale_internal" '"$BIN" ./...' "BIN=$bin"
matches "the multichecker reports the stale nolint beside in-package tests" "$err" "/$stale_line"
scenario "the multichecker fails on a stale nolint beside an external test package" 3 "$stale_external" '"$BIN" ./...' "BIN=$bin"
matches "the multichecker reports the stale nolint beside an external test package" "$err" "/$stale_line"

# The same in-package test file behind a build tag the run sets.
test_tagged="$work/nolint-test-tagged"
cp -r "$test_only" "$test_tagged"
{ printf '//go:build integration\n\n'; cat "$test_only/export_test.go"; } >"$test_tagged/export_test.go"

scenario "check passes a nolint whose finding needs a tagged test file" 0 "$test_tagged" '"$BIN" check' "BIN=$bin" GOFLAGS=-tags=integration
scenario "the multichecker passes a nolint whose finding needs a tagged test file" 0 "$test_tagged" '"$BIN" ./...' "BIN=$bin" GOFLAGS=-tags=integration
# Without the tag the run does not build that file, so the nolint is stale.
tagged_line='tiny\.go:5:[0-9]+: //nolint:ctxretrofit silences nothing'
scenario "check fails on a nolint whose finding needs a test file the run leaves out" 1 "$test_tagged" '"$BIN" check' "BIN=$bin"
matches "check reports the nolint beside a left-out test file" "$out" "^$tagged_line"
scenario "the multichecker fails on a nolint whose finding needs a test file the run leaves out" 3 "$test_tagged" '"$BIN" ./...' "BIN=$bin"
matches "the multichecker reports the nolint beside a left-out test file" "$err" "/$tagged_line"

# The only non-test file imports "C", so the files a pass holds are the
# ones cgo generated, outside the directory that has the test file.
test_cgo="$work/nolint-test-cgo"
cp -r "$test_only" "$test_cgo"
cat >"$test_cgo/tiny.go" <<'GO'
// Package tiny is a throwaway package.
package tiny

import "C"

// Fetch returns one.
func Fetch() int { return 1 } //nolint:ctxretrofit // callers outside this module (agreed fetch-ctx)
GO

scenario "check passes a cgo file's nolint whose finding needs the in-package tests" 0 "$test_cgo" '"$BIN" check' "BIN=$bin" CGO_ENABLED=1
scenario "the multichecker passes a cgo file's nolint whose finding needs the in-package tests" 0 "$test_cgo" '"$BIN" ./...' "BIN=$bin" CGO_ENABLED=1

# A line directive names a file in a directory that does not exist, as
# generated code does for its absent source. The second check reads go
# vet's cache.
line_directive=$(project nolint-line-directive <<'GO'
// Package tiny is a throwaway package.
//
//line gen/y.y:1
package tiny

// Status is where a job stands.
type Status int

// The statuses.
const (
	Active Status = iota + 1 //nolint:enumstart // zero is the unset state (agreed enum-zero-unset)
	Done
)
GO
)
cat >"$line_directive/make.go" <<'GO'
package tiny

// Make returns a channel.
func Make() chan int {
	return make(chan int, 2)
}
GO

for run in first second; do
	scenario "the $run check of a package with a line directive exits 1" 1 "$line_directive" '"$BIN" check' "BIN=$bin"
	matches "the $run check reports the stale nolint under a line directive" "$out" 'gen/y\.y:8(:[0-9]+)?: //nolint:enumstart silences nothing'
	matches "the $run check reports the finding in the other file" "$out" '^make\.go:5:[0-9]+: channel buffer is not 0 or 1'
done
scenario "a broken golangci-lint config exits 2" 2 "$clean" '"$BIN" check' "BIN=$bin" "GUARDS_CONFIG=$work/broken.yml"
scenario "a package that does not type-check exits 2" 2 "$syntax" '"$BIN" check' "BIN=$bin"
scenario "golangci-lint missing from PATH exits 2" 2 "$clean" 'env PATH="$NOLINT" "$BIN" check' "BIN=$bin" "NOLINT=$nolint"
contains "the missing golangci-lint is named on stderr" "$err" "golangci-lint"
lacks "without golangci-lint check runs no guard" "$out" "== "

# golangci-lint shows at most 3 findings with the same text and 50 per
# linter unless the config lifts both caps.
same_text=$(project same-text <<'GO'
// Package tiny is a throwaway package.
package tiny

import "os"

// A opens a file and defers its Close.
func A() {
	f, _ := os.Open("a")
	defer f.Close()
}

// B opens a file and defers its Close.
func B() {
	f, _ := os.Open("b")
	defer f.Close()
}

// C opens a file and defers its Close.
func C() {
	f, _ := os.Open("c")
	defer f.Close()
}

// D opens a file and defers its Close.
func D() {
	f, _ := os.Open("d")
	defer f.Close()
}

// E opens a file and defers its Close.
func E() {
	f, _ := os.Open("e")
	defer f.Close()
}
GO
)

many_texts=$(
	{
		printf '// Package tiny is a throwaway package.\npackage tiny\n\n'
		printf '// T has methods that return an error.\ntype T struct{}\n\n'
		i=1
		while [ "$i" -le 60 ]; do
			printf '// M%d returns an error.\nfunc (T) M%d() error { return nil }\n\n' "$i" "$i"
			i=$((i + 1))
		done
		printf '// Run calls every method and drops each error.\nfunc Run(t T) {\n'
		i=1
		while [ "$i" -le 60 ]; do
			printf '\tt.M%d()\n' "$i"
			i=$((i + 1))
		done
		printf '}\n'
	} | project many-texts
)

scenario "five findings with the same text exit 1" 1 "$same_text" '"$BIN" check' "BIN=$bin"
count_lines "all five same-text errcheck findings are shown" "$out" 5 'Error return value of `f.Close` is not checked (errcheck)'
scenario "sixty errcheck findings exit 1" 1 "$many_texts" '"$BIN" check' "BIN=$bin"
count_lines "all sixty errcheck findings are shown" "$out" 60 '(errcheck)'

# installed <name> <dir>: copy <dir>'s files into a tidy module that has
# the tool directive and a replace that points at this checkout, with no
# network. Prints its directory.
mod=github.com/gaqzi/bjornstack/guards/go
installed() {
	dir="$work/installed-$1"
	mkdir -p "$dir"
	(cd "$2" && tar cf - .) | (cd "$dir" && tar xf -)
	(
		cd "$dir" &&
			export GOWORK=off GOPROXY=off GOFLAGS=-mod=mod &&
			go mod edit -replace "$mod=$here" &&
			go get -tool "$mod/cmd/bs-guards-go" &&
			go mod tidy &&
			go mod tidy -diff
	) >"$work/install.log" 2>&1 || {
		echo "FAIL install bs-guards-go as a tool in $1"
		tail -n 15 "$work/install.log"
		status=1
	}
	echo "$dir"
}

i_clean=$(installed clean "$clean")
i_finding=$(installed finding "$finding")
i_nolint=$(installed nolint "$clean")

tool='go tool bs-guards-go check ./...'
scenario "installed: clean package exits 0" 0 "$i_clean" "$tool" GOWORK=off GOPROXY=off GOFLAGS=-mod=mod
scenario "installed: a vet finding exits 1" 1 "$i_finding" "$tool" GOWORK=off GOPROXY=off GOFLAGS=-mod=mod
has_line "installed: the finding is chan-size's line with its position" "$out" "$finding_line"
scenario "installed: golangci-lint missing from PATH exits 2" 2 "$i_nolint" "env PATH=\"\$NOLINT\" go tool bs-guards-go check ./..." GOWORK=off GOPROXY=off GOFLAGS=-mod=mod CGO_ENABLED=0 GOTOOLCHAIN=local "NOLINT=$nolint"
contains "installed: the missing golangci-lint is named on stderr" "$err" "golangci-lint"
lacks "installed: without golangci-lint check runs no guard" "$out" "== "

# The install adds only what the tool needs: the example module that
# conv-bb-real-infra ships must not put its test dependencies into the
# module graph of a project that installs the tool.
scenario "installed: go list -m all succeeds" 0 "$i_clean" 'go list -m all' GOWORK=off GOPROXY=off GOFLAGS=-mod=mod
lacks "installed: the module graph has no testcontainers" "$out" "testcontainers"
lacks "installed: the module graph has no moby" "$out" "moby"
lacks "installed: the module graph has no otel" "$out" "otel"

# A discarded Close: errcheck reports a bare defer on a read-side value,
# and the explicit `_ = x.Close()` passes; defer-close-written reports
# any discarded Close on a file the function opened for writing. Each
# case is its own module whose only content is the function; the close
# is on line 12 (lines 12 to 14 for a closure over three lines).
#
# close_project <name> <import> <opener> <value> <close>: <close> may
# span lines.
close_project() {
	project "$1" <<GO
// Package tiny is a throwaway package.
package tiny

import "$2"

// Use opens its argument and closes it.
func Use(p string) error {
	$4, err := $3
	if err != nil {
		return err
	}
	$5
	return nil
}
GO
}

errcheck_close='Error return value of `f.Close` is not checked (errcheck)'
errcheck_body='Error return value of `resp.Body.Close` is not checked (errcheck)'
written_tail='discards the error of closing a file opened with os.Create: close it on the success path and return the error (err-check)'

c_open_bare=$(close_project close-open-bare os 'os.Open(p)' f 'defer f.Close()')
c_get_bare=$(close_project close-get-bare net/http 'http.Get(p)' resp 'defer resp.Body.Close()')
c_create_closure=$(close_project close-create-closure os 'os.Create(p)' w 'defer func() { _ = w.Close() }()')
c_create_blank=$(close_project close-create-blank os 'os.Create(p)' w '_ = w.Close()')
c_create_stmt=$(close_project close-create-stmt os 'os.Create(p)' w 'w.Close()')
c_create_defer=$(close_project close-create-defer os 'os.Create(p)' w 'defer w.Close()')

scenario "a bare defer Close on an os.Open file is reported" 1 "$c_open_bare" '"$BIN" check' "BIN=$bin"
contains "the bare defer f.Close is an errcheck finding" "$out" "$errcheck_close"
scenario "a bare defer Close on a response body is reported" 1 "$c_get_bare" '"$BIN" check' "BIN=$bin"
contains "the bare defer resp.Body.Close is an errcheck finding" "$out" "$errcheck_body"
scenario "an explicit discard on an os.Create file in a closure is reported" 1 "$c_create_closure" '"$BIN" check' "BIN=$bin"
contains "the closure's _ = w.Close() is a defer-close-written finding" "$out" "tiny.go:12:17: _ = w.Close() $written_tail"
scenario "an explicit discard on an os.Create file is reported" 1 "$c_create_blank" '"$BIN" check' "BIN=$bin"
contains "the _ = w.Close() is a defer-close-written finding" "$out" "tiny.go:12:2: _ = w.Close() $written_tail"
scenario "a Close statement on an os.Create file is reported" 1 "$c_create_stmt" '"$BIN" check' "BIN=$bin"
contains "the w.Close() statement is a defer-close-written finding" "$out" "tiny.go:12:2: w.Close() $written_tail"
scenario "a bare defer Close on an os.Create file is reported" 1 "$c_create_defer" '"$BIN" check' "BIN=$bin"
contains "the defer w.Close() is a defer-close-written finding" "$out" "tiny.go:12:2: defer w.Close() $written_tail"

p_open_closure=$(close_project close-open-closure os 'os.Open(p)' f 'defer func() { _ = f.Close() }()')
p_open_multiline=$(close_project close-open-multiline os 'os.Open(p)' f 'defer func() {
		_ = f.Close()
	}()')
p_open_blank=$(close_project close-open-blank os 'os.Open(p)' f '_ = f.Close()')
p_get_closure=$(close_project close-get-closure net/http 'http.Get(p)' resp 'defer func() { _ = resp.Body.Close() }()')

# on_close_lines <name> <text> <first> <last>: pass when no finding sits
# on a line from <first> to <last> of tiny.go.
on_close_lines() {
	n=$3
	while [ "$n" -le "$4" ]; do
		lacks "$1 (tiny.go line $n)" "$2" "tiny.go:$n:"
		n=$((n + 1))
	done
}

scenario "an explicit discard of an os.Open file's Close exits 0" 0 "$p_open_closure" '"$BIN" check' "BIN=$bin"
on_close_lines "an explicit discard in a closure passes" "$out" 12 12
scenario "an explicit discard in a three-line closure exits 0" 0 "$p_open_multiline" '"$BIN" check' "BIN=$bin"
on_close_lines "an explicit discard in a three-line closure passes" "$out" 12 14
scenario "an explicit discard statement on an os.Open file exits 0" 0 "$p_open_blank" '"$BIN" check' "BIN=$bin"
on_close_lines "an explicit discard statement passes" "$out" 12 12
scenario "an explicit discard of a response body's Close exits 0" 0 "$p_get_closure" '"$BIN" check' "BIN=$bin"
on_close_lines "an explicit discard of a response body passes" "$out" 12 12

# The same discard as a test's cleanup, whatever Cleanup is called on.
p_cleanup_oneline=$(project cleanup-oneline <<'GO'
// Package tiny is a throwaway package.
package tiny

import (
	"os"
	"testing"
)

type suite struct{ tb testing.TB }

// T returns the running test.
func (s suite) T() testing.TB { return s.tb }

// UseT closes its file when the test ends.
func UseT(t *testing.T, p string) {
	t.Helper()
	f, err := os.Open(p)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = f.Close() })
}

// UseB closes its file when the benchmark ends.
func UseB(b *testing.B, p string) {
	b.Helper()
	f, err := os.Open(p)
	if err != nil {
		b.Fatal(err)
	}
	b.Cleanup(func() { _ = f.Close() })
}

// UseTB closes its file when the test ends.
func UseTB(tb testing.TB, p string) {
	tb.Helper()
	f, err := os.Open(p)
	if err != nil {
		tb.Fatal(err)
	}
	tb.Cleanup(func() { _ = f.Close() })
}

// Use closes its file when the suite's test ends.
func (s suite) Use(p string) {
	s.T().Helper()
	f, err := os.Open(p)
	if err != nil {
		s.T().Fatal(err)
	}
	s.T().Cleanup(func() { _ = f.Close() })
}
GO
)

# cleanup_project <name> <opener> <cleanup>: a helper that opens a file
# and registers <cleanup>, which starts on line 16 of tiny.go.
cleanup_project() {
	project "$1" <<GO
// Package tiny is a throwaway package.
package tiny

import (
	"os"
	"testing"
)

// Use opens its argument and closes it when the test ends.
func Use(t *testing.T, p string) {
	t.Helper()
	f, err := $2
	if err != nil {
		t.Fatal(err)
	}
	$3
}
GO
}

p_cleanup_multiline=$(cleanup_project cleanup-multiline 'os.Open(p)' 't.Cleanup(func() {
		_ = f.Close()
	})')
c_cleanup_bare=$(cleanup_project cleanup-bare 'os.Open(p)' 't.Cleanup(func() { f.Close() })')
c_cleanup_bare_multiline=$(cleanup_project cleanup-bare-multiline 'os.Open(p)' 't.Cleanup(func() {
		f.Close()
	})')
c_cleanup_create=$(cleanup_project cleanup-create 'os.Create(p)' 't.Cleanup(func() { _ = f.Close() })')

scenario "a one-line t.Cleanup discard of an os.Open file's Close exits 0" 0 "$p_cleanup_oneline" '"$BIN" check' "BIN=$bin"
lacks "a one-line Cleanup discard passes on t, b, tb and s.T()" "$out" "$errcheck_close"
scenario "a three-line t.Cleanup discard of an os.Open file's Close exits 0" 0 "$p_cleanup_multiline" '"$BIN" check' "BIN=$bin"
on_close_lines "a three-line Cleanup discard passes" "$out" 16 18
scenario "a bare Close in a one-line t.Cleanup is reported" 1 "$c_cleanup_bare" '"$BIN" check' "BIN=$bin"
contains "the one-line Cleanup's bare f.Close is an errcheck finding" "$out" "$errcheck_close"
scenario "a bare Close in a three-line t.Cleanup is reported" 1 "$c_cleanup_bare_multiline" '"$BIN" check' "BIN=$bin"
contains "the three-line Cleanup's bare f.Close is an errcheck finding" "$out" "$errcheck_close"
scenario "a one-line t.Cleanup discard on an os.Create file is reported" 1 "$c_cleanup_create" '"$BIN" check' "BIN=$bin"
contains "the Cleanup's _ = f.Close() is a defer-close-written finding" "$out" "tiny.go:16:21: _ = f.Close() $written_tail"

remove=$(project remove-blank <<'GO'
// Package tiny is a throwaway package.
package tiny

import "os"

// Drop removes p and ignores the result.
func Drop(p string) {
	_ = os.Remove(p)
}
GO
)

scenario "a discarded os.Remove error exits 1" 1 "$remove" '"$BIN" check' "BIN=$bin"
contains "the _ = os.Remove is still an errcheck finding" "$out" 'Error return value of `os.Remove` is not checked (errcheck)'

# edgeverb under go vet, which hands a pass the package facts of its
# direct imports only. The edge gets *order.ConflictError through svc
# and does not import order, so no fact says which module declares it:
# it is this module's and %w passes. The v2 and tools modules sit below
# the project's module path and are imported directly, so their
# identities stay another module's.
edgemod="$work/edge-modules"
mkdir -p "$edgemod/edge" "$edgemod/order" "$edgemod/svc" "$edgemod/v2" "$edgemod/tools"
cat >"$edgemod/go.mod" <<'MOD'
module example.com/shop

go 1.27

require (
	example.com/shop/tools v0.0.0
	example.com/shop/v2 v2.0.0
)

replace (
	example.com/shop/tools => ./tools
	example.com/shop/v2 => ./v2
)
MOD
printf 'module example.com/shop/v2\n\ngo 1.27\n' >"$edgemod/v2/go.mod"
printf 'module example.com/shop/tools\n\ngo 1.27\n' >"$edgemod/tools/go.mod"

# identities <dir> <package>: a package with a sentinel and an error type.
identities() {
	cat >"$1/$2.go" <<GO
// Package $2 declares error identities.
package $2

import "errors"

// ErrGone is a sentinel.
var ErrGone = errors.New("gone")

// ConflictError is an error type.
type ConflictError struct{}

// Error says what conflicted.
func (*ConflictError) Error() string { return "conflict" }

// Conflict returns a ConflictError.
func Conflict() *ConflictError { return &ConflictError{} }
GO
}

identities "$edgemod/order" order
identities "$edgemod/v2" shop
identities "$edgemod/tools" tools
cat >"$edgemod/svc/svc.go" <<'GO'
// Package svc hands on order's errors.
package svc

import "example.com/shop/order"

// Conflict returns order's ConflictError.
func Conflict() *order.ConflictError { return order.Conflict() }
GO
cat >"$edgemod/edge/edge.go" <<'GO'
// Package edge reads from the file system.
//
//bs:edge
package edge

import (
	"fmt"
	"os"

	"example.com/shop/svc"
	"example.com/shop/tools"
	shop "example.com/shop/v2"
)

// Outside wraps an os error.
func Outside() error {
	_, err := os.ReadFile("orders")
	return fmt.Errorf("get: %w", err)
}

// Indirect wraps a type of a package this one does not import.
func Indirect() error {
	return fmt.Errorf("get: %w", svc.Conflict())
}

// MajorSentinel wraps a sentinel of the v2 module.
func MajorSentinel() error {
	return fmt.Errorf("get: %w", shop.ErrGone)
}

// MajorType wraps a type of the v2 module.
func MajorType() error {
	return fmt.Errorf("get: %w", shop.Conflict())
}

// NestedSentinel wraps a sentinel of the tools module.
func NestedSentinel() error {
	return fmt.Errorf("get: %w", tools.ErrGone)
}

// NestedType wraps a type of the tools module.
func NestedType() error {
	return fmt.Errorf("get: %w", tools.Conflict())
}
GO

wrapped='error wrapped with %w in a //bs:edge package: translate it with %v, unless it is a ctx error, an error identity this module declares or a caller-supplied collaborator'"'"'s (edgeverb)'
# The os error, then the v2 and tools sentinels and types. Line 23, the
# type reached through svc, is absent.
edge_want="edge/edge.go:18:31: $wrapped
edge/edge.go:28:31: $wrapped
edge/edge.go:33:31: $wrapped
edge/edge.go:38:31: $wrapped
edge/edge.go:43:31: $wrapped"

scenario "an edge wrapping other modules' errors exits 1" 1 "$edgemod" '"$BIN" check ./...' "BIN=$bin" GOWORK=off GOPROXY=off
only_lines "edgeverb reports the os error and the nested modules' identities, not the type reached through svc" "$out" '(edgeverb)' "$edge_want"

# The shipped import rules name the project's own module. shop is a
# project example.com/shop with the layout they know: black-box tests in
# internal/test, their helpers in internal/testsetup, builders in
# internal/testsetup/a. Every file imports one package and calls its
# Use. testify, shop-tools and the sqlite driver are local stubs.
#
# stub <dir> <module> <package>: a module holding one function, Use.
stub() {
	mkdir -p "$1"
	printf 'module %s\n\ngo 1.27\n' "$2" >"$1/go.mod"
	printf '// Package %s is a stub.\npackage %s\n\n// Use does nothing.\nfunc Use() {}\n' "$3" "$3" >"$1/$3.go"
}

# source_file <path> <package> <imported package> <import spec>: a file
# of <package> that imports <import spec> and calls <imported
# package>.Use.
source_file() {
	mkdir -p "$(dirname "$shop/$1")"
	printf 'package %s\n\nimport %s\n\nfunc init() { %s.Use() }\n' "$2" "$4" "$3" >"$shop/$1"
}

# uses <file> <name> <package> <import spec>:
# internal/test/<file>_test.go, a black-box test TestShop_<name> that
# imports <import spec> and calls <package>.Use.
uses() {
	printf '// The shop cases are all here: each file imports one package.\n\npackage test_test\n\nimport (\n\t"testing"\n\n\t%s\n)\n\nfunc TestShop_%s(t *testing.T) {\n\tt.Parallel()\n\n\t%s.Use()\n}\n' "$4" "$2" "$3" >"$shop/internal/test/$1_test.go"
}

# package_file <path> <package> <comment>: a package holding Use.
package_file() {
	mkdir -p "$(dirname "$shop/$1")"
	printf '// Package %s %s.\npackage %s\n\n// Use does nothing.\nfunc Use() {}\n' "$2" "$3" "$2" >"$shop/$1"
}

shop="$work/shop"
mkdir -p "$shop/internal/test" "$shop/test"
cat >"$shop/go.mod" <<'MOD'
module example.com/shop

go 1.27

require (
	example.com/shop-tools v0.0.0
	github.com/stretchr/testify v0.0.0
	modernc.org/sqlite v0.0.0
)

replace (
	example.com/shop-tools => ./tools
	github.com/stretchr/testify => ./testify
	modernc.org/sqlite => ./sqlite
)
MOD
stub "$shop/tools" example.com/shop-tools tools
stub "$shop/testify" github.com/stretchr/testify testify
stub "$shop/sqlite" modernc.org/sqlite sqlite
mkdir -p "$shop/testify/require"
printf '// Package require is a stub.\npackage require\n\n// Use does nothing.\nfunc Use() {}\n' >"$shop/testify/require/require.go"

package_file shop.go shop "is a throwaway package"
package_file internal/order/order.go order "is a throwaway package"
package_file internal/testsetup/testsetup.go testsetup "helps the black-box tests"
package_file internal/testsetup/assert/assert.go assert "asserts for the black-box tests"
package_file internal/testsetup/a/a.go a "builds the test data"
package_file internal/test/helper/helper.go helper "sits below the black-box tests"
package_file internal/web/web.go web "is production code"
package_file internal/storage/storagetest/storagetest.go storagetest "is a published test helper"

uses order Order order '"example.com/shop/internal/order"'
uses helper Helper helper '"example.com/shop/internal/test/helper"'
uses root Root shop '"example.com/shop"'
uses builders Builders a '"example.com/shop/internal/testsetup/a"'
uses setup Setup testsetup '"example.com/shop/internal/testsetup"'
uses assert Assert assert '"example.com/shop/internal/testsetup/assert"'
uses testify Testify require '"github.com/stretchr/testify/require"'
uses tools Tools tools 'tools "example.com/shop-tools"'
uses db DB sqlite '"modernc.org/sqlite"'
printf '// Package test holds the black-box tests.\npackage test\n' >"$shop/internal/test/doc.go"
source_file internal/test/support.go test testsetup '"example.com/shop/internal/testsetup"'

source_file internal/testsetup/a/order.go a order '"example.com/shop/internal/order"'
source_file internal/testsetup/builders.go testsetup a '"example.com/shop/internal/testsetup/a"'
source_file internal/testsetup/order.go testsetup order '"example.com/shop/internal/order"'
source_file internal/testsetup/root.go testsetup shop '"example.com/shop"'
source_file internal/testsetup/asserting.go testsetup assert '"example.com/shop/internal/testsetup/assert"'

source_file internal/web/setup.go web testsetup '"example.com/shop/internal/testsetup"'
source_file internal/web/builders.go web a '"example.com/shop/internal/testsetup/a"'
source_file internal/web/orders.go web order '"example.com/shop/internal/order"'
source_file internal/web/db.go web sqlite '"modernc.org/sqlite"'

source_file internal/storage/storagetest/setup.go storagetest testsetup '"example.com/shop/internal/testsetup"'
source_file internal/storage/storagetest/builders.go storagetest a '"example.com/shop/internal/testsetup/a"'

# The root test/ tree of the old layout.
printf '// The old cases are all here: one import.\n\npackage test_test\n\nimport (\n\t"testing"\n\n\t"example.com/shop/internal/order"\n)\n\nfunc TestOld(t *testing.T) {\n\tt.Parallel()\n\n\torder.Use()\n}\n' >"$shop/test/old_test.go"
source_file test/old.go test testsetup '"example.com/shop/internal/testsetup"'

# imports <text>: "<list> <file> <path>" of each depguard finding of an
# import rule about the layout in <text>, sorted.
imports() {
	printf '%s\n' "$1" |
		sed -n "s#^\([^: ]*\.go\):[0-9]*:[0-9]*: import '\([^']*\)' is not allowed from list '\(black-box-no-production-import\|production-no-testsetup\|testsetup-no-production-import\|bb-real-infra\)'.*#\3 \1 \2#p" |
		LC_ALL=C sort
}

# reports <name> <text> <want>: pass when the import rules' findings in
# <text> are exactly <want>.
reports() {
	got=$(imports "$2")
	if [ "$got" = "$3" ]; then
		echo "ok $1"
	else
		echo "FAIL $1: want exactly these import findings:"
		echo "$3"
		echo "got:"
		echo "$got"
		echo "$2" | tail -n 15
		status=1
	fi
}

# reported <name> <text> <list> <file> <path>: pass when <list> reports
# <file> importing <path>.
reported() {
	has_line "$1" "$(imports "$2")" "$3 $4 $5"
}

# unreported <name> <text> <file>: pass when no import rule reports
# <file>.
unreported() {
	lacks "$1" "$(imports "$2")" "$3 "
}

black_box_want="bb-real-infra internal/test/db_test.go modernc.org/sqlite
black-box-no-production-import internal/test/builders_test.go example.com/shop/internal/testsetup/a
black-box-no-production-import internal/test/helper_test.go example.com/shop/internal/test/helper
black-box-no-production-import internal/test/order_test.go example.com/shop/internal/order
black-box-no-production-import internal/test/root_test.go example.com/shop"
shop_want="$black_box_want
production-no-testsetup internal/web/builders.go example.com/shop/internal/testsetup/a
production-no-testsetup internal/web/setup.go example.com/shop/internal/testsetup
production-no-testsetup test/old.go example.com/shop/internal/testsetup
testsetup-no-production-import internal/testsetup/builders.go example.com/shop/internal/testsetup/a
testsetup-no-production-import internal/testsetup/order.go example.com/shop/internal/order
testsetup-no-production-import internal/testsetup/root.go example.com/shop"
offline='GOWORK=off GOPROXY=off'

scenario "a project breaking the import rules exits 1" 1 "$shop" '"$BIN" check' "BIN=$bin" $offline
reported "a black-box test importing a production package is reported" "$out" black-box-no-production-import internal/test/order_test.go example.com/shop/internal/order
reported "a black-box test importing internal/testsetup/a is reported" "$out" black-box-no-production-import internal/test/builders_test.go example.com/shop/internal/testsetup/a
reported "a black-box test importing internal/test/helper is reported" "$out" black-box-no-production-import internal/test/helper_test.go example.com/shop/internal/test/helper
unreported "a black-box test may import internal/testsetup" "$out" internal/test/setup_test.go
unreported "a black-box test may import a sibling of internal/testsetup/a" "$out" internal/test/assert_test.go
reported "production code importing internal/testsetup is reported" "$out" production-no-testsetup internal/web/setup.go example.com/shop/internal/testsetup
reported "production code importing internal/testsetup/a is reported" "$out" production-no-testsetup internal/web/builders.go example.com/shop/internal/testsetup/a
unreported "internal/testsetup/a may import a production package" "$out" internal/testsetup/a/order.go
reported "internal/testsetup importing internal/testsetup/a is reported" "$out" testsetup-no-production-import internal/testsetup/builders.go example.com/shop/internal/testsetup/a
reported "internal/testsetup importing a production package is reported" "$out" testsetup-no-production-import internal/testsetup/order.go example.com/shop/internal/order
reported "internal/testsetup importing the module root is reported" "$out" testsetup-no-production-import internal/testsetup/root.go example.com/shop
unreported "internal/testsetup may import a package below it" "$out" internal/testsetup/asserting.go
unreported "a published test package may import internal/testsetup" "$out" internal/storage/storagetest/setup.go
unreported "a published test package may import internal/testsetup/a" "$out" internal/storage/storagetest/builders.go
unreported "a non-test file in internal/test may import internal/testsetup" "$out" internal/test/support.go
unreported "the root test/ tree of the old layout is not a black-box tree" "$out" test/old_test.go
reported "the root test/ tree of the old layout is production code" "$out" production-no-testsetup test/old.go example.com/shop/internal/testsetup
reports "nothing else is reported by the import rules" "$out" "$shop_want"
scenario "check from below the go.mod exits 1" 1 "$shop/internal/test" '"$BIN" check' "BIN=$bin" $offline
reports "check from below the go.mod reports the same imports" "$out" "$black_box_want"

# The rules match paths below the module root, whatever the directories
# above the checkout are called.
under="$work/test/x/internal/test/y/internal/testsetup/z"
mkdir -p "$under"
cp -r "$shop" "$under/shop"

scenario "a checkout below directories named as the layout's exits 1" 1 "$under/shop" '"$BIN" check' "BIN=$bin" $offline
unreported "a test parent directory does not make production code black-box" "$out" internal/web/orders.go
unreported "a test parent directory does not put production code under bb-real-infra" "$out" internal/web/db.go
reported "a testsetup parent directory does not disable production-no-testsetup" "$out" production-no-testsetup internal/web/setup.go example.com/shop/internal/testsetup
reports "parent directories change no import finding" "$out" "$shop_want"

quoted="$work/shop-quoted"
cp -r "$shop" "$quoted"
sed 's|^module example.com/shop$|module "example.com/shop"|' "$shop/go.mod" >"$quoted/go.mod"

scenario "a quoted module path exits 1" 1 "$quoted" '"$BIN" check' "BIN=$bin" $offline
reports "a quoted module path reports the same imports" "$out" "$shop_want"

# GUARDS_CONFIG names the project's own config, used as written.
cat >"$work/own.yml" <<'YML'
version: "2"
linters:
  default: none
  enable:
    - depguard
  settings:
    depguard:
      rules:
        own-rule:
          list-mode: lax
          files:
            - "**/test/**"
          deny:
            - pkg: github.com/stretchr/testify
              desc: the project's own rule
YML

scenario "a project's own config exits 1" 1 "$shop" '"$BIN" check' "BIN=$bin" "GUARDS_CONFIG=$work/own.yml" $offline
contains "the project's own deny rule reports" "$out" "import 'github.com/stretchr/testify/require' is not allowed from list 'own-rule'"
reports "the shipped rule is not applied beside the project's config" "$out" ""

# A directory with no go.mod at or above it.
nomod="$work/no-go-mod"
mkdir -p "$nomod"
printf 'package tiny\n' >"$nomod/tiny.go"
above=$nomod
while [ "$above" != / ]; do
	if [ -e "$above/go.mod" ]; then
		echo "FAIL the no-go.mod scenario needs none above it: found $above/go.mod"
		status=1
	fi
	above=$(dirname "$above")
done

scenario "check with no go.mod exits 2" 2 "$nomod" '"$BIN" check' "BIN=$bin" $offline
contains "the missing go.mod is named on stderr" "$err" "go.mod"

# A block-form module line names the same module.
block="$work/shop-block"
cp -r "$shop" "$block"
sed 's|^module example.com/shop$|module (\n\texample.com/shop\n)|' "$shop/go.mod" >"$block/go.mod"

scenario "a block-form module line exits 1" 1 "$block" '"$BIN" check' "BIN=$bin" $offline
reports "a block-form module line reports the same imports" "$out" "$shop_want"

unnamed="$work/no-module-line"
mkdir -p "$unnamed"
printf 'go 1.27\n' >"$unnamed/go.mod"
printf 'package tiny\n' >"$unnamed/tiny.go"

scenario "check with a go.mod without a module line exits 2" 2 "$unnamed" '"$BIN" check' "BIN=$bin" $offline
contains "the go.mod without a module line is named on stderr" "$err" "go.mod"

# A go.work root with no go.mod at or above it: check runs both tools
# and says that it did not check the project import rules. GOWORK is
# set empty, go's default, so that go.work is in effect.
in_work='GOWORK= GOPROXY=off'

# workspace <name> <dir of one> <dir of two>: a go.work using ./one and
# ./two, copies of the two projects under their own module paths.
workspace() {
	dir="$work/$1"
	mkdir -p "$dir"
	cp -r "$2" "$dir/one"
	cp -r "$3" "$dir/two"
	printf 'module example.com/one\n\ngo 1.27\n' >"$dir/one/go.mod"
	printf 'module example.com/two\n\ngo 1.27\n' >"$dir/two/go.mod"
	printf 'go 1.27\n\nuse (\n\t./one\n\t./two\n)\n' >"$dir/go.work"
	echo "$dir"
}

# says_unchecked <name> <workspace>: pass when $err holds one line from
# check, which says what ran at the go.work root and what to do.
says_unchecked() {
	only_lines "$1: stderr holds check's one line on what ran" "$err" 'check:' "check: there is no go.mod and $2/go.work applies, so only vet and golangci-lint ran, without the project import rules; run check inside each module for the rest"
}

ws_clean=$(workspace ws-clean "$clean" "$clean")
ws_finding=$(workspace ws-finding "$finding" "$remove")
work_check='"$BIN" check ./one/... ./two/...'

scenario "a clean go.work root exits 0" 0 "$ws_clean" "$work_check" "BIN=$bin" $in_work
says_unchecked "a clean go.work root" "$ws_clean"
headers "a go.work root runs only vet and golangci-lint" "== vet
== golangci-lint"
scenario "a go.work root with findings exits 1" 1 "$ws_finding" "$work_check" "BIN=$bin" $in_work
contains "vet ran over the go.work root" "$out" "one/$finding_line"
contains "golangci-lint ran over the go.work root" "$out" 'Error return value of `os.Remove` is not checked (errcheck)'
says_unchecked "a go.work root with findings" "$ws_finding"
# With the project's own config there are no project import rules to miss.
scenario "a go.work root with GUARDS_CONFIG exits 0" 0 "$ws_clean" "$work_check" "BIN=$bin" "GUARDS_CONFIG=$work/own.yml" $in_work
only_lines "with GUARDS_CONFIG the line leaves out the import rules" "$err" 'check:' "check: there is no go.mod and $ws_clean/go.work applies, so only vet and golangci-lint ran; run check inside each module for the rest"

scenario "a go.work root with GOWORK=off exits 2" 2 "$ws_clean" "$work_check" "BIN=$bin" $offline
contains "with GOWORK=off the missing go.mod is named on stderr" "$err" "go.mod"

# bb-real-infra names no module path, so it holds at a go.work root too.
ws_infra="$work/ws-infra"
mkdir -p "$ws_infra/svc/internal/test"
stub "$ws_infra/miniredis" github.com/alicebob/miniredis/v2 miniredis
printf 'module example.com/svc\n\ngo 1.27\n\nrequire github.com/alicebob/miniredis/v2 v2.0.0\n\nreplace github.com/alicebob/miniredis/v2 => ../miniredis\n' >"$ws_infra/svc/go.mod"
printf '// Package test holds the black-box tests.\npackage test\n' >"$ws_infra/svc/internal/test/doc.go"
printf '// The cache cases are all here.\n\npackage test_test\n\nimport (\n\t"testing"\n\n\t"github.com/alicebob/miniredis/v2"\n)\n\nfunc TestCache(t *testing.T) {\n\tt.Parallel()\n\n\tminiredis.Use()\n}\n' >"$ws_infra/svc/internal/test/cache_test.go"
printf 'go 1.27\n\nuse ./svc\n' >"$ws_infra/go.work"

scenario "a black-box test importing miniredis at a go.work root exits 1" 1 "$ws_infra" '"$BIN" check ./svc/...' "BIN=$bin" $in_work
matches "bb-real-infra reports it at the go.work root" "$out" "svc/internal/test/cache_test\.go:[0-9]+:[0-9]+: import 'github\.com/alicebob/miniredis/v2' is not allowed from list 'bb-real-infra'"
says_unchecked "a go.work root with a black-box finding" "$ws_infra"

# Inside a module of a workspace, that module's path fills the rules.
ws_shop="$work/ws-shop"
mkdir -p "$ws_shop"
cp -r "$shop" "$ws_shop/shop"
printf 'go 1.27\n\nuse ./shop\n' >"$ws_shop/go.work"

scenario "check inside a workspace module exits 1" 1 "$ws_shop/shop" '"$BIN" check' "BIN=$bin" $in_work
reports "check inside a workspace module reports its imports" "$out" "$shop_want"
lacks "check inside a workspace module checks the import rules" "$err" "without the project import rules"

# A module path fills the embedded config, so one that is no import path
# fails check before either tool runs. A quoted module statement can hold
# newlines: this one would add the key x-injected to the YAML, end the
# document there and leave what follows to a second one.
injected_module='module "example.com/tiny\nx-injected: true\n...\nrest: "'

injected="$work/injected-module"
cp -r "$clean" "$injected"
printf '%s\n\ngo 1.27\n' "$injected_module" >"$injected/go.mod"

scenario "a module path with a newline exits 2" 2 "$injected" '"$BIN" check' "BIN=$bin" $offline
lacks "a module path with a newline stops check before golangci-lint" "$out" "== golangci-lint"
contains "the go.mod with a newline in its module path is named on stderr" "$err" "go.mod"

# Go never reads a go.mod at a go.work root that the go.work does not
# use, but check reads it.
ws_injected="$work/ws-injected"
mkdir -p "$ws_injected"
cp -r "$clean" "$ws_injected/one"
printf '%s\n\ngo 1.27\n' "$injected_module" >"$ws_injected/go.mod"
printf 'go 1.27\n\nuse ./one\n' >"$ws_injected/go.work"

scenario "a go.work root go.mod with a newline in its module path exits 2" 2 "$ws_injected" '"$BIN" check ./one/...' "BIN=$bin" $in_work
lacks "a go.work root go.mod with a newline in its module path stops check before golangci-lint" "$out" "== golangci-lint"
contains "the go.work root's go.mod is named on stderr" "$err" "go.mod"

# An encoding/json v1 entry in .bjornstack/conventions.md excludes
# new-stdlib's findings for that import in the packages it names.
#
# v1_record <dir> <packages>: write <dir>'s record, the packages field
# on line 2.
v1_record() {
	mkdir -p "$1/.bjornstack"
	printf -- '- old-form: encoding/json v1\n  packages: %s\n  why: v2 changes the wire output\n  trigger: a full pass over the API\n  review-by: 2099-01-01\n' "$2" >"$1/.bjornstack/conventions.md"
}

# json_file <path> <package>: a package that imports encoding/json.
json_file() {
	mkdir -p "$(dirname "$1")"
	printf '// Package %s reads JSON.\npackage %s\n\nimport "encoding/json"\n\n// Valid reports whether b is JSON.\nfunc Valid(b []byte) bool { return json.Valid(b) }\n' "$2" "$2" >"$1"
}

recorded=$(project v1-recorded <"$clean/tiny.go")
v1_record "$recorded" internal/server
json_file "$recorded/internal/server/server.go" server
cat >"$recorded/internal/server/server_test.go" <<'GO'
package server_test

import (
	"encoding/json"
	"testing"

	"example.com/tiny/internal/server"
)

func TestValid(t *testing.T) {
	want := json.Valid([]byte(`{}`))

	got := server.Valid([]byte(`{}`))

	equal(t, want, got)
}

func equal(t *testing.T, want, got bool) {
	t.Helper()
	if got != want {
		t.Errorf("Valid({}) = %t, want %t", got, want)
	}
}
GO

scenario "a recorded package importing encoding/json exits 0" 0 "$recorded" '"$BIN" check' "BIN=$bin"

unrecorded="$work/v1-unrecorded"
cp -r "$recorded" "$unrecorded"
json_file "$unrecorded/internal/other/other.go" other

scenario "encoding/json in an unrecorded package exits 1" 1 "$unrecorded" '"$BIN" check' "BIN=$bin"
matches "the finding names the unrecorded package's file" "$out" "^internal/other/other\.go:[0-9]+:[0-9]+: import 'encoding/json' is not allowed from list 'new-stdlib'"

i_recorded=$(installed recorded "$recorded")

scenario "installed: a recorded package importing encoding/json exits 0" 0 "$i_recorded" "$tool" GOWORK=off GOPROXY=off GOFLAGS=-mod=mod

# The guards of every project, in the order check runs them.
every_project='== go-mod-tidy
== vet
== golangci-lint
== cmd-layout
== test-sections
== goleak-present
== go-fix
== bb-real-infra
== compliance-names
== errors-is-as
== cover-script
== agreed-deviation'
in_project='GOWORK=off GOPROXY=off GOFLAGS='

# go.mod requires a module that nothing imports, so only go-mod-tidy has
# something to say. go's default flags, as a project runs check.
untidy=$(installed untidy "$clean")
mkdir -p "$untidy/gone"
printf 'module example.com/gone\n\ngo 1.27\n' >"$untidy/gone/go.mod"
printf '\nrequire example.com/gone v0.0.0\n\nreplace example.com/gone => ./gone\n' >>"$untidy/go.mod"
cp -R "$untidy" "$work/untidy-before"

scenario "a quick guard fails check" 1 "$untidy" "$tool" $in_project
contains "the difference is under == go-mod-tidy" "$(section go-mod-tidy)" "diff current/go.mod tidy/go.mod"
contains "a later guard runs after the finding" "$(printf '%s\n' "$out" | sed -n '/^== go-mod-tidy$/,$p')" "== agreed-deviation"
if diff -r "$work/untidy-before" "$untidy" >"$work/changed" 2>&1; then
	echo "ok check changes no file of the project"
else
	echo "FAIL check changes no file of the project:"
	tail -n 15 "$work/changed"
	status=1
fi

writes=$(project writes <"$clean/tiny.go")
cat >"$writes/tiny_test.go" <<'GO'
package tiny_test

import (
	"os"
	"testing"
)

func TestRan(t *testing.T) {
	t.Parallel()

	writeAndFail(t)
}

func writeAndFail(t *testing.T) {
	t.Helper()

	if err := os.WriteFile("ran.txt", nil, 0o600); err != nil { //nolint:testwrites // the run is seen from outside (agreed ran-file)
		t.Fatal(err)
	}
	t.Fatal("the test ran")
}
GO
agreed "$writes" ran-file
i_writes=$(installed writes "$writes")

scenario "check runs no test" 0 "$i_writes" "$tool" $in_project
if [ -e "$i_writes/ran.txt" ]; then
	echo "FAIL check runs no test: the test wrote ran.txt"
	status=1
else
	echo "ok check writes no ran.txt"
fi

# A built binary in a project that does not name the guards module, so a
# guard that needs go run of that module cannot run.
alone=$(project alone <"$clean/tiny.go")
agreed "$alone" enum-zero-unset

scenario "check works in a project that has not installed the guards" 0 "$alone" '"$BIN" check' "BIN=$bin" $in_project
headers "check runs each quick guard, in order, and no slow one" "$every_project
== conventions-record"

# The main package is outside the pattern, and the caller that handles
# package a's error is in package b.
narrow=$(project narrow <"$clean/tiny.go")
mkdir -p "$narrow/a" "$narrow/b" "$narrow/cmd/app"
cat >"$narrow/a/a.go" <<'GO'
// Package a finds nothing.
package a

import "errors"

// ErrGone says that what was asked for is gone.
var ErrGone = errors.New("gone")

// Find returns ErrGone.
func Find() error { return ErrGone }
GO
cat >"$narrow/b/b.go" <<'GO'
// Package b handles package a's error.
package b

import (
	"errors"

	"example.com/tiny/a"
)

// Gone reports whether Find's thing is gone.
func Gone() bool { return errors.Is(a.Find(), a.ErrGone) }
GO
cat >"$narrow/cmd/app/main.go" <<'GO'
// Command app says whether it is gone.
package main

import "example.com/tiny/b"

func main() {
	println(b.Gone())
}
GO
i_narrow=$(installed narrow "$narrow")

scenario "a narrower pattern gives no false finding" 0 "$i_narrow" 'go tool bs-guards-go check ./a' $in_project
empty_section "errors-is-as sees the caller outside the pattern" errors-is-as
has_line "a main package outside the pattern still calls for external-tests" "$out" "== external-tests"

sub_record=$(project sub-record <"$clean/tiny.go")
mkdir -p "$sub_record/internal/a"
cat >"$sub_record/internal/a/status.go" <<'GO'
// Package a holds where a job stands.
package a

// Status is where a job stands.
type Status int

// The statuses; the first is the unset state.
const (
	Unset Status = iota //nolint:enumstart // zero is the unset state (agreed enum-zero-unset)
	Active
	Done
)
GO
agreed "$sub_record" enum-zero-unset
i_sub_record=$(installed sub-record "$sub_record")

scenario "check in a subdirectory reads the project's record" 0 "$i_sub_record/internal" "$tool" $in_project
empty_section "the agreement in the module root's record holds" agreed-deviation
has_line "the module root's record still calls for conventions-record" "$out" "== conventions-record"

# Findings of whole-module guards outside internal/, where check runs, and
# a go fix rewrite on either side of it.
sub_findings=$(project sub-findings <"$clean/tiny.go")
mkdir -p "$sub_findings/internal/a" "$sub_findings/store" "$sub_findings/.bjornstack"
cat >"$sub_findings/internal/a/inner.go" <<'GO'
// Package a counts keys.
package a

// Keys counts the entries of m.
func Keys(m map[string]interface{}) int {
	return len(m)
}
GO
cat >"$sub_findings/store/outer.go" <<'GO'
package store

// Keys counts the entries of m.
func Keys(m map[string]interface{}) int {
	return len(m)
}
GO
cat >"$sub_findings/store/store.go" <<'GO'
// Package store holds an interface with two implementations.
package store

import "errors"

// ErrLost says that a value is lost.
var ErrLost = errors.New("lost")

// Store keeps a value.
type Store interface {
	// Get returns the value.
	Get() (int, error)
}

// Mem keeps the value in memory.
type Mem struct{}

// Get returns the value.
func (Mem) Get() (int, error) { return 1, nil }

// Disk keeps the value on disk.
type Disk struct{}

// Get returns the value.
func (Disk) Get() (int, error) { return 0, ErrLost }

// Status is where a job stands.
type Status int

// The statuses; the first is the unset state.
const (
	Unset Status = iota //nolint:enumstart // zero is the unset state
	Active
	Done
)
GO
printf -- '- old-form: encoding/json v1\n  why: v2 changes wire output\n  review-by: 2020-01-01\n' >"$sub_findings/.bjornstack/conventions.md"
i_sub_findings=$(installed sub-findings "$sub_findings")

# root_path <guard> <file>: pass when a line under "== <guard>" starts
# with <file>'s path from the module root.
root_path() {
	matches "$1 shows $2 from the module root" "$(section "$1")" "^(\./)?$2:[0-9]+"
}

scenario "findings from a subdirectory exit 1" 1 "$i_sub_findings/internal" "$tool" $in_project
root_path compliance-names 'store/store\.go'
root_path errors-is-as 'store/store\.go'
contains "the errors-is-as section names the unhandled identity" "$(section errors-is-as)" "store.ErrLost"
root_path agreed-deviation 'store/store\.go'
root_path conventions-record '\.bjornstack/conventions\.md'
contains "the conventions-record section holds the overdue entry" "$(section conventions-record)" "was due for review on 2020-01-01"
contains "go-fix takes the patterns from the subdirectory" "$(section go-fix)" "inner.go"
lacks "go-fix leaves out what the patterns do" "$(section go-fix)" "outer.go"

# A go.work root with no go.mod at or above it.
ws_one="$work/ws-one"
mkdir -p "$ws_one"
cp -r "$clean" "$ws_one/a"
printf 'go 1.27\n\nuse ./a\n' >"$ws_one/go.work"

scenario "check at a go.work root runs what it can" 0 "$ws_one" '"$BIN" check ./a/...' "BIN=$bin" $in_work
headers "only vet and golangci-lint are headed" "== vet
== golangci-lint"
says_unchecked "check at a go.work root" "$ws_one"

embeds=$(project embeds <"$clean/tiny.go")
cat >"$embeds/asset.go" <<'GO'
package tiny

import _ "embed"

//go:embed missing.txt
var asset string

// Asset returns the embedded text.
func Asset() string { return asset }
GO
agreed "$embeds" enum-zero-unset
i_embeds=$(installed embeds "$embeds")
listing=$(cd "$i_embeds" && env GOWORK=off GOPROXY=off GOFLAGS= go list -f '{{.Name}}' ./... 2>&1)

scenario "a package that does not load hides no other result" 2 "$i_embeds" "$tool" $in_project
contains "the vet section names the missing file" "$(section vet)" "missing.txt"
has_line "the guards after vet run" "$out" "== agreed-deviation"
contains "stderr says which guards were not run and why" "$err" "check: listing the packages of [./...]: go list exited 1: $listing; external-tests, flag-registry, test-scope and conventions-record were not run"
lacks "conventions-record is not run" "$out" "== conventions-record"

scenario "check -h exits 0" 0 "$clean" '"$BIN" check -h' "BIN=$bin"
for guard in go-mod-tidy vet golangci-lint cmd-layout test-sections goleak-present go-fix bb-real-infra compliance-names errors-is-as cover-script agreed-deviation external-tests flag-registry test-scope conventions-record tz-matrix shuffle cache; do
	contains "check -h names $guard" "$out" "$guard"
done

exit "$status"
