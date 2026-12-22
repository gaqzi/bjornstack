#!/bin/sh
# check.sh reports interfaces with two implementations, or one and a
# testsetup/a double, that have no <pkg>test.<Iface>Test, and
# implementations whose package tests never call it (catalog row
# c-compliance-suite, convention v-compliance-names).
#
# Usage: ./check.sh [packages]   (default ./..., the whole module)
set -eu
here=$(cd "$(dirname "$0")" && pwd)
exec go run -C "$here" ./cmd/conv-compliance-names -C "$PWD" "$@"
