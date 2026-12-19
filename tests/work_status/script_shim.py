"""Where the work-status scripts live, and a loader for them (they have no .py)."""

import importlib.machinery
import importlib.util
from pathlib import Path

SCRIPT_DIR = (
    Path(__file__).resolve().parents[2] / "plugin" / "skills" / "work-status" / "script"
)
WRITE_RECORD = SCRIPT_DIR / "write-record"
LIST_RECORDS = SCRIPT_DIR / "list-records"


def load_script(path):
    loader = importlib.machinery.SourceFileLoader(
        path.name.replace("-", "_"), str(path)
    )
    module = importlib.util.module_from_spec(
        importlib.util.spec_from_loader(loader.name, loader)
    )
    loader.exec_module(module)
    return module
