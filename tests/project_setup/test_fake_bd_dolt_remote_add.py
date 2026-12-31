"""The fake bd's `dolt remote add` against a git origin, mirroring the real bd.

shims.FAKE_BD must refuse and accept as the real bd does, and
contract/test_dolt_remote_read.py checks the real bd on the same cases,
imported from contract/git_origins.py: the derived url of an https, http, ssh or
scp-like origin (at a reserved .invalid host, never contacted) is refused
without --allow-git-origin and added with it, and the derived url of a
local path or file:// origin is added without the flag. These run the sh shim directly, in a git
repo with that origin, so they stay fast; the install black-box tests
cover the shim through the installer.
"""

import json
import os
import subprocess

import pytest

from project_setup.contract.git_origins import LOCAL_ORIGINS, REFUSED_ORIGINS
from project_setup.shims import fake_bd_env, shared_home


def fake_bd(directory, env, *args):
    return subprocess.run(
        ["bd", *args],
        cwd=directory,
        env={**os.environ, **env},
        capture_output=True,
        text=True,
        check=False,
    )


def origin_removed(tmp_path, origin):
    directory = tmp_path / "shop"
    directory.mkdir()
    subprocess.run(["git", "-C", str(directory), "init", "-q"], check=True)
    subprocess.run(
        ["git", "-C", str(directory), "remote", "add", "origin", origin], check=True
    )
    env = fake_bd_env(tmp_path, shared_home(tmp_path))
    done = fake_bd(directory, env, "init", "--prefix", "sh", "--non-interactive")
    assert done.returncode == 0, done.stderr
    done = fake_bd(directory, env, "dolt", "remote", "remove", "origin")
    assert done.returncode == 0, done.stderr
    return directory, env


def remotes_of(directory, env):
    done = fake_bd(directory, env, "dolt", "remote", "list", "--json")
    assert done.returncode == 0, done.stderr
    return tuple((r["name"], r["url"]) for r in json.loads(done.stdout))


@pytest.mark.parametrize(
    "origin,remote",
    [o[1:] for o in REFUSED_ORIGINS],
    ids=[o[0] for o in REFUSED_ORIGINS],
)
def test_the_fake_refuses_the_derived_url_of_a_remote_origin_without_allow_git_origin(
    tmp_path, origin, remote
):
    directory, env = origin_removed(tmp_path, origin)

    done = fake_bd(directory, env, "dolt", "remote", "add", "origin", remote)

    assert (done.returncode != 0, remotes_of(directory, env)) == (True, ())


@pytest.mark.parametrize(
    "origin,remote",
    [o[1:] for o in REFUSED_ORIGINS],
    ids=[o[0] for o in REFUSED_ORIGINS],
)
def test_the_fake_adds_the_derived_url_of_a_remote_origin_with_allow_git_origin(
    tmp_path, origin, remote
):
    directory, env = origin_removed(tmp_path, origin)

    done = fake_bd(
        directory,
        env,
        "dolt",
        "remote",
        "add",
        "origin",
        remote,
        "--allow-git-origin",
    )

    assert (done.returncode, remotes_of(directory, env)) == (0, (("origin", remote),))


@pytest.mark.parametrize(
    "origin", [o[1] for o in LOCAL_ORIGINS], ids=[o[0] for o in LOCAL_ORIGINS]
)
def test_the_fake_adds_the_derived_url_of_a_local_origin_without_allow_git_origin(
    tmp_path, origin
):
    bare = tmp_path / "bare.git"
    subprocess.run(["git", "init", "-q", "--bare", str(bare)], check=True)
    directory, env = origin_removed(tmp_path, origin.format(bare=bare))
    remote = f"git+file://{bare}"

    done = fake_bd(directory, env, "dolt", "remote", "add", "origin", remote)

    assert (done.returncode, remotes_of(directory, env)) == (0, (("origin", remote),))
