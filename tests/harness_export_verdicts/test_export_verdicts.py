"""evals/story-definition/harness/export-verdicts.sh: exporting review verdicts.

The script is glue between the eval-run beads and a TSV file, so each
case runs it as a process on a copy laid out like the repo, with a
file-backed stub bd on PATH. The stub supports only the one call the
script may make, `bd list --all --label eval-run --json --limit 0`;
any other call or arguments fail it.
"""

import json
import os
import shutil
import subprocess
import sys
from pathlib import Path

import pytest

SCRIPT = (
    Path(__file__).resolve().parents[2]
    / "evals"
    / "story-definition"
    / "harness"
    / "export-verdicts.sh"
)

BD_STUB = f"""#!{sys.executable}
import json, os, sys

args = sys.argv[1:]

if args == ["list", "--all", "--label", "eval-run", "--json", "--limit", "0"]:
    with open(os.environ["BD_STORE"]) as f:
        print(f.read())
else:
    sys.stderr.write("bd stub: unexpected call: %r\\n" % (args,))
    sys.exit(1)
"""

SEEDED = "p9-r9\tpass\talready exported\n"


@pytest.fixture
def layout(tmp_path):
    harness = tmp_path / "repo" / "evals" / "story-definition" / "harness"
    harness.mkdir(parents=True)
    (tmp_path / "repo" / "evals" / "story-definition" / "hand-scores").mkdir()
    shutil.copy(SCRIPT, harness / "export-verdicts.sh")
    bin_dir = tmp_path / "bin"
    bin_dir.mkdir()
    (bin_dir / "bd").write_text(BD_STUB)
    (bin_dir / "bd").chmod(0o755)
    return tmp_path


def run_bead(title, status, notes=None):
    bead = {"title": title, "status": status}
    if notes is not None:
        bead["notes"] = notes
    return bead


def store(layout, *beads):
    (layout / "beads.json").write_text(json.dumps(list(beads)))


def export(layout):
    env = {
        **os.environ,
        "PATH": f"{layout / 'bin'}{os.pathsep}{os.environ['PATH']}",
        "BD_STORE": str(layout / "beads.json"),
    }
    return subprocess.run(
        [
            "bash",
            str(layout / "repo" / "evals" / "story-definition" / "harness"
                / "export-verdicts.sh"),
        ],
        cwd=layout / "repo",
        env=env,
        capture_output=True,
        text=True,
    )


def reviews_path(layout):
    return (
        layout / "repo" / "evals" / "story-definition" / "hand-scores" / "reviews.tsv"
    )


def reviews(layout):
    return reviews_path(layout).read_text()


def test_a_reviewed_run_is_exported_as_the_first_line_with_no_header(layout):
    store(layout, run_bead("p1-r1", "closed", "Verdict: pass stories match the spec"))

    result = export(layout)

    assert result.returncode == 0, result.stderr
    assert "p1-r1\tpass\tstories match the spec\n" == reviews(layout)


def test_a_re_reviewed_run_exports_its_newest_verdict_only(layout):
    store(layout, run_bead("p1-r1", "closed", "Verdict: pass stories match the spec"))
    export(layout)
    store(
        layout,
        run_bead(
            "p1-r1",
            "closed",
            "Verdict: pass stories match the spec\nVerdict: fail misses the UTC rule",
        ),
    )

    result = export(layout)

    assert result.returncode == 0, result.stderr
    assert "p1-r1\tfail\tmisses the UTC rule\n" == reviews(layout)


def test_exporting_twice_leaves_one_row_for_the_run(layout):
    store(layout, run_bead("p1-r1", "closed", "Verdict: pass stories match the spec"))
    export(layout)

    result = export(layout)

    assert result.returncode == 0, result.stderr
    assert "p1-r1\tpass\tstories match the spec\n" == reviews(layout)


def test_an_open_run_is_left_out(layout):
    store(
        layout,
        run_bead("p1-r1", "closed", "Verdict: pass stories match the spec"),
        run_bead("p1-r3", "open", "Verdict: fail not yet closed"),
    )

    result = export(layout)

    assert result.returncode == 0, result.stderr
    assert "p1-r1\tpass\tstories match the spec\n" == reviews(layout)


def test_rows_are_exported_sorted_by_run_name(layout):
    store(
        layout,
        run_bead("p1-r2", "closed", "Verdict: pass second run is fine"),
        run_bead("p1-r1", "closed", "Verdict: fail first run is not"),
    )

    result = export(layout)

    assert result.returncode == 0, result.stderr
    assert (
        "p1-r1\tfail\tfirst run is not\np1-r2\tpass\tsecond run is fine\n"
        == reviews(layout)
    )


@pytest.mark.parametrize(
    "notes",
    [
        pytest.param(None, id="no notes"),
        pytest.param("looked at it on the phone", id="notes without a verdict"),
    ],
)
def test_a_closed_run_with_no_verdict_is_refused_and_the_file_is_unchanged(
    layout, notes
):
    reviews_path(layout).write_text(SEEDED)
    store(
        layout,
        run_bead("p1-r1", "closed", "Verdict: pass stories match the spec"),
        run_bead("p1-r2", "closed", notes),
    )

    result = export(layout)

    assert (True, True, SEEDED) == (
        result.returncode != 0,
        "p1-r2 is closed with no Verdict line" in result.stderr,
        reviews(layout),
    )


def test_a_score_other_than_pass_or_fail_is_refused_and_the_file_is_unchanged(layout):
    reviews_path(layout).write_text(SEEDED)
    store(
        layout,
        run_bead("p1-r1", "closed", "Verdict: pass stories match the spec"),
        run_bead("p1-r4", "closed", "Verdict: maybe close to the spec"),
    )

    result = export(layout)

    assert (True, True, SEEDED) == (
        result.returncode != 0,
        "p1-r4 has score 'maybe', not pass or fail" in result.stderr,
        reviews(layout),
    )
