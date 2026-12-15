#!/bin/sh
# b-flag-names and b-flags-in-main (docs/guards/go-catalog.md, build
# order 24): runs the flagnames analyzer over the packages given.
# Usage: check.sh [package pattern...]   (default: ./...)
# Exit: 0 when clean, non-zero when the analyzer reports anything.
set -u
[ "$#" -eq 0 ] && set -- ./...
exec go run ./cmd/flagnames "$@"
