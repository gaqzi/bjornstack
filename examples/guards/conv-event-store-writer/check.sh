#!/bin/sh
# Convention v-event-store-writer (docs/guards/go-catalog.md,
# "Conventions that unlock guards"): only the event store and the
# projectors write state, so they alone import the database driver.
# Checks row c-replay, violation state-only-from-projectors
# (tenets/design-for-replay.md).
#
# Lists the packages under the given directories whose package doc
# carries the line //bs:projector, writes a copy of .golangci.yml with
# one depguard exclusion per projector directory after the
# "# projectors" line, and runs golangci-lint with it.
#
# Usage: check.sh <dir>...   (run from this directory)
# Exit: golangci-lint's: 0 when clean, 1 when an import is flagged.

set -eu

[ "$#" -gt 0 ] || { echo "usage: check.sh <dir>..." >&2; exit 2; }

projectors=$(grep -rlx --include='*.go' '//bs:projector' "$@" | xargs -r -n1 dirname | sort -u)

conf=.golangci.projectors.yml
trap 'rm -f "$conf"' EXIT
awk -v list="$projectors" '
	{ print }
	/^[[:space:]]*# projectors$/ {
		indent = $0
		sub(/#.*/, "", indent)
		n = split(list, dirs, "\n")
		for (i = 1; i <= n; i++) {
			if (dirs[i] == "") continue
			d = dirs[i]
			sub(/^\.\//, "", d)
			printf "%s- \"!**/%s/**\"\n", indent, d
		}
	}
' .golangci.yml > "$conf"

for d in $projectors; do
	echo "projector: $d"
done

set +e
golangci-lint run --allow-parallel-runners -c "$conf" $(for d in "$@"; do printf '%s/... ' "${d%/}"; done)
