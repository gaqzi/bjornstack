#!/bin/sh
# Creates a throwaway beads database for check.sh's examples, so the
# example does not depend on this repository's beads. Prints the
# directory; pass it to check.sh as BEADS_DIR.
#
#   demo-agreed   closed: the deviation was agreed
#   demo-pending  open: the agreement is still being discussed
#
# bd init writes agent files (AGENTS.md, CLAUDE.md) next to .beads,
# which is why this runs in a temporary directory.

set -eu

# The scratch repository must not inherit a repository from the caller
# (a rebase --exec exports GIT_DIR, which would make git init and bd
# act on the caller's repository).
unset GIT_DIR GIT_WORK_TREE GIT_INDEX_FILE GIT_PREFIX

dir=$(mktemp -d)
cd "$dir"
git init -q
bd init --prefix demo --non-interactive --skip-hooks >/dev/null 2>&1
bd create "Allow the zero value as unset for Status" --id demo-agreed --silent >/dev/null
bd close demo-agreed --reason "agreed in review" >/dev/null
bd create "Allow a package-level cache" --id demo-pending --silent >/dev/null
echo "$dir"
