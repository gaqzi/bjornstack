"""The failure note of a case marked `suspected_flaky(note)` (bs-ydst).

A case that failed once with no code change carries the marker with the note
to print. When its real-git half fails again the note is added to the failure
output; a fake-git failure is deterministic, so it gets none. conftest.py
registers the hook.
"""

import pytest

SUSPECTED_FLAKY_NOTE = (
    "SUSPECTED FLAKY TEST (bs-ydst): this case failed once with no code change "
    "on 2026-12-21. Record on bs-ydst how it failed: paste this output in a "
    'comment (bd comments add bs-ydst "..."), then reopen it '
    "(bd reopen bs-ydst), then rerun."
)


def check_suspected_flaky(items):
    """Fail the session at collection when a marker could never print its note."""
    for item in items:
        marker = item.get_closest_marker("suspected_flaky")
        if marker is None:
            continue
        if "git" not in item.callspec.params if hasattr(item, "callspec") else True:
            raise pytest.UsageError(
                f"{item.nodeid}: suspected_flaky needs the git param"
            )
        if not marker.args:
            raise pytest.UsageError(
                f"{item.nodeid}: suspected_flaky needs its note as an argument"
            )


@pytest.hookimpl(wrapper=True)
def pytest_runtest_makereport(item, call):
    report = yield
    marker = item.get_closest_marker("suspected_flaky")
    if call.when == "call" and report.failed and marker and item.callspec.params["git"] == "real":
        report.longrepr = f"{report.longreprtext}\n\n{marker.args[0]}"
    return report
