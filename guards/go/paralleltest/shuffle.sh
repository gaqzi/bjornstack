#!/bin/sh
# a-shuffle: tests pass in any order and in parallel, twice over.
# Usage: ./shuffle.sh ./good/...
set -eu
exec go test -race -shuffle=on -count=2 "$@"
