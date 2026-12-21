"""What it takes to run a dispatch script in-process on the fake git.

The script is loaded by path (it has no .py), and its `subprocess` module is
replaced by GitOnly, which answers every `["git", ...]` call from one FakeGit.
"""

import importlib.machinery
import importlib.util
import os
import subprocess
import sys
from pathlib import Path

REBASE_SCRIPT = (
    Path(__file__).resolve().parents[2]
    / "plugin"
    / "skills"
    / "dispatch"
    / "script"
    / "rebase-and-exec-per-commit"
)
CLEANUP_SCRIPT = REBASE_SCRIPT.with_name("cleanup-landed")
SQUASH_SCRIPT = REBASE_SCRIPT.with_name("squash-fixups")
FAST_FORWARD_SCRIPT = REBASE_SCRIPT.with_name("fast-forward")
SAVE_DIFF_SCRIPT = REBASE_SCRIPT.with_name("save-diff")
MAKE_LEDGER_SCRIPT = REBASE_SCRIPT.with_name("make-ledger")


def load_script(path):
    loader = importlib.machinery.SourceFileLoader(
        path.name.replace("-", "_"), str(path)
    )
    module = importlib.util.module_from_spec(
        importlib.util.spec_from_loader(loader.name, loader)
    )
    loader.exec_module(module)
    return module


class GitOnly:
    """Stands in for the script's `subprocess`: every call is a git call, run in the current directory."""

    PIPE = subprocess.PIPE
    STDOUT = subprocess.STDOUT

    def __init__(self, fake):
        self._fake = fake
        self.children = []

    def run(self, argv, **kwargs):
        return self._fake.run(argv[1:], os.getcwd(), kwargs.get("env") or os.environ)

    def Popen(self, argv, **kwargs):
        env = kwargs.get("env") or os.environ
        # real git inherits the script's stderr unless asked to merge it into stdout
        merge = kwargs.get("stderr") == subprocess.STDOUT
        proc = self._fake.popen(
            argv[1:], os.getcwd(), env, stderr=sys.stderr, merge_stderr=merge
        )
        self.children.append(proc)
        return proc
