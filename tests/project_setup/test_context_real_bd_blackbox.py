"""Black-box test of script/context --claim against the real bd.

One case, because only the real bd can show that a claim names a bead by its
exact id: the fake bd claims by exact match too, so a test against it cannot
prove that the script refuses a prefix before bd is asked to claim it. The
rules beneath it (what no_bead_message says, when the export is readable) are
pinned in test_context_main_inprocess.py, which is why this file is small.
"""

import json
import shutil
import subprocess
import sys

from project_setup import a
from project_setup.contract.real_bd import bd
from project_setup.scripts import real_bd_env, script_path


def test_a_claim_naming_a_prefix_of_a_real_bead_id_is_refused_and_the_bead_stays_open(
    real_bd_dir,
):
    created = bd(
        real_bd_dir,
        "create",
        "--type",
        "task",
        "--silent",
        "Export one order",
        "--labels",
        "area:api",
    ).splitlines()[-1]
    prefix = created[:-1]
    (real_bd_dir / "script").mkdir()
    shutil.copy(script_path("context"), real_bd_dir / "script" / "context")
    (real_bd_dir / "script" / "context").chmod(0o755)
    (real_bd_dir / ".bjornstack").mkdir()
    (real_bd_dir / ".bjornstack" / "project-areas.json").write_text(
        a.areas_file("api")
    )

    done = subprocess.run(
        [sys.executable, "script/context", prefix, "--claim"],
        cwd=real_bd_dir,
        env=real_bd_env(real_bd_dir),
        capture_output=True,
        text=True,
        check=False,
    )

    statuses = {
        r["id"]: r["status"]
        for r in map(json.loads, bd(real_bd_dir, "export").splitlines())
    }
    assert (done.returncode, done.stderr, done.stdout, statuses) == (
        1,
        f"script/context: no bead {prefix}\n",
        "",
        {created: "open"},
    )
