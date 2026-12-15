# conv-agreed-deviation

The guard that convention **v-agreed-deviation** unlocks: a CI script
that fails a deviating nolint with no agreement bead, or one whose bead
does not exist or is still open. Convention rank 24 in "Conventions
that unlock guards", `docs/guards/go-catalog.md`; it unlocks row
`c-pbp-review`, the half "a reference exists".

## The convention

A nolint that deviates from a rule (not one of the rule's own allowed
cases, such as errcheck's `_` that cannot fail) names the bead where a
second person agreed to it:

```go
Unset Status = iota //nolint:enumstart // zero is the unset state (agreed demo-agreed)
```

## Rule enforced

- `tenets/practicality-beats-purity.md`, violation
  **self-approved-deviation**: documenting the tradeoff but skipping
  peer review, so the exception was never stress-tested by someone who
  could push back. The script checks that a reference to an agreement
  exists and the agreement is closed; whether the agreement stress-tested
  the deviation stays judgment.

## What it reports

`LINTERS="a b" BEADS_DIR=<dir> check.sh [dir]` greps the `.go` files
under `dir` for `//nolint:<list>`. A nolint naming one of `LINTERS`
(the configured set whose nolints are deviations) fails when:

- its line has no `(agreed <bead-id>)`;
- `bd -C "$BEADS_DIR" show <id> --json` answers
  `{"error": "no issues found ..."}`: the bead does not exist;
- the bead's `.[0].status` is anything but `closed`.

A nolint for any other linter is left to a-nolint-reason
(`guards/nolint-reason`, nolintlint's `require-explanation`). Exit 0
when clean, 1 when a nolint is reported, 2 on a usage error or when bd
cannot answer (no beads project in `BEADS_DIR`, a database that is
down): an unreadable bead is not reported as missing.

`demo-beads.sh` creates a throwaway beads project in a temporary
directory, with `demo-agreed` closed and `demo-pending` open, and
prints its path, so the example does not depend on this repository's
beads. (`bd init` also writes `AGENTS.md` and `CLAUDE.md` beside
`.beads`, which is why it runs in a temporary directory.)

## Protocol handoff

- **Convention:** When a nolint deviates from a rule, rather than
  taking one of the rule's own allowed cases, name in its reason the
  bead where a second person agreed to it, as `(agreed <bead-id>)`,
  and close that bead once agreed.

  ```go
  Unset Status = iota //nolint:enumstart // zero is the unset state (agreed bs-a1b2)
  ```

- **Rule ids:**
  - c-pbp-review: `tenets/practicality-beats-purity.md`
    self-approved-deviation § Practicality Beats Purity.
- **Guard covers:**
  - c-pbp-review: a nolint for a linter in the configured `LINTERS`
    set with no `(agreed <bead-id>)`, or naming a bead that does not
    exist or is not closed.
- **Protocol keeps:**
  - c-pbp-review: whether the agreement stress-tested the deviation
    (any closed bead passes, one closed by the author or closed as
    rejected included); which linters' nolints count as deviations,
    set once in `LINTERS`; a nolint with no linter list, left to
    a-nolint-reason.

## Commands

Run from this directory, with bd and jq on PATH:

```sh
B=$(sh demo-beads.sh)
LINTERS="enumstart gochecknoglobals" BEADS_DIR=$B sh check.sh bad
LINTERS="enumstart gochecknoglobals" BEADS_DIR=$B sh check.sh good
rm -rf "$B"
```

Output on `bad/` (verbatim, exit 1):

```
bad/status.go:12: nolint:enumstart deviates from a rule with no (agreed <bead-id>) in its reason (c-pbp-review)
bad/status.go:17: nolint:gochecknoglobals names bead demo-pending, which is open: the deviation is not agreed yet (c-pbp-review)
bad/status.go:20: nolint:gochecknoglobals names bead demo-nosuch, which does not exist (c-pbp-review)
```

`bad/status.go:26`, `//nolint:errcheck // bytes.Buffer.WriteString
never fails`, is errcheck's allowed case and is not reported.

Output on `good/`: nothing, exit 0. With `BEADS_DIR` set to an empty
temporary directory the script prints `check.sh: could not read bead
demo-agreed from /tmp/tmp.hJbV83dM7f` and exits 2.

## bd as a CI check (checked with bd on 2026-12-15)

- `bd show <id> --json` prints a one-element array; `.[0].status` was
  `"closed"` for a closed bead and `"open"` for an open one, exit 0.
- An unknown id exits 1, prints "Issue demo-missing not found" on
  stderr and `{"error": "no issues found matching the provided IDs",
  ...}` on stdout.
- `bd -C <dir>` reads the project in `dir`; a dir with no project exits
  1 with "no beads project found" and no JSON.
- `bd init` uses an embedded Dolt engine by default, so the demo
  project needs no server; this repository's own beads run on a server,
  whose circuit breaker failed one `bd show` during this work ("dolt
  circuit breaker is open: server appears down"). A CI job reading
  beads needs that database reachable, and exit 2 keeps such a failure
  from reading as "bead does not exist".

## False positives and negatives

- False negative: a deviation for a linter not in `LINTERS` needs no
  agreement. Which nolints count as deviations stays judgment, made
  once in the list.
- False negative: any closed bead satisfies the check, whatever it
  says and whoever closed it, the author included; a bead closed as
  rejected passes too.
- False negative: a `//nolint` with no linter list (`//nolint // why`)
  is not read; nolintlint's `require-specific` (a-nolint-reason) fails
  it first.
- False positive: a line holding `//nolint:` inside a string literal
  is read as a directive.

## Cost and conflict

Cost: medium, a bead per deviation, and CI access to the beads
database. Conflict: none; it is heavier than `languages/go.md`
**err-check** ("Go pitfalls") asks for its allowed case, "with a
comment saying why", which is why errcheck is not in `LINTERS` here.

## Tried / didn't work

- No approach failed outright. The first draft read any failed
  `bd show` as a missing bead; after this repository's own database
  failed one `bd show` with its circuit breaker open, the script was
  changed to tell the two apart by bd's JSON `error`, before any run
  showed the wrong report. The empty-directory run above confirms the
  exit 2.
