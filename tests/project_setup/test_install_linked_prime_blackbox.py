"""Black-box tests of script/install when .beads/PRIME.md is linked to another file.

Black-box only, with no unit layer beneath it: the installer is a sh script
with no functions to call, so its one entry point is the command line. The
file is small because the story has one rule here, a table of four starts
(no install or installed at R1, each with a symlink or a second hard link of
a file holding "# Shared notes"). Writing PRIME.md would write through the
link into the other file, so the installer refuses before its first write,
with exit 3 (exit 1 stays for the other refusals, which the refusals file
pins). The state read back is the exit code, the refusal line, every byte
under the test's tmp dir (the repo, the release chain, the other file and
any leftover temp file) and the other file's text.
The first row of the table is the default state.
"""

import os
import stat
from dataclasses import dataclass, replace

import pytest

from project_setup import a
from project_setup.installer import API_AND_WEB_AREAS, run_install_on_chain

pytestmark = pytest.mark.slow

SHARED_NOTES = "# Shared notes\n"
SYMLINK_REFUSAL = ".beads/PRIME.md is a symlink; nothing was written"
HARD_LINK_REFUSAL = (
    ".beads/PRIME.md is hard-linked to another file; nothing was written"
)


@dataclass(frozen=True)
class LinkedPrime:
    exit_code: int
    says: str
    changed: tuple
    other_file: str


def linked_prime(**overrides):
    return replace(
        LinkedPrime(
            exit_code=3, says=SYMLINK_REFUSAL, changed=(), other_file=SHARED_NOTES
        ),
        **overrides,
    )


def bytes_under(root):
    """Every path under root (not following links) mapped to its bytes, a link's target, or 'dir'."""

    def content(path):
        info = path.lstat()
        if stat.S_ISLNK(info.st_mode):
            return ("link", os.readlink(path))
        if stat.S_ISDIR(info.st_mode):
            return "dir"
        return path.read_bytes()

    return {str(p.relative_to(root)): content(p) for p in root.rglob("*")}


def changed_between(before, after):
    return tuple(
        sorted(p for p in before.keys() | after.keys() if before.get(p) != after.get(p))
    )


def install_over_linked_prime(tmp_path, installed_at, link):
    other = tmp_path / "other.md"
    other.write_text(SHARED_NOTES)
    chain = a.release_chain().with_current("R2").build(tmp_path / "releases")
    builder = a.repo()
    if installed_at:
        builder = builder.with_release_installed(chain, installed_at)
    root = link(builder, other).build(tmp_path / "repo")
    before = bytes_under(tmp_path)

    ran = run_install_on_chain(root, chain, "--areas", API_AND_WEB_AREAS)

    return LinkedPrime(
        exit_code=ran.exit_code,
        says=next(
            (m for m in (SYMLINK_REFUSAL, HARD_LINK_REFUSAL) if m in ran.output), ""
        ),
        changed=changed_between(before, bytes_under(tmp_path)),
        other_file=other.read_text(),
    )


def symlink(builder, other):
    return builder.with_symlink(".beads/PRIME.md", other)


def hard_link(builder, other):
    return builder.with_hard_link(".beads/PRIME.md", other)


LINKED = [
    pytest.param(
        None,
        symlink,
        linked_prime(),
        id="a symlinked PRIME.md with no install is refused",
    ),
    pytest.param(
        "R1", symlink, linked_prime(), id="a symlinked PRIME.md at R1 is refused"
    ),
    pytest.param(
        None,
        hard_link,
        linked_prime(says=HARD_LINK_REFUSAL),
        id="a hard-linked PRIME.md with no install is refused",
    ),
    pytest.param(
        "R1",
        hard_link,
        linked_prime(says=HARD_LINK_REFUSAL),
        id="a hard-linked PRIME.md at R1 is refused",
    ),
]


@pytest.mark.parametrize("installed_at, link, want", LINKED)
def test_a_linked_prime_md_is_refused_with_exit_3_and_nothing_is_written(
    tmp_path, installed_at, link, want
):
    got = install_over_linked_prime(tmp_path, installed_at, link)

    assert got == want
