#!/bin/sh
# ci-test.sh: contract test of `bs-guards-go ci`, run the way a project
# runs it: `go tool bs-guards-go ci ./...` in a scratch module.
#
#   0  every step is clean
#   1  a step has findings or a test fails
#   2  a tool or the build fails, such as golangci-lint missing from PATH
#
# Each scratch project is a module with a `tool` directive that
# resolves to this checkout through a replace, and no network.
#
# Usage: ci-test.sh
# Exit:  0 when every scenario passes, 1 when any fails.

set -u

here=$(cd "$(dirname "$0")" && pwd)
export GOTMPDIR="${GOTMPDIR:-$HOME/.cache/go-tmp}"
mkdir -p "$GOTMPDIR"
work=$(mktemp -d "${TMPDIR:-/tmp}/ci-test.XXXXXX")
trap 'rm -rf "$work"' EXIT
status=0

# A PATH that holds go and nothing else, so golangci-lint is not on it.
nolint="$work/nolint-bin"
mkdir -p "$nolint"
ln -s "$(command -v go)" "$nolint/go"

tz_line='b-tz-matrix: tests fail with TZ set to: Pacific/Auckland (strategies/utc-computation.md run-tests-in-other-zones)'
goleak_line='tiny: starts a goroutine (tiny.go:'

# project <name>: a one-package module `go 1.27` without dependencies
# whose tiny.go comes from stdin. Prints its directory.
project() {
	dir="$work/$1"
	mkdir -p "$dir"
	printf 'module example.com/tiny\n\ngo 1.27\n' >"$dir/go.mod"
	cat >"$dir/tiny.go"
	echo "$dir"
}

# with_file <dir> <name>: add <name> to <dir> from stdin.
with_file() {
	mkdir -p "$(dirname "$1/$2")"
	cat >"$1/$2"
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

# has_line <name> <line>: pass when $out holds <line> as a whole line.
has_line() {
	if printf '%s\n' "$out" | grep -Fxq -- "$2"; then
		echo "ok $1"
	else
		echo "FAIL $1: want a line equal to: $2"
		printf '%s\n' "$out" | tail -n 25
		status=1
	fi
}

# precedes <name> <first> <second>: pass when $out holds <first> and,
# after it, <second>.
precedes() {
	case $out in
	*"$2"*"$3"*) echo "ok $1" ;;
	*)
		echo "FAIL $1: want $2 before $3"
		printf '%s\n' "$out" | grep '^== '
		status=1
		;;
	esac
}

# in_section <name> <section> <needle>: pass when the part of $out under
# the "== <section>" header, up to the next "== " header, holds <needle>.
in_section() {
	body=$(printf '%s\n' "$out" | awk -v header="== $2" '/^== /{ on = ($0 == header); next } on')
	case $body in
	*"$3"*) echo "ok $1" ;;
	*)
		echo "FAIL $1: want the == $2 section to contain: $3"
		printf '%s\n' "$out" | tail -n 25
		status=1
		;;
	esac
}

# not_in_section <name> <section> <needle>: the inverse of in_section.
not_in_section() {
	body=$(printf '%s\n' "$out" | awk -v header="== $2" '/^== /{ on = ($0 == header); next } on')
	case $body in
	*"$3"*)
		echo "FAIL $1: want the == $2 section to lack: $3"
		printf '%s\n' "$out" | tail -n 25
		status=1
		;;
	*) echo "ok $1" ;;
	esac
}

# installed <name> <dir>: copy <dir>'s files into a module that has the
# tool directive and a replace that points at this checkout. Prints it.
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

# headers <name> <want>: pass when the "== " lines of $out are exactly
# <want>, in this order. The "== TZ=" lines are tz-matrix's own, one per
# zone, and head no step, so they are left out.
headers() {
	got=$(printf '%s\n' "$out" | grep '^== ' | grep -v '^== TZ=')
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

# The lines that head what check runs in every project, as ci prints them.
check_headers='== check
== go-mod-tidy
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
slow_headers='== tz-matrix
== shuffle'

clean=$(project clean <<'GO'
// Package tiny is a throwaway package.
package tiny

// Add returns the sum of a and b.
func Add(a, b int) int {
	return a + b
}
GO
)
with_file "$clean" tiny_test.go <<'GO'
package tiny_test

import (
	"testing"

	"example.com/tiny"
)

func TestAdd(t *testing.T) {
	t.Parallel()

	got := tiny.Add(1, 2)

	equal(t, 3, got)
}

func equal(t *testing.T, want, got int) {
	t.Helper()

	if want != got {
		t.Fatalf("expected %d, got %d", want, got)
	}
}
GO

auckland=$(project auckland <<'GO'
// Package tiny is a throwaway package.
package tiny

// Add returns the sum of a and b.
func Add(a, b int) int {
	return a + b
}
GO
)
with_file "$auckland" tiny_test.go <<'GO'
package tiny_test

import (
	"os"
	"testing"

	"example.com/tiny"
)

func TestAdd(t *testing.T) {
	got := tiny.Add(1, 2)

	equal(t, 3, got)
	failIf(t, os.Getenv("TZ") == "Pacific/Auckland")
}

func equal(t *testing.T, want, got int) {
	t.Helper()

	if want != got {
		t.Fatalf("expected %d, got %d", want, got)
	}
}
func failIf(t *testing.T, cond bool) {
	t.Helper()

	if cond {
		t.Fatal("fails east of UTC")
	}
}
GO

leaky=$(project leaky <<'GO'
// Package tiny is a throwaway package.
package tiny

// Start runs work in the background.
func Start(work func()) {
	go work()
}
GO
)
with_file "$leaky" tiny_test.go <<'GO'
package tiny_test

import (
	"testing"

	"example.com/tiny"
)

func TestStart(t *testing.T) {
	t.Parallel()

	done := make(chan struct{})
	tiny.Start(func() { close(done) })

	<-done
}
GO

# A test that passes once and fails when the package runs it a second
# time, which `-count=2` does.
shuffled=$(project shuffled <<'GO'
// Package tiny is a throwaway package.
package tiny

// Add returns the sum of a and b.
func Add(a, b int) int {
	return a + b
}
GO
)
with_file "$shuffled" tiny_test.go <<'GO'
package tiny_test

import (
	"testing"

	"example.com/tiny"
)

var runs int

func TestAdd(t *testing.T) {
	runs++

	got := tiny.Add(1, 2)

	equal(t, 1, runs)
	equal(t, 3, got)
}

func equal(t *testing.T, want, got int) {
	t.Helper()

	if want != got {
		t.Fatalf("expected %d, got %d", want, got)
	}
}
GO

record=$(project record <<'GO'
// Package tiny is a throwaway package.
package tiny

// Add returns the sum of a and b.
func Add(a, b int) int {
	return a + b
}
GO
)
cp "$clean/tiny_test.go" "$record/tiny_test.go"
with_file "$record" .bjornstack/conventions.md <<'MD'
# Conventions

- old-form: encoding/json v1
  why: v2 changes wire output

- layout-cmd: main stays at the root for the single binary
MD

# A test that passes without -race and holds a data race, so only
# `go test -race` fails it.
racy=$(project racy <<'GO'
// Package tiny is a throwaway package.
package tiny

// Add returns the sum of a and b.
func Add(a, b int) int {
	return a + b
}
GO
)
with_file "$racy" tiny_test.go <<'GO'
package tiny_test

import (
	"testing"

	"example.com/tiny"
)

func TestAdd(t *testing.T) {
	var n int
	done := make(chan struct{})

	go func() {
		n++
		close(done)
	}()
	n++
	<-done

	got := tiny.Add(1, 2)

	if got != 3 {
		t.Fatalf("expected 3, got %d", got)
	}
}
GO

# One project that breaks, each in its own file, every step that is
# checked by a script or tool of its own and every conditional step.
multi=$(project multi <<'GO'
// Package tiny is a throwaway package.
package tiny

// Add returns the sum of a and b.
func Add(a, b int) int {
	return a + b
}
GO
)
with_file "$multi" any.go <<'GO'
package tiny

// Keys counts the entries of m, spelling any as interface{}.
func Keys(m map[string]interface{}) int {
	return len(m)
}
GO
with_file "$multi" tiny_test.go <<'GO'
package tiny_test

import (
	"testing"

	"example.com/tiny"
)

func TestAdd(t *testing.T) {
	t.Parallel()

	// Arrange
	got := tiny.Add(1, 2)

	if got != 3 {
		t.Fatalf("expected 3, got %d", got)
	}
}
GO
with_file "$multi" pkg/billing/billing.go <<'GO'
// Package billing is under a pkg directory.
package billing

// Fee is the fee in cents.
func Fee() int {
	return 1
}
GO
with_file "$multi" cmd/app/main.go <<'GO'
// Command app does nothing.
package main

import _ "github.com/jackc/pgx/v5"

func main() {}
GO
with_file "$multi" store/store.go <<'GO'
// Package store holds an interface with two implementations.
package store

// Store keeps a value.
type Store interface {
	// Get returns the value.
	Get() int
}

// Mem keeps the value in memory.
type Mem struct{}

// Get returns the value.
func (Mem) Get() int { return 1 }

// Disk keeps the value on disk.
type Disk struct{}

// Get returns the value.
func (Disk) Get() int { return 2 }
GO
with_file "$multi" store/store_test.go <<'GO'
package store_test

import (
	"testing"

	"example.com/tiny/store"
)

func TestMem_Get(t *testing.T) {
	t.Parallel()

	got := store.Mem{}.Get()

	if got != 1 {
		t.Fatalf("expected 1, got %d", got)
	}
}

func TestDisk_Get(t *testing.T) {
	t.Parallel()

	got := store.Disk{}.Get()

	if got != 2 {
		t.Fatalf("expected 2, got %d", got)
	}
}
GO
with_file "$multi" flags/flags.go <<'GO'
// Package flags holds the rollout flags.
package flags

// Flag names a rollout flag.
type Flag string

// NewBanner has no expiry marker above it.
const NewBanner Flag = "new-banner"
GO
with_file "$multi" internal/test/orders_test.go <<'GO'
package test

import "testing"

func TestOrders(t *testing.T) {
	t.Parallel()
}
GO
with_file "$multi" Makefile <<'MK'
cover:
	go test -cover ./...
MK

# agreed_project <name> <reason>: the clean project with a Status enum
# that starts at zero and whose nolint carries <reason>, and a
# conventions record that agrees to enum-zero-unset only.
agreed_project() {
	dir=$(project "$1" <<'GO'
// Package tiny is a throwaway package.
package tiny

// Add returns the sum of a and b.
func Add(a, b int) int {
	return a + b
}
GO
	)
	cp "$clean/tiny_test.go" "$dir/tiny_test.go"
	with_file "$dir" status.go <<GO
package tiny

// Status is where a job stands.
type Status int

// The statuses; the first is the unset state.
const (
	Unset Status = iota //nolint:enumstart // $2
	Active
	Done
)
GO
	with_file "$dir" .bjornstack/conventions.md <<'MD'
- deviation: enum-zero-unset
  packages: .
  why: zero is the unset state
  trigger: a second unset sentinel appears
  review-by: 2099-01-01
MD
	echo "$dir"
}

agreed=$(agreed_project agreed "zero is the unset state (agreed enum-zero-unset)")
unagreed=$(agreed_project unagreed "zero is the unset state")
missing=$(agreed_project missing "zero is the unset state (agreed enum-other)")
unreadable=$(project unreadable <<'GO'
// Package tiny is a throwaway package.
package tiny

// Add returns the sum of a and b.
func Add(a, b int) int {
	return a + b
}
GO
)
mkdir -p "$unreadable/.bjornstack/conventions.md"

# standin <dir> <module> <version> <package>: require <module> in go.mod,
# replaced by an empty local package, as there is no network. The project
# has to import it, or go mod tidy drops the requirement.
standin() {
	printf '\nrequire %s %s\n\nreplace %s => ./%s\n' "$2" "$3" "$2" "$4" >>"$1/go.mod"
	printf 'module %s\n\ngo 1.27\n' "$2" | with_file "$1" "$4/go.mod"
	printf '// Package %s stands in for the client.\npackage %s\n' "$4" "$4" | with_file "$1" "$4/$4.go"
}

# bb-real-infra checks for TestMain only where go.mod requires an
# infrastructure client.
standin "$multi" github.com/jackc/pgx/v5 v5.0.0 pgx

# The clean project with a test file that imports a Redis client, which
# no other rule objects to.
client=github.com/redis/go-redis/v9
infra=$(project infra <"$clean/tiny.go")
cp "$clean/tiny_test.go" "$infra/tiny_test.go"
printf 'package tiny_test\n\nimport _ "%s"\n' "$client" | with_file "$infra" client_test.go
standin "$infra" "$client" v9.0.0 redis

# The clean project with a main package and a conventions record, so ci
# has to build deadcode to reach its last step.
service=$(project service <"$clean/tiny.go")
cp "$clean/tiny_test.go" "$service/tiny_test.go"
with_file "$service" cmd/app/main.go <<'GO'
// Command app adds two numbers.
package main

import "example.com/tiny"

func main() {
	println(tiny.Add(1, 2))
}
GO
with_file "$service" .bjornstack/conventions.md <<'MD'
- deviation: enum-zero-unset
  packages: .
  why: zero is the unset state
  trigger: a second unset sentinel appears
  review-by: 2099-01-01
MD

# A package that embeds a file that does not exist cannot be listed. The
# record would call for conventions-record.
embeds=$(project embeds <"$clean/tiny.go")
with_file "$embeds" .bjornstack/conventions.md <"$record/.bjornstack/conventions.md"
with_file "$embeds" asset.go <<'GO'
package tiny

import _ "embed"

//go:embed missing.txt
var asset string

// Asset returns the embedded text.
func Asset() string { return asset }
GO

i_clean=$(installed clean "$clean")
i_embeds=$(installed embeds "$embeds")
i_service=$(installed service "$service")
i_auckland=$(installed auckland "$auckland")
i_leaky=$(installed leaky "$leaky")
i_shuffled=$(installed shuffled "$shuffled")
i_record=$(installed record "$record")
i_racy=$(installed racy "$racy")
i_multi=$(installed multi "$multi")
i_nolint=$(installed nolint "$clean")
i_agreed=$(installed agreed "$agreed")
i_unagreed=$(installed unagreed "$unagreed")
i_missing=$(installed missing "$missing")
i_unreadable=$(installed unreadable "$unreadable")
i_infra=$(installed infra "$infra")

# variant <name> <dir>: copy the installed module <dir>. Prints the copy.
variant() {
	dir="$work/installed-$1"
	cp -R "$2" "$dir"
	echo "$dir"
}

# mark_indirect <name> <dir>: mark the client's requirement // indirect by
# hand, and check that go.mod holds the comment.
mark_indirect() {
	sed "s|\($client v9\.0\.0\)\$|\1 // indirect|" "$2/go.mod" >"$work/go.mod.marked"
	cp "$work/go.mod.marked" "$2/go.mod"
	contains "$1 has a wrong // indirect on its client" "$(cat "$2/go.mod")" "$client v9.0.0 // indirect"
}

i_by_test=$(variant by-test "$i_infra")
i_by_source=$(variant by-source "$i_infra")
rm "$i_by_source/client_test.go"
printf 'package tiny\n\nimport _ "%s" // the service uses the client\n' "$client" | with_file "$i_by_source" db.go
mark_indirect "a module importing the client from a test file" "$i_by_test"
mark_indirect "a module importing the client from a source file" "$i_by_source"

offline='GOWORK=off GOPROXY=off GOFLAGS=-mod=mod'
tool='go tool bs-guards-go ci ./...'

# unchanged <name> <was> <is>: pass when the two files hold the same bytes.
unchanged() {
	if cmp -s "$2" "$3"; then
		echo "ok $1"
	else
		echo "FAIL $1: want $3 to be as it was"
		diff "$2" "$3" | tail -n 15
		status=1
	fi
}

# The other scenarios run under -mod=mod, where go adds the go.sum lines
# a build lacks. This one runs in go's default mode, as a project does,
# so a tool ci cannot build from what go mod tidy left fails it.
cp "$i_service/go.mod" "$work/service.go.mod"
cp "$i_service/go.sum" "$work/service.go.sum"
scenario "ci in a project with a main package and default GOFLAGS exits 0" 0 "$i_service" "$tool" GOWORK=off GOPROXY=off GOFLAGS=
lacks "ci builds deadcode in an installing project" "$out$err" "building deadcode"
lacks "no tool ci builds or runs lacks a go.sum line" "$out$err" "missing go.sum entry"
lacks "no tool ci builds or runs lacks a requirement" "$out$err" "no required module provides package"
precedes "ci runs external-tests and then conventions-record" "== external-tests" "== conventions-record"
unchanged "ci leaves go.mod as it was" "$work/service.go.mod" "$i_service/go.mod"
unchanged "ci leaves go.sum as it was" "$work/service.go.sum" "$i_service/go.sum"
scenario "the project stays tidy after ci" 0 "$i_service" 'go mod tidy -diff' GOWORK=off GOPROXY=off GOFLAGS=

# shellcheck disable=SC2086
scenario "clean project exits 0" 0 "$i_clean" "$tool" $offline
contains "== check is ci's first line" "$(printf '%s\n' "$out" | head -n 1)" "== check"
headers "ci heads each step once: check's guards, then the slow ones" "$check_headers
$slow_headers"

# shellcheck disable=SC2086
scenario "a test that fails only east of UTC exits 1" 1 "$i_auckland" "$tool" $offline
has_line "tz-matrix reports only Pacific/Auckland as failing" "$tz_line"
lacks "tz-matrix does not list America/Los_Angeles beside Pacific/Auckland" "$out" "Pacific/Auckland America/Los_Angeles"
lacks "tz-matrix does not name UTC as failing" "$out" "set to: UTC"
lacks "tz-matrix does not name Asia/Tokyo" "$out" "Asia/Tokyo"

# shellcheck disable=SC2086
scenario "a goroutine without goleak exits 1" 1 "$i_leaky" "$tool" $offline
in_section "the goleak-present section holds its finding" goleak-present "$goleak_line"
in_section "the goleak-present finding names the guard" goleak-present "(b-goleak-present, "

# shellcheck disable=SC2086
scenario "a test that fails when run twice exits 1" 1 "$i_shuffled" "$tool" $offline
in_section "the shuffle section holds the failing test" shuffle "FAIL"
in_section "the shuffle section names the failing test" shuffle "TestAdd"
not_in_section "tz-matrix passes the test that fails only when run twice" tz-matrix "FAIL"

# shellcheck disable=SC2086
scenario "a data race only -race finds exits 1" 1 "$i_racy" "$tool" $offline
in_section "the shuffle section holds the data race" shuffle "DATA RACE"
not_in_section "tz-matrix runs without -race" tz-matrix "DATA RACE"

# shellcheck disable=SC2086
scenario "a project that breaks every step exits 1" 1 "$i_multi" "$tool" $offline
headers "ci runs the conditional guards of check before the slow ones" "$check_headers
== external-tests
== flag-registry
== test-scope
$slow_headers"
in_section "cmd-layout flags the pkg directory" cmd-layout "b-cmd-layout"
in_section "test-sections flags the section comment" test-sections "b-test-sections"
in_section "go-fix shows the rewrite of interface{}" go-fix "interface{}"
in_section "bb-real-infra flags the test package without TestMain" bb-real-infra "no TestMain"
in_section "compliance-names flags the interface without a suite" compliance-names "StoreTest"
in_section "cover-script flags the coverage flag" cover-script "c-tool-coverage"
in_section "external-tests flags the export only tests reach" external-tests "only tests reach it"
in_section "flag-registry flags the flag without an expiry" flag-registry "b-flag-expiry"
in_section "test-scope flags the test without newScope" test-scope "c-test-isolation-identity"

# shellcheck disable=SC2086
scenario "a malformed conventions record exits 1" 1 "$i_record" "$tool" $offline
contains "the output has the conventions-record step" "$out" "== conventions-record"
contains "the output holds the conventions-record finding" "$out" "c-old-forms-review"

no_agreement='nolint:enumstart deviates from a rule with no (agreed <name>) in its reason (c-pbp-review)'
other_agreement='nolint:enumstart names agreement enum-other, which .bjornstack/conventions.md has no "- deviation: enum-other" entry for (c-pbp-review)'

# shellcheck disable=SC2086
scenario "an agreed nolint exits 0" 0 "$i_agreed" "$tool" $offline
contains "the agreed nolint run has the agreed-deviation step" "$out" "== agreed-deviation"

# shellcheck disable=SC2086
scenario "a nolint with no agreement exits 1" 1 "$i_unagreed" "$tool" $offline
in_section "the agreed-deviation section holds the missing agreement" agreed-deviation "$no_agreement"

# shellcheck disable=SC2086
scenario "an agreement the record lacks exits 1" 1 "$i_missing" "$tool" $offline
in_section "the agreed-deviation section names the missing entry" agreed-deviation "$other_agreement"

# shellcheck disable=SC2086
scenario "an unreadable conventions record exits 2" 2 "$i_unreadable" "$tool" $offline
in_section "the agreed-deviation section holds the read error" agreed-deviation "agreed-deviation: reading the conventions record"

scenario "golangci-lint missing from PATH exits 2" 2 "$i_nolint" "env PATH=\"\$NOLINT\" go tool bs-guards-go ci ./..." GOWORK=off GOPROXY=off GOFLAGS=-mod=mod CGO_ENABLED=0 GOTOOLCHAIN=local "NOLINT=$nolint"
contains "the missing golangci-lint is named on stderr" "$err" "golangci-lint"
for step in go-mod-tidy cmd-layout test-sections goleak-present go-fix bb-real-infra compliance-names errors-is-as cover-script agreed-deviation tz-matrix shuffle; do
	has_line "ci without golangci-lint still runs $step" "== $step"
done

# shellcheck disable=SC2086
scenario "packages that cannot be listed exit 2" 2 "$i_embeds" "$tool" $offline
contains "ci says which listing failed" "$err" "ci: listing the packages of [./...]: go list exited 1: "
contains "ci names the guards it did not run" "$err" "external-tests, flag-registry, test-scope and conventions-record were not run"
headers "ci leaves out only the conditional guards" "$check_headers
$slow_headers"

# The go-mod-tidy scenarios run under -mod=mod, where go list and the
# other steps rewrite a wrong comment: the tidy step must see go.mod
# before any of them does.
client_indirect="$client v9.0.0 // indirect"

# indirect_scenario <importer> <dir>: ci fails on <dir> through
# go-mod-tidy, the first guard of check, which stops no later step.
indirect_scenario() {
	# shellcheck disable=SC2086
	scenario "a wrong // indirect on a client $1 imports exits 1" 1 "$2" "$tool" $offline
	in_section "the go-mod-tidy section shows a diff for the client $1 imports" go-mod-tidy "diff current/go.mod tidy/go.mod"
	in_section "the diff names the client $1 imports" go-mod-tidy "$client_indirect"
	precedes "ci runs go-mod-tidy as part of check for $1" "== check" "== go-mod-tidy"
	contains "ci runs the later steps after the finding for $1" "$out" "== agreed-deviation"
}

indirect_scenario "a test file" "$i_by_test"
# Plain go list loads no test files, so only a source import shows that
# the tidy step runs before it.
indirect_scenario "a source file" "$i_by_source"

# shellcheck disable=SC2086
scenario "a tidy module with a client exits 0" 0 "$i_infra" "$tool" $offline
contains "ci prints the go-mod-tidy step" "$out" "== go-mod-tidy"
not_in_section "the go-mod-tidy section of a tidy module holds no diff" go-mod-tidy "diff "

# root_path <guard> <file>: pass when a line under "== <guard>" starts
# with <file>'s path from the module root.
root_path() {
	body=$(printf '%s\n' "$out" | awk -v header="== $1" '/^== /{ on = ($0 == header); next } on')
	if printf '%s\n' "$body" | grep -qE -- "^(\./)?$2:[0-9]+"; then
		echo "ok $1 shows $2 from the module root"
	else
		echo "FAIL $1 shows $2 from the module root, got:"
		echo "$body" | tail -n 15
		status=1
	fi
}

# Findings of whole-module guards outside internal/, where ci runs, and a
# go fix rewrite on either side of it.
sub_findings=$(project sub-findings <"$clean/tiny.go")
with_file "$sub_findings" internal/a/inner.go <<'GO'
// Package a counts keys.
package a

// Keys counts the entries of m.
func Keys(m map[string]interface{}) int {
	return len(m)
}
GO
with_file "$sub_findings" store/outer.go <<'GO'
package store

// Keys counts the entries of m.
func Keys(m map[string]interface{}) int {
	return len(m)
}
GO
with_file "$sub_findings" store/store.go <<'GO'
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
with_file "$sub_findings" .bjornstack/conventions.md <<'MD'
- old-form: encoding/json v1
  why: v2 changes wire output
  review-by: 2020-01-01
MD
i_sub_findings=$(installed sub-findings "$sub_findings")

# shellcheck disable=SC2086
scenario "ci from a subdirectory exits 1" 1 "$i_sub_findings/internal" "$tool" $offline
root_path compliance-names 'store/store\.go'
root_path errors-is-as 'store/store\.go'
root_path agreed-deviation 'store/store\.go'
root_path conventions-record '\.bjornstack/conventions\.md'
in_section "ci's conventions-record section holds the overdue entry" conventions-record "was due for review on 2020-01-01"
in_section "ci's go-fix takes the patterns from the subdirectory" go-fix "inner.go"
not_in_section "ci's go-fix leaves out what the patterns do" go-fix "outer.go"

# A go.work root with no go.mod at or above it, using the clean module.
ws="$work/ws-one"
mkdir -p "$ws"
cp -R "$i_clean" "$ws/a"
(cd "$ws" && env GOWORK= go work init ./a) >"$work/work.log" 2>&1 || {
	echo "FAIL go work init"
	tail -n 15 "$work/work.log"
	status=1
}

scenario "ci at a go.work root with no go.mod exits 2" 2 "$ws" 'go tool bs-guards-go ci ./a/...' GOWORK= GOPROXY=off GOFLAGS=
headers "ci at a go.work root still runs every step" "$check_headers
$slow_headers"

# shellcheck disable=SC2086
scenario "ci -h exits 0" 0 "$i_clean" 'go tool bs-guards-go ci -h' $offline
contains "ci -h prints usage" "$out$err" "ci"
contains "ci -h names tz-matrix" "$out" "tz-matrix"
contains "ci -h names shuffle" "$out" "shuffle"
contains "ci -h says why they are apart from check" "$out" "cache"

exit "$status"
