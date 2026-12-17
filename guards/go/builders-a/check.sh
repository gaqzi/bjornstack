#!/bin/sh
# b-builders-a and b-builders-static-ids (guards/go/catalog.md,
# build order 22): the builders analyzer, then forbidigo through
# golangci-lint, over the packages given. Both run; the exit is non-zero
# when either reports.
# Usage: check.sh [package pattern...]   (default: ./...)
set -u
[ "$#" -eq 0 ] && set -- ./...
status=0
echo "== builders analyzer (b-builders-a)"
go run ./cmd/builders "$@" || status=1
echo "== golangci-lint forbidigo (b-builders-static-ids)"
golangci-lint run --allow-parallel-runners "$@" || status=1
exit "$status"
