#!/bin/sh
# check.sh reports exported functions that only tests reach (catalog
# row c-export-for-test, convention v-external-tests).
#
# With every test in package foo_test (go.md test-pkg), a test calls
# only exports. deadcode lists the functions main does not reach, once
# without tests and once with them as roots; an exported function in
# the first list but not the second is reached only by a test, so it
# was exported for one (go.md pkg-internal).
#
# Usage: ./check.sh [packages]   (default ./..., which must hold the
# module's main packages; application modules only)
# Env: DEADCODE, a built deadcode binary to use instead of building one
# from this module (ci builds it from a copy of this module's go.mod and
# go.sum).
set -eu
here=$(cd "$(dirname "$0")" && pwd)
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
if [ -n "${DEADCODE:-}" ]; then
	cp "$DEADCODE" "$tmp/deadcode"
else
	go -C "$here" build -o "$tmp/deadcode" golang.org/x/tools/cmd/deadcode
fi
[ $# -gt 0 ] || set -- ./...
# Each function's line is <package path><tab><position>: <name>.
format='{{$path := .Path}}{{range .Funcs}}{{$path}}{{"\t"}}{{.Position}}: {{.Name}}{{"\n"}}{{end}}'
"$tmp/deadcode" -f "$format" "$@" | sort > "$tmp/without"
"$tmp/deadcode" -test -f "$format" "$@" | sort > "$tmp/with"
# Keep the functions whose name after the last dot is exported, leaving
# out internal/testsetup and the packages below it: they are there for
# tests to reach.
comm -23 "$tmp/without" "$tmp/with" |
	awk -F'\t' '$1 !~ /(^|\/)internal\/testsetup(\/|$)/ { print $2 }' |
	awk -F': ' '{ n = split($2, p, "."); if (p[n] ~ /^[A-Z]/) print $1 ": " $2 " is exported, but only tests reach it; reshape the boundary or move it into an internal/ package (pkg-internal)" }' > "$tmp/found"
cat "$tmp/found"
[ ! -s "$tmp/found" ]
