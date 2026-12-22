#!/bin/sh
# check-test.sh: contract test of `bs-guards-go check`.
#
#   0  vet and golangci-lint are both clean
#   1  either tool has findings
#   2  a tool, its config or the build fails: golangci-lint is not on
#      PATH, golangci-lint cannot load its config, or a package does
#      not type-check
#
# The test builds bs-guards-go once and runs its check subcommand in
# throwaway modules under $TMPDIR; GUARDS_CONFIG injects a broken
# config without editing the repo. A last group installs the binary the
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

# The install: a project with the tool directive and a replace that
# points at this checkout, no network.
mod=github.com/gaqzi/bjornstack/guards/go
installed() {
	dir="$work/installed-$1"
	mkdir -p "$dir"
	cp "$2/go.mod" "$2/tiny.go" "$dir/"
	(
		cd "$dir" &&
			export GOWORK=off GOPROXY=off GOFLAGS=-mod=mod &&
			go mod edit -replace "$mod=$here" &&
			go get -tool "$mod/cmd/bs-guards-go"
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

exit "$status"
