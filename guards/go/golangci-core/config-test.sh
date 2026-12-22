#!/bin/sh
# config-test.sh: black-box scenarios of the shipped golangci-lint
# configs. Each scenario builds a throwaway module under $TMPDIR and
# runs golangci-lint with a shipped config on it. The budget is kept
# small: for golangci-core's parallel rules, the happy path (a unit test
# is left alone) and the unhappy path (a black-box test is still asked
# for t.Parallel()); for revive's exported rule, one module, run under
# each config that carries it, holding both paths.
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

# The same file in a test/a at the module root, a nested test/a and a
# directory that only ends like one (latest/a). In test/a, revive says
# nothing of the undocumented methods of a *Builder type, generic or
# not, and still reports everything else.
dir="$work/builders"
mkdir -p "$dir/test/a" "$dir/internal/order/test/a" "$dir/internal/latest/a"
printf 'module example.com/builders\n\ngo 1.24\n' >"$dir/go.mod"
cat >"$dir/test/a/review.go" <<'EOF'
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
cp "$dir/test/a/review.go" "$dir/internal/order/test/a/review.go"
cp "$dir/test/a/review.go" "$dir/internal/latest/a/review.go"

tail='should have comment or be unexported (revive)'
# still_reported <file>: what revive reports in a test/a copy.
still_reported() {
	printf '%s: exported: exported %s %s\n' \
		"$1" 'method FakeLedger.Post' "$tail" \
		"$1" 'function NewQuoteBuilder' "$tail" \
		"$1" 'function NewReview' "$tail" \
		"$1" 'type QuoteBuilder' "$tail" \
		"$1" 'type Review' "$tail"
}
want=$({
	still_reported internal/latest/a/review.go
	still_reported internal/order/test/a/review.go
	still_reported test/a/review.go
	printf 'internal/latest/a/review.go: exported: exported method %s %s\n' \
		ListBuilder.With "$tail" \
		ReviewBuilder.WithStars "$tail"
} | LC_ALL=C sort)

for shipped in golangci-core/.golangci.yml revive/.golangci.yml .golangci.yml cmd/bs-guards-go/golangci.yml; do
	# Copied into the module, so that paths are matched as they are in a
	# project: relative to the directory that holds the config.
	cp "$here/../$shipped" "$dir/.golangci.yml"
	out=$(cd "$dir" && GOWORK=off golangci-lint run --allow-parallel-runners --max-same-issues=0 ./... 2>&1)
	got=$(printf '%s\n' "$out" | sed -n 's/^\([^ :]*\):[0-9]*:[0-9]*: \(exported: .*(revive)\)$/\1: \2/p' | LC_ALL=C sort)
	if [ "$got" = "$want" ]; then
		echo "ok $shipped: only Builder methods in test/a go without a doc comment"
	else
		echo "FAIL $shipped: only Builder methods in test/a go without a doc comment; want:"
		printf '%s\n' "$want"
		echo "got:"
		printf '%s\n' "$got"
		status=1
	fi
done

exit "$status"
