#!/bin/sh
# Convention v-event-store-writer (guards/go/catalog.md,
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
# A projector directory goes into the config as written, so one with a
# character outside [A-Za-z0-9._~+/-] is refused.
#
# Usage: check.sh <dir>...   (run from this directory)
# Exit: golangci-lint's: 0 when clean, 1 when an import is flagged.
# 2 on a usage error, a file or directory that cannot be read, or a
# projector directory with a character outside the set above.

set -eu

[ "$#" -gt 0 ] || { echo "usage: check.sh <dir>..." >&2; exit 2; }

# find hands the names to the inner shell whole, so a name with a
# newline or a space is checked as one name.
found=$(find -H "$@" -name '*.go' -type f -exec sh -c '
	LC_ALL=C
	for f do
		grep_status=0
		grep -qx "//bs:projector" "$f" || grep_status=$?
		case $grep_status in
		0) ;;
		1) continue ;;
		*) exit 2 ;;
		esac
		dir=${f%/*}
		case $dir in
		*[!A-Za-z0-9._~+/-]*)
			printf "check.sh: projector directory has a character outside [A-Za-z0-9._~+/-]: %s\n" "$dir" >&2
			exit 2
			;;
		esac
		printf "%s\n" "$dir"
	done
' sh {} +) || exit 2
projectors=$(printf '%s\n' "$found" | sort -u)

conf=.golangci.projectors.yml
trap 'rm -f "$conf"' EXIT
# The list goes through ENVIRON, which awk does not decode escapes in.
list=$projectors awk '
	{ print }
	/^[[:space:]]*# projectors$/ {
		indent = $0
		sub(/#.*/, "", indent)
		n = split(ENVIRON["list"], dirs, "\n")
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
