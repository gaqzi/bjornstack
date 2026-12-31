"""Black-box test of script/local/context.py, run as a subprocess against a fake bd.

One case: the real entry point `script/context <id>` imports the repo's
script/local/context.py, calls its context_after last and exits with what it
returned. Every other row of the local-module story (the knobs, the --area
hook, the refused call, the comment-only invariant) is proved in-process in
test_context_local_inprocess.py, which is why this file is small.
"""

import shutil
import subprocess

import pytest

from project_setup import a
from project_setup.scripts import env_with_first_on_path, script_path

pytestmark = pytest.mark.slow


def test_the_entry_point_runs_the_local_hook_last_and_exits_with_what_it_returned(
    repo, fake_bin, tmp_path
):
    (repo / ".beads" / "workflow-project-areas.json").write_text(
        a.areas()
        .with_area("api", loads=["core"])
        .with_area("core")
        .with_area("web")
        .text()
    )
    (repo / "script" / "local").mkdir()
    (repo / "script" / "local" / "context.py").write_text(
        "def context_after(bead_id, areas):\n"
        "    print('after', bead_id or '-', *areas)\n"
        "    return 3\n"
    )
    records = tmp_path / "answer"
    records.write_text(a.jsonl(a.bead().build()), encoding="utf-8")
    shutil.copy(script_path("context"), repo / "script" / "context")
    (repo / "script" / "context").chmod(0o755)

    done = subprocess.run(
        ["script/context", "rb-b1"],
        cwd=repo,
        env=env_with_first_on_path(fake_bin, BD_FAKE_RECORDS=str(records)),
        capture_output=True,
        text=True,
        check=False,
    )

    assert (done.returncode, done.stdout.splitlines()[-1]) == (
        3,
        "after rb-b1 api core",
    )
