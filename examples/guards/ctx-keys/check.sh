#!/bin/sh
# b-ctx-key-unexported and b-ctx-background (docs/guards/go-catalog.md,
# build order 25): runs the ctxkeys analyzer over the packages given.
# Usage: check.sh [package pattern...]   (default: ./...)
# Exit: 0 when clean, non-zero when the analyzer reports anything.
set -u
[ "$#" -eq 0 ] && set -- ./...
exec go run ./cmd/ctxkeys "$@"
