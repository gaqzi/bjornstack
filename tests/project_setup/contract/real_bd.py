"""The real bd, and reading its bulk-read answer, shared by the contract cases."""

import json
import subprocess

from project_setup.scripts import real_bd_env

TIME_KEYS = (
    "created_at",
    "updated_at",
    "closed_at",
    "started_at",
    "heartbeat_at",
    "lease_expires_at",
)
PEOPLE = {"owner": "OWNER", "created_by": "AUTHOR", "assignee": "AUTHOR"}


def normalised(record, ids):
    def walk(value):
        if isinstance(value, dict):
            return {k: scrub(k, walk(v)) for k, v in value.items()}
        if isinstance(value, list):
            return [walk(v) for v in value]
        return ids.get(value, value) if isinstance(value, str) else value

    def scrub(key, value):
        if key in TIME_KEYS:
            return "TIME"
        return PEOPLE.get(key, value)

    return walk(record)


def read_by_id(answer, id):
    records = [json.loads(line) for line in answer.splitlines() if line.strip()]
    return next(r for r in records if r["id"] == id)


def bd(real_bd_dir, *args):
    done = subprocess.run(
        ["bd", *args],
        cwd=real_bd_dir,
        env=real_bd_env(real_bd_dir),
        capture_output=True,
        text=True,
        check=True,
    )
    return done.stdout
