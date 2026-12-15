#!/bin/sh
# c-tool-coverage under convention v-cover-script
# (docs/guards/go-catalog.md, "Conventions that unlock guards"):
# coverage runs through one script, script/cover, which holds the flags
# languages/go.md tool-coverage asks for.
#
# - Outside script/cover, a `go test` command in CI config or a script
#   that passes a coverage flag (-cover, -coverprofile, -coverpkg,
#   -covermode) fails: call script/cover instead.
# - script/cover, when it exists, runs `go test` with -coverpkg=./...,
#   and with -covermode=atomic unless it also passes -race.
#
# Files read under the root: .github/workflows/*, .gitlab-ci.yml,
# .circleci/*, Makefile, *.mk, justfile, Taskfile.y*ml, script/*,
# scripts/*, *.sh. A line ending in a backslash is joined to the next.
#
# Usage: check.sh [root]   (default: .; the repository root)
# Exit: 0 when clean, 1 when anything is flagged.

set -u

root=${1:-.}
root=$(cd "$root" && pwd) || exit 2

status=0
flag() {
	echo "$1"
	status=1
}

# go_tests FILE: print "LINE<TAB>COMMAND" for each `go test` command,
# with backslash continuations joined and LINE the command's first line.
go_tests() {
	awk '
		{
			line = $0
			if (cont == "") start = NR
			if (sub(/\\$/, "", line)) { cont = cont line " "; next }
			cmd = cont line
			cont = ""
			if (cmd ~ /(^|[^[:alnum:]_])go[[:space:]]+test([[:space:]]|$)/)
				printf "%d\t%s\n", start, cmd
		}
	' "$1"
}

has_cover_flag='[[:space:]]-cover(profile|pkg|mode)?([=[:space:]]|$)'

files=$(cd "$root" && find . \
	\( -name .git -o -name vendor -o -name node_modules \) -prune -o \
	-type f \( \
		-path './.github/workflows/*' -o -name .gitlab-ci.yml -o \
		-path './.circleci/*' -o -name Makefile -o -name '*.mk' -o \
		-name justfile -o -name 'Taskfile.y*ml' -o \
		-path './script/*' -o -path './scripts/*' -o -name '*.sh' \
	\) -print | sed 's|^\./||' | sort)

for f in $files; do
	[ "$f" = script/cover ] && continue
	go_tests "$root/$f" | while IFS='	' read -r n cmd; do
		if printf '%s\n' "$cmd" | grep -Eq -- "$has_cover_flag"; then
			echo "$f:$n: coverage flags outside script/cover; run script/cover instead (c-tool-coverage, languages/go.md tool-coverage)"
		fi
	done
done | grep . && status=1

cover="$root/script/cover"
if [ -f "$cover" ]; then
	runs=$(go_tests "$cover")
	if [ -z "$runs" ]; then
		flag "script/cover: runs no go test (c-tool-coverage, languages/go.md tool-coverage)"
	fi
	printf '%s\n' "$runs" | while IFS='	' read -r n cmd; do
		[ -n "$n" ] || continue
		printf '%s\n' "$cmd" | grep -Eq -- '[[:space:]]-coverpkg=\./\.\.\.([[:space:]]|$)' ||
			echo "script/cover:$n: go test without -coverpkg=./...; code only other packages' tests reach shows as uncovered (c-tool-coverage, languages/go.md tool-coverage)"
		printf '%s\n' "$cmd" | grep -Eq -- '[[:space:]]-(covermode=atomic|race)([[:space:]]|$)' ||
			echo "script/cover:$n: go test without -covermode=atomic or -race; parallel tests race on the counters (c-tool-coverage, languages/go.md tool-coverage)"
	done | grep . && status=1
fi

exit "$status"
