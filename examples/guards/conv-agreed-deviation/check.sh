#!/bin/sh
# Convention v-agreed-deviation (docs/guards/go-catalog.md,
# "Conventions that unlock guards"): a nolint that deviates from a rule
# names the bead where a second person agreed to it,
# `//nolint:<linter> // <why> (agreed <bead-id>)`. Checks row
# c-pbp-review (tenets/practicality-beats-purity.md,
# self-approved-deviation): for a nolint naming one of LINTERS,
#
# - a reason with no "(agreed <bead-id>)" fails;
# - a bead that does not exist fails;
# - a bead that is not closed fails: the agreement is not reached.
#
# Which linters count as deviations is configured, because some
# nolints are a rule's own allowed case (errcheck's `_` on a call that
# cannot fail, languages/go.md err-check), and those need only a reason
# (a-nolint-reason).
#
# The bead is read with `bd -C "$BEADS_DIR" show <id> --json`.
#
# Usage: LINTERS="a b" [BEADS_DIR=dir] check.sh [dir]   (default: .)
# Exit: 0 when clean, 1 when a nolint is flagged, 2 on a usage error
# or when bd cannot answer.

set -u

root=${1:-.}
beads=${BEADS_DIR:-.}
[ -n "${LINTERS:-}" ] || { echo "check.sh: set LINTERS to the linters whose nolints are deviations" >&2; exit 2; }
[ -d "$root" ] || { echo "check.sh: no directory $root" >&2; exit 2; }
command -v jq >/dev/null || { echo "check.sh: needs jq" >&2; exit 2; }

status=0
# Each hit: file:line:text, from a nolint directive with a linter list.
hits=$(grep -rnE --include='*.go' '//nolint:[A-Za-z0-9_,-]+' "$root" | sort -t: -k1,1 -k2,2n)

while IFS= read -r hit; do
	[ -n "$hit" ] || continue
	pos=${hit%%:*}
	rest=${hit#*:}
	pos="$pos:${rest%%:*}"
	text=${rest#*:}

	names=$(printf '%s\n' "$text" | sed -E 's|.*//nolint:([A-Za-z0-9_,-]+).*|\1|' | tr ',' ' ')
	deviation=''
	for n in $names; do
		for l in $LINTERS; do
			[ "$n" = "$l" ] && deviation=$n
		done
	done
	[ -n "$deviation" ] || continue

	id=$(printf '%s\n' "$text" | sed -nE 's|.*\(agreed ([A-Za-z0-9]+-[A-Za-z0-9.]+)\).*|\1|p')
	if [ -z "$id" ]; then
		echo "$pos: nolint:$deviation deviates from a rule with no (agreed <bead-id>) in its reason (c-pbp-review)"
		status=1
		continue
	fi

	if ! json=$(bd -C "$beads" show "$id" --json 2>/dev/null); then
		# bd prints {"error": "no issues found ..."} for an unknown id;
		# anything else (no database, a server that is down) is not an
		# answer about the bead.
		case $(printf '%s\n' "$json" | jq -r '.error? // empty' 2>/dev/null) in
		"no issues found"*)
			echo "$pos: nolint:$deviation names bead $id, which does not exist (c-pbp-review)"
			status=1
			continue
			;;
		esac
		echo "check.sh: could not read bead $id from $beads" >&2
		exit 2
	fi
	state=$(printf '%s\n' "$json" | jq -r '.[0].status')
	if [ "$state" != closed ]; then
		echo "$pos: nolint:$deviation names bead $id, which is $state: the deviation is not agreed yet (c-pbp-review)"
		status=1
	fi
done <<HITS
$hits
HITS

exit "$status"
