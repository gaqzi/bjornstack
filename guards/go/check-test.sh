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

printf 'linters: [\n' >"$work/broken.yml"

scenario "clean package exits 0" 0 "$clean" '"$BIN" check' "BIN=$bin"
scenario "a vet finding exits 1" 1 "$finding" '"$BIN" check' "BIN=$bin"
has_line "the finding is chan-size's line with its position" "$out" "$finding_line"
scenario "a zero-first enum exits 1" 1 "$bare_enum" '"$BIN" check' "BIN=$bin"
contains "the enumstart finding is reported" "$out" "enum Status starts at zero"
scenario "a zero-first enum with a nolint naming enumstart exits 0" 0 "$nolinted_enum" '"$BIN" check' "BIN=$bin"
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

exit "$status"
