"""What the real bd does about the dolt remote, which the shim in shims.py mirrors.

The install tests run against a shim bd (shims.FAKE_BD) and backup-plan's
tests against shims.bd_listing_dolt_remotes. These cases fail when the real
bd stops behaving as they assume:

- `bd init` in a git repo with no origin adds no dolt remote and no
  sync.remote;
- an ABSOLUTE local path origin and a file:// origin both become git+file://<path>
  (a relative path is not tested here: backup-plan refuses it); for those two
  origins, unlike the others, sync.remote is the origin as given (the raw path,
  or the file:// url), unquoted, not the git+file:// url;
- `bd config set sync.remote V` writes `sync:` with `    remote: "V"` (quoted,
  nested, 4-space indent) in config.yaml;
- `bd dolt remote add` of the url derived from an https, http, ssh or
  scp-like origin is refused (non-zero, no remote added) unless
  --allow-git-origin is given, while the derived url of a local path or
  file:// origin is added without the flag;
- `bd dolt remote list --json` prints a JSON list of objects with name and url;
- a first `bd dolt push` succeeds against a git+file:// remote (the bare
  repo needs one commit, or the push fails).

Never run with --shared-server: the shared dolt server is the user's. The
origins are local bare repos, except the remote kinds at a reserved .invalid
host, which bd only compares and never contacts, so no case makes a network
connection.
"""

import json
import re
import subprocess

import pytest

from project_setup.built_once import built_once
from project_setup.contract.git_origins import LOCAL_ORIGINS, REFUSED_ORIGINS
from project_setup.contract.test_beads_init_read import real_bd

INIT = (
    "init",
    "--prefix",
    "sh",
    "--non-interactive",
    "--skip-hooks",
    "--skip-agents",
)


def git(directory, *args):
    subprocess.run(
        ["git", "-C", str(directory), *args],
        check=True,
        capture_output=True,
    )


def repo_with_origin(tmp_path, origin):
    directory = tmp_path / "shop"
    directory.mkdir()
    git(directory, "init", "-q")
    if origin is not None:
        git(directory, "remote", "add", "origin", origin)
    return directory


def bare_repo(tmp_path):
    bare = tmp_path / "bare.git"
    git(tmp_path, "init", "-q", "--bare", "-b", "main", str(bare))
    return bare


def initialised(tmp_path, origin):
    directory = repo_with_origin(tmp_path, origin)
    done = real_bd(directory, *INIT)
    assert done.returncode == 0, done.stderr
    return directory


def seedless_bare(entry):
    git(entry, "init", "-q", "--bare", "-b", "main", str(entry / "bare.git"))


@pytest.fixture
def bare_origin(shared_tmp):
    """The bare repo the cached inits name as their origin: no case writes to it."""
    return built_once(shared_tmp, "dolt-bare-origin", seedless_bare) / "bare.git"


@pytest.fixture
def init_copy(copy_of_built, bare_origin, tmp_path):
    """A private copy of the repo after `bd init`, which runs once a run per origin.

    `origin` is None or a git origin url, where {bare} stands for bare_origin.
    """

    def copy(origin):
        url = None if origin is None else origin.format(bare=bare_origin)
        # letters and hyphens only: bd reads a %xx in its own path as an escape
        name = "dolt-init-" + re.sub(r"[^a-z]+", "-", str(origin))
        entry = copy_of_built(name, lambda d: initialised(d, url), tmp_path / name)
        return entry / "shop"

    return copy


def remotes_of(directory):
    done = real_bd(directory, "dolt", "remote", "list", "--json")
    assert done.returncode == 0, done.stderr
    return tuple((r["name"], r["url"]) for r in json.loads(done.stdout))


def sync_remote_of(directory):
    lines = (directory / ".beads" / "config.yaml").read_text().splitlines()
    after = lines[lines.index("sync:") + 1 :] if "sync:" in lines else []
    return after[0].split(": ", 1)[1].strip('"') if after else None


def test_bd_init_in_a_repo_with_a_local_path_or_file_origin_adds_the_dolt_remote_as_git_file(
    real_bd_template, init_copy, bare_origin
):
    by_path = init_copy("{bare}")
    by_url = init_copy("file://{bare}")

    got = (remotes_of(by_path), remotes_of(by_url))

    assert got == ((("origin", f"git+file://{bare_origin}"),),) * 2


def test_bd_init_in_a_repo_with_a_local_path_or_file_origin_writes_the_origin_as_given_as_sync_remote(
    real_bd_template, init_copy, bare_origin
):
    by_path = init_copy("{bare}")
    by_url = init_copy("file://{bare}")

    got = (sync_remote_of(by_path), sync_remote_of(by_url))

    assert got == (str(bare_origin), f"file://{bare_origin}")


def test_bd_config_set_of_sync_remote_writes_it_quoted_and_nested_under_sync(
    real_bd_template, init_copy, tmp_path
):
    directory = init_copy(None)
    remote = f"git+file://{bare_repo(tmp_path)}"

    real_bd(directory, "config", "set", "sync.remote", remote)

    config = (directory / ".beads" / "config.yaml").read_text()
    assert f'sync:\n    remote: "{remote}"\n' in config


def test_bd_init_in_a_repo_with_no_origin_adds_no_dolt_remote_and_no_sync_remote(
    real_bd_template, init_copy
):
    directory = init_copy(None)

    got = (remotes_of(directory), sync_remote_of(directory))

    assert got == ((), None)


def test_bd_dolt_remote_list_json_is_a_list_of_objects_with_a_name_and_a_url(
    real_bd_template, init_copy, bare_origin
):
    directory = init_copy("{bare}")
    remote = f"git+file://{bare_origin}"

    done = real_bd(directory, "dolt", "remote", "list", "--json")

    parsed = json.loads(done.stdout)
    assert (
        done.returncode,
        isinstance(parsed, list),
        [(r["name"], r["url"]) for r in parsed],
    ) == (0, True, [("origin", remote)])


def test_bd_dolt_remote_list_json_of_a_repo_with_no_remote_is_an_empty_list(
    real_bd_template, init_copy
):
    directory = init_copy(None)

    done = real_bd(directory, "dolt", "remote", "list", "--json")

    assert (done.returncode, json.loads(done.stdout)) == (0, [])


def test_a_first_bd_dolt_push_succeeds_against_a_git_file_remote(
    real_bd_template, tmp_path
):
    bare = tmp_path / "bare.git"
    git(tmp_path, "init", "-q", "--bare", "-b", "main", str(bare))
    scratch = tmp_path / "scratch"
    git(tmp_path, "clone", "-q", str(bare), str(scratch))
    git(
        scratch,
        "-c",
        "user.name=Test Author",
        "-c",
        "user.email=author@example.com",
        "commit",
        "-q",
        "--allow-empty",
        "-m",
        "seed",
    )
    git(scratch, "push", "-q", "origin", "HEAD:main")
    directory = initialised(tmp_path, str(bare))

    done = real_bd(directory, "dolt", "push")

    assert done.returncode == 0, done.stderr


@pytest.fixture
def origin_removed(init_copy):
    def removed(origin):
        directory = init_copy(origin)
        done = real_bd(directory, "dolt", "remote", "remove", "origin")
        assert done.returncode == 0, done.stderr
        return directory

    return removed


@pytest.mark.parametrize(
    "origin,remote",
    [o[1:] for o in REFUSED_ORIGINS],
    ids=[o[0] for o in REFUSED_ORIGINS],
)
def test_bd_dolt_remote_add_of_the_derived_url_of_a_remote_origin_is_refused_without_allow_git_origin(
    real_bd_template, origin_removed, origin, remote
):
    directory = origin_removed(origin)

    done = real_bd(directory, "dolt", "remote", "add", "origin", remote)

    assert (done.returncode != 0, remotes_of(directory)) == (True, ())


@pytest.mark.parametrize(
    "origin,remote",
    [o[1:] for o in REFUSED_ORIGINS],
    ids=[o[0] for o in REFUSED_ORIGINS],
)
def test_bd_dolt_remote_add_of_the_derived_url_of_a_remote_origin_succeeds_with_allow_git_origin(
    real_bd_template, origin_removed, origin, remote
):
    directory = origin_removed(origin)

    done = real_bd(
        directory, "dolt", "remote", "add", "origin", remote, "--allow-git-origin"
    )

    assert (done.returncode, remotes_of(directory)) == (0, (("origin", remote),))


@pytest.mark.parametrize(
    "origin", [o[1] for o in LOCAL_ORIGINS], ids=[o[0] for o in LOCAL_ORIGINS]
)
def test_bd_dolt_remote_add_of_the_derived_url_of_a_local_origin_succeeds_without_allow_git_origin(
    real_bd_template, origin_removed, bare_origin, origin
):
    directory = origin_removed(origin)
    remote = f"git+file://{bare_origin}"

    done = real_bd(directory, "dolt", "remote", "add", "origin", remote)

    assert (done.returncode, remotes_of(directory)) == (0, (("origin", remote),))
