#!/bin/sh
# check.sh reports exported error identities that no errors.Is,
# errors.As or errors.AsType call outside tests names (catalog row
# c-err-identity, convention v-errors-is-as).
#
# Usage: ./check.sh [packages]   (default ./..., the whole module)
set -eu
here=$(cd "$(dirname "$0")" && pwd)
exec go run -C "$here" ./cmd/conv-errors-is-as -C "$PWD" "$@"
