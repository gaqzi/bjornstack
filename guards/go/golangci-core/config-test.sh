#!/bin/sh
# config-test.sh: black-box scenarios of the shipped golangci-lint
# configs. Each scenario builds a throwaway module under $TMPDIR and
# runs golangci-lint with a shipped config on it. The budget is kept
# small: for golangci-core's parallel rules, the happy path (a unit test
# is left alone) and the unhappy path (a black-box test is still asked
# for t.Parallel()); for revive's exported rule, one module, run under
# each config that carries it, holding both paths. For the layout's path
# matches, one module holding the layout beside the old one, run under
# each config that carries any of them.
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

# The same file in internal/testsetup/a, a nested one, a directory that
# only ends like one (mytestsetup/a) and the root test/a of the old
# layout. In testsetup/a, revive says nothing of the undocumented
# methods of a *Builder type, generic or not, and still reports
# everything else.
dir="$work/builders"
copies='internal/order/internal/testsetup/a internal/mytestsetup/a test/a'
mkdir -p "$dir/internal/testsetup/a"
printf 'module example.com/builders\n\ngo 1.24\n' >"$dir/go.mod"
cat >"$dir/internal/testsetup/a/review.go" <<'EOF'
// Package a is a scratch package.
package a

// ReviewBuilder builds a review.
type ReviewBuilder struct{ stars int }

func (b *ReviewBuilder) WithStars(n int) *ReviewBuilder {
	b.stars = n
	return b
}

// ListBuilder builds a list.
type ListBuilder[T any] struct{ items []T }

func (b *ListBuilder[T]) With(item T) *ListBuilder[T] {
	b.items = append(b.items, item)
	return b
}

// FakeLedger records postings.
type FakeLedger struct{ posted []int }

func (f *FakeLedger) Post(cents int) {
	f.posted = append(f.posted, cents)
}

type Review struct{ Stars int }

func NewReview() Review {
	return Review{}
}

type QuoteBuilder struct{}

func NewQuoteBuilder() QuoteBuilder {
	return QuoteBuilder{}
}
EOF
for copy in $copies; do
	mkdir -p "$dir/$copy"
	cp "$dir/internal/testsetup/a/review.go" "$dir/$copy/review.go"
done

tail='should have comment or be unexported (revive)'
# still_reported <file>: what revive reports in every copy.
still_reported() {
	printf '%s: exported: exported %s %s\n' \
		"$1" 'method FakeLedger.Post' "$tail" \
		"$1" 'function NewQuoteBuilder' "$tail" \
		"$1" 'function NewReview' "$tail" \
		"$1" 'type QuoteBuilder' "$tail" \
		"$1" 'type Review' "$tail"
}
want=$({
	still_reported internal/mytestsetup/a/review.go
	still_reported internal/order/internal/testsetup/a/review.go
	still_reported internal/testsetup/a/review.go
	still_reported test/a/review.go
	for file in internal/mytestsetup/a/review.go test/a/review.go; do
		printf '%s: exported: exported method %s %s\n' \
			"$file" ListBuilder.With "$tail" \
			"$file" ReviewBuilder.WithStars "$tail"
	done
} | LC_ALL=C sort)

for shipped in golangci-core/.golangci.yml revive/.golangci.yml .golangci.yml cmd/bs-guards-go/golangci.yml; do
	# Copied into the module, so that paths are matched as they are in a
	# project: relative to the directory that holds the config.
	cp "$here/../$shipped" "$dir/.golangci.yml"
	out=$(cd "$dir" && GOWORK=off golangci-lint run --allow-parallel-runners --max-same-issues=0 ./... 2>&1)
	got=$(printf '%s\n' "$out" | sed -n 's/^\([^ :]*\):[0-9]*:[0-9]*: \(exported: .*(revive)\)$/\1: \2/p' | LC_ALL=C sort)
	if [ "$got" = "$want" ]; then
		echo "ok $shipped: only Builder methods in testsetup/a go without a doc comment"
	else
		echo "FAIL $shipped: only Builder methods in testsetup/a go without a doc comment; want:"
		printf '%s\n' "$want"
		echo "got:"
		printf '%s\n' "$got"
		status=1
	fi
done

# The layout's path matches. The module carries the guards' own path, so
# the import rules apply as written, and its packages sit under
# depguard/good/, which depguard's own config names. internal/ holds the
# layout, test/ the old one, which no rule knows.
dir="$work/layout"
mod=github.com/gaqzi/bjornstack/guards/go
in_mod="$mod/depguard/good"
mkdir -p "$dir/miniredis"
printf 'module %s\n\ngo 1.27\n\nrequire github.com/alicebob/miniredis/v2 v2.0.0\n\nreplace github.com/alicebob/miniredis/v2 => ./miniredis\n' "$mod" >"$dir/go.mod"
printf 'module github.com/alicebob/miniredis/v2\n\ngo 1.27\n' >"$dir/miniredis/go.mod"
printf '// Package miniredis is a stub.\npackage miniredis\n\n// Use does nothing.\nfunc Use() {}\n' >"$dir/miniredis/miniredis.go"

# go_file <path> <package>: a file whose body comes from stdin.
go_file() {
	mkdir -p "$(dirname "$dir/$1")"
	{
		printf '// Package %s is a scratch package.\npackage %s\n\n' "${2%_test}" "$2"
		cat
	} >"$dir/$1"
}

# test_file <path> <package> <name> <imported package> <import path>
# <parallel line>: a test that imports and uses one package.
test_file() {
	go_file "$1" "$2" <<EOF
import (
	"testing"

	"$5"
)

func Test$3(t *testing.T) {
	$6
	$4.Use()
}
EOF
}

for pkg in internal/order:order internal/testsetup:testsetup internal/testsetup/a:a test/helper:helper; do
	printf 'func Use() {}\n' | go_file "depguard/good/${pkg%:*}/use.go" "${pkg#*:}"
done
# The module's own test helpers, the only ones the shipped configs know.
printf 'func Use() {}\n' | go_file internal/testsetup/use.go testsetup

bb=depguard/good/internal/test
par='t.Parallel()'
for tree in "$bb" depguard/good/test; do
	printf '' | go_file "$tree/doc.go" test
	test_file "$tree/order_test.go" test_test Order order "$in_mod/internal/order" "$par"
	test_file "$tree/redis_test.go" test_test Redis miniredis github.com/alicebob/miniredis/v2 "$par"
	test_file "$tree/serial_test.go" test_test Serial testsetup "$mod/internal/testsetup" ''
done
# The same two trees at the module root.
for tree in internal/test test; do
	printf '' | go_file "$tree/doc.go" test
	test_file "$tree/redis_test.go" test_test Redis miniredis github.com/alicebob/miniredis/v2 "$par"
	test_file "$tree/serial_test.go" test_test Serial miniredis github.com/alicebob/miniredis/v2 ''
done
test_file "$bb/builders_test.go" test_test Builders a "$in_mod/internal/testsetup/a" "$par"
test_file "$bb/helper_test.go" test_test Helper helper "$in_mod/test/helper" "$par"
test_file "$bb/root_helper_test.go" test_test RootHelper helper "$mod/test/helper" "$par"
printf 'func Use() {}\n' | go_file test/helper/use.go helper
test_file depguard/good/internal/order/order_test.go order_test Unit order "$in_mod/internal/order" ''

# A random UUID in a builder, in testsetup/a and in the old test/a.
for tree in internal/testsetup/a test/a; do
	go_file "depguard/good/$tree/ids.go" a <<'EOF'
import "uuid"

func ID() string { return uuid.New().String() }
EOF
done

# layout_findings: "<check> <file> <detail>" of each finding in $out of a
# rule that matches a path of the layout, sorted.
layout_findings() {
	printf '%s\n' "$out" | sed -n \
		-e "s#^\([^: ]*\.go\):[0-9]*:[0-9]*: import '\([^']*\)' is not allowed from list '\(black-box-no-production-import\|bb-real-infra\)'.*#\3 \1 \2#p" \
		-e 's#^\([^: ]*\.go\):[0-9]*:[0-9]*: Function \([A-Za-z]*\) missing the call to method parallel (paralleltest)$#paralleltest \1 \2#p' \
		-e 's#^\([^: ]*\.go\):[0-9]*:[0-9]*: .*b-builders-static-ids.*#static-ids \1#p' |
		LC_ALL=C sort
}

# layout <config> <want>: run <config> over the layout module.
layout() {
	cp "$here/../$1" "$dir/.golangci.yml"
	out=$(cd "$dir" && GOWORK=off GOPROXY=off golangci-lint run --allow-parallel-runners --max-same-issues=0 --max-issues-per-linter=0 --uniq-by-line=false ./... 2>&1)
	got=$(layout_findings)
	want=$(printf '%s\n' "$2" | LC_ALL=C sort)
	if [ "$got" = "$want" ]; then
		echo "ok $1: its path matches know the layout and not the old one"
	else
		echo "FAIL $1: its path matches know the layout and not the old one; want:"
		printf '%s\n' "$want"
		echo "got:"
		printf '%s\n' "$got"
		printf '%s\n' "$out" | tail -n 15
		status=1
	fi
}

parallel="paralleltest $bb/serial_test.go TestSerial
paralleltest internal/test/serial_test.go TestSerial"
black_box="black-box-no-production-import $bb/builders_test.go $in_mod/internal/testsetup/a
black-box-no-production-import $bb/helper_test.go $in_mod/test/helper
black-box-no-production-import $bb/order_test.go $in_mod/internal/order"
infra="bb-real-infra $bb/redis_test.go github.com/alicebob/miniredis/v2
bb-real-infra internal/test/redis_test.go github.com/alicebob/miniredis/v2
bb-real-infra internal/test/serial_test.go github.com/alicebob/miniredis/v2"
ids="static-ids depguard/good/internal/testsetup/a/ids.go"

layout golangci-core/.golangci.yml "$parallel"
layout paralleltest/.golangci.yml "$parallel"
layout builders-a/.golangci.yml "$ids"
layout conv-bb-real-infra/.golangci.yml "$infra"
# depguard's own config allows only its examples' testsetup and denies
# only its examples' packages.
layout depguard/.golangci.yml "$black_box"
# The shipped configs know the module's own test/ too.
black_box="$black_box
black-box-no-production-import $bb/root_helper_test.go $mod/test/helper"
for shipped in .golangci.yml cmd/bs-guards-go/golangci.yml; do
	layout "$shipped" "$parallel
$black_box
$infra
$ids"
done

exit "$status"
