"""A stand-in for `bd` that answers only the calls the contract suite covers.

The conftest installs this file's source as an executable named `bd`.
BD_FAKE_RECORDS names a file whose bytes are the answer of `bd export`.
`bd update --claim -- <id>` rewrites that file: the bead becomes in_progress
and gets an assignee, started_at, heartbeat_at and lease_expires_at, and its
updated_at moves, as a real bd claim does.
BD_FAKE_FAIL, when set, makes a covered call print that text on stderr as
bytes (a lone surrogate in it, as os.environ decodes a stray byte, goes out
as that byte) and exit 1. COVERED lists every covered call as an argv pattern, where the token
ID matches any one argument and hands it to the call. Any other call, and a
claim of an id the records file lacks, exits 97 and names itself on stderr
without touching the records file.
BD_FAKE_CLAIM_FAILS, when set, fails only `bd update --claim -- <id>`: it prints
that text on stderr as bytes, as BD_FAKE_FAIL does, and exits 1, leaving the
records file as it was. `bd export` is unaffected.
BD_FAKE_FIRST_EXPORT_FAILS names a marker file. The first `bd export` finds it
absent, creates it and fails as BD_FAKE_FAIL does (text "bd: first export
failed"); every later call, export or claim, answers normally.
"""

import json
import os
import sys

CLAIMED_AT = "2026-11-01T10:00:00Z"
LEASE_ENDS_AT = "2026-11-01T10:05:00Z"


def export():
    path = os.environ.get("BD_FAKE_RECORDS")
    if path:
        with open(path, "rb") as answer:
            sys.stdout.buffer.write(answer.read())
    return 0


class NotCovered(Exception):
    pass


def claimed(record):
    return {
        **record,
        "assignee": "Author",
        "status": "in_progress",
        "updated_at": CLAIMED_AT,
        "started_at": CLAIMED_AT,
        "lease_expires_at": LEASE_ENDS_AT,
        "heartbeat_at": CLAIMED_AT,
    }


def claim(bead_id):
    path = os.environ["BD_FAKE_RECORDS"]
    with open(path) as answer:
        records = [
            json.loads(line) for line in answer.read().splitlines() if line.strip()
        ]
    if bead_id not in [r["id"] for r in records]:
        raise NotCovered
    rewritten = [claimed(r) if r["id"] == bead_id else r for r in records]
    with open(path, "w") as answer:
        answer.write("".join(json.dumps(r) + "\n" for r in rewritten))
    return 0


COVERED = {
    ("export",): export,
    ("update", "--claim", "--", "ID"): claim,
}


def covered_call(argv):
    for pattern, call in COVERED.items():
        if len(pattern) == len(argv) and all(
            p in ("ID", x) for p, x in zip(pattern, argv)
        ):
            ids = [x for p, x in zip(pattern, argv) if p == "ID"]
            return lambda: call(*ids)
    return None


def refuse(argv):
    sys.stderr.write(
        "fake bd: call not covered by the contract: " + " ".join(argv) + "\n"
    )
    return 97


def main(argv):
    call = covered_call(argv)
    if call is None:
        return refuse(argv)
    marker = os.environ.get("BD_FAKE_FIRST_EXPORT_FAILS")
    if marker is not None and argv == ["export"] and not os.path.exists(marker):
        open(marker, "w").close()
        sys.stderr.write("bd: first export failed\n")
        return 1
    claim_failure = os.environ.get("BD_FAKE_CLAIM_FAILS")
    if claim_failure is not None and argv[:3] == ["update", "--claim", "--"]:
        sys.stderr.buffer.write(os.fsencode(claim_failure) + b"\n")
        return 1
    failure = os.environ.get("BD_FAKE_FAIL")
    if failure is not None:
        sys.stderr.buffer.write(os.fsencode(failure) + b"\n")
        return 1
    try:
        return call()
    except NotCovered:
        return refuse(argv)


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
