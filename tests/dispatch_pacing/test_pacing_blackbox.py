"""pace.sh and usage-tee.sh, black-box: the real scripts, run by subprocess.

Each case writes a usage file (or feeds status line input) in its own tmp
dir, runs the script as an executable, and compares one Outcome. Each case
runs in a fixed zone (TZ=XYZ-02:30) with reset times in 2100, and the
expected local times are literals. The file is small because the scripts
are thin: one case per output shape the dispatch skill reads (PAUSE,
PAUSE_WEEK, OFF stale) and one for the status line fallback.
"""

import json
import os
import subprocess
import time
from dataclasses import dataclass
from pathlib import Path

REPO = Path(__file__).resolve().parents[2]
SCRIPTS = REPO / "plugin" / "skills" / "dispatch" / "script"
HOUR = 3600
# 2100-01-01 10:07:00 UTC, 12:37 in the fixed zone below.
RESET = 4102481220
# 2100-01-01 22:15:00 UTC, 2100-01-02 00:45 in the fixed zone below.
RESET_WEEK = 4102524900
# POSIX TZ string for UTC+02:30: needs no tzdata.
ZONE = "XYZ-02:30"


@dataclass(frozen=True)
class Outcome:
    exit_code: int
    stdout: str


def run(args, tmp_path, stdin=None):
    done = subprocess.run(
        args,
        input=stdin,
        capture_output=True,
        text=True,
        cwd=tmp_path,
        env={**os.environ, "HOME": str(tmp_path), "TZ": ZONE},
    )
    return Outcome(done.returncode, done.stdout)


def usage_file(tmp_path, block, age=0):
    path = tmp_path / "usage.json"
    path.write_text(json.dumps(block))
    if age:
        old = time.time() - age
        os.utime(path, (old, old))
    return path


def test_pace_pauses_at_threshold_with_reset_time(tmp_path):
    reset = RESET
    path = usage_file(
        tmp_path, {"five_hour": {"used_percentage": 97, "resets_at": reset}}
    )

    got = run([SCRIPTS / "pace.sh", "95", path], tmp_path)

    want = Outcome(10, f"PAUSE 97 {reset} 12:37\n")
    assert want == got, "expected PAUSE with the local reset time and exit 10"


def test_pace_is_off_when_the_usage_file_is_six_hours_old(tmp_path):
    reset = RESET
    path = usage_file(
        tmp_path,
        {"five_hour": {"used_percentage": 97, "resets_at": reset}},
        age=6 * HOUR,
    )

    got = run([SCRIPTS / "pace.sh", "95", path], tmp_path)

    want = Outcome(0, "OFF stale\n")
    assert want == got, "expected a stale file to turn pacing off"


def test_pace_pauses_for_the_week_with_reset_date(tmp_path):
    reset = RESET_WEEK
    path = usage_file(
        tmp_path, {"seven_day": {"used_percentage": 96, "resets_at": reset}}
    )

    got = run([SCRIPTS / "pace.sh", "95", path], tmp_path)

    want = Outcome(10, f"PAUSE_WEEK 96 {reset} 2100-01-02 00:45\n")
    assert want == got, "expected PAUSE_WEEK with the local reset date and exit 10"


def test_usage_tee_without_a_command_prints_usage_and_reset(tmp_path):
    reset = RESET
    stdin = json.dumps(
        {"rate_limits": {"five_hour": {"used_percentage": 42.5, "resets_at": reset}}}
    )

    got = run([SCRIPTS / "usage-tee.sh"], tmp_path, stdin=stdin)

    want = Outcome(0, "[usage:42% reset:1237]")
    assert want == got, "expected the usage block as the status line"
