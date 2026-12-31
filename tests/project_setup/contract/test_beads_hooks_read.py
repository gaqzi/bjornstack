"""What the real bd does about git hooks and agent files, which the shim in shims.py mirrors.

The install tests run against a shim bd (shims.FAKE_BD). These cases fail
when the real bd stops behaving as the shim assumes: `bd init` with
--skip-hooks --skip-agents leaves core.hooksPath unset and writes no
CLAUDE.md and no .claude/settings.json, and `bd hooks install --beads`
afterwards makes the five hook files and sets core.hooksPath to an ABSOLUTE
path ending in /.beads/hooks (the install then writes the literal
.beads/hooks itself). Never run with --shared-server: the shared dolt
server is the user's.
"""

import subprocess
from dataclasses import dataclass, replace

from project_setup.contract.test_beads_init_read import real_bd
from project_setup.shims import BEADS_HOOK_FILES

UNSET, ABSOLUTE_BEADS_HOOKS, OTHER = "unset", "absolute .beads/hooks", "other"


@dataclass(frozen=True)
class GitRepoWithBd:
    core_hooks_path: str
    claude_md_exists: bool
    settings_exists: bool
    beads_hook_files: tuple


def git_repo_with_bd(**overrides):
    return replace(
        GitRepoWithBd(
            core_hooks_path=UNSET,
            claude_md_exists=False,
            settings_exists=False,
            beads_hook_files=(),
        ),
        **overrides,
    )


def initialised_git_repo(tmp_path):
    directory = tmp_path / "fresh"
    directory.mkdir()
    subprocess.run(["git", "init", "-q"], cwd=directory, check=True)
    done = real_bd(
        directory,
        "init",
        "--prefix",
        "sh",
        "--non-interactive",
        "--skip-hooks",
        "--skip-agents",
    )
    assert done.returncode == 0, done.stderr
    return directory


def observed(directory):
    done = subprocess.run(
        ["git", "config", "--local", "--get", "core.hooksPath"],
        cwd=directory,
        capture_output=True,
        text=True,
        check=False,
    )
    path = done.stdout.strip()
    kind = (
        UNSET
        if not path
        else ABSOLUTE_BEADS_HOOKS
        if path.startswith("/") and path.endswith("/.beads/hooks")
        else OTHER
    )
    hooks = directory / ".beads" / "hooks"
    return GitRepoWithBd(
        core_hooks_path=kind,
        claude_md_exists=(directory / "CLAUDE.md").exists(),
        settings_exists=(directory / ".claude" / "settings.json").exists(),
        beads_hook_files=tuple(
            name for name in BEADS_HOOK_FILES if (hooks / name).is_file()
        ),
    )


def test_bd_init_with_skip_hooks_and_skip_agents_leaves_hooks_path_and_agent_files_alone(
    real_bd_template, tmp_path
):
    directory = initialised_git_repo(tmp_path)

    got = observed(directory)

    assert got == git_repo_with_bd()


def test_bd_hooks_install_beads_makes_the_five_hook_files_and_sets_an_absolute_hooks_path(
    real_bd_template, tmp_path
):
    directory = initialised_git_repo(tmp_path)

    done = real_bd(directory, "hooks", "install", "--beads")
    assert done.returncode == 0, done.stderr

    got = observed(directory)

    assert got == git_repo_with_bd(
        core_hooks_path=ABSOLUTE_BEADS_HOOKS, beads_hook_files=BEADS_HOOK_FILES
    )
