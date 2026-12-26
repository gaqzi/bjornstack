"""Clear the git variables a parent git process exports, for every test.

`git rebase --exec script/test` runs the suite with GIT_DIR set, so a
git call a test makes in a temporary directory finds the outer repo
instead of none. Many tests shell out to git (directly, through bd, or
through the code under test), some from session fixtures and setUpClass,
so the variables are cleared once here, when pytest loads this file and
before any fixture or test runs, rather than in each test.
"""

import os
import subprocess

# git names its own location variables, so the list cannot go stale.
GIT_REPO_VARIABLES = subprocess.run(
    ["git", "rev-parse", "--local-env-vars"],
    capture_output=True,
    text=True,
    check=True,
).stdout.split()

for name in GIT_REPO_VARIABLES:
    os.environ.pop(name, None)
