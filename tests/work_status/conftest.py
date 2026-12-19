"""Every test under this folder is marked `work_status`; the black-box file marks its own tests slow."""

from pathlib import Path

import pytest

HERE = Path(__file__).parent


def pytest_collection_modifyitems(items):
    # the hook sees the whole session's items, so the path decides
    for item in items:
        if HERE in item.path.parents:
            item.add_marker(pytest.mark.work_status)
