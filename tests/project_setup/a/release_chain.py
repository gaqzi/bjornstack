"""A release directory of three releases, R1 <- R2 <- R3, written into a tmp dir.

The installer reads it through PROJECT_SETUP_RELEASES. Every shipped body
names its release, so a test can tell which release wrote a file. A
migration is a `migrate` sh file in the release dir; it appends the
release's name to .beads/migrated, or exits 1 when it is the failing one.
"""

import hashlib
import json
import shutil

from project_setup.scripts import SKILL_DIR

NAMES = ("R1", "R2", "R3")
PARENTS = {"R1": None, "R2": "R1", "R3": "R2"}
CURRENT = "R3"
OPEN_MARKER = "<!-- workflow:project-setup -->"
CLOSE_MARKER = "<!-- /workflow:project-setup -->"
# The chain's releases and the shipped releases up to 590baeff write the two
# above; the current release writes these.
CURRENT_OPEN_MARKER = "<!-- bjornstack:project-setup -->"
CURRENT_CLOSE_MARKER = "<!-- /bjornstack:project-setup -->"


def marked(body):
    """body between the marker lines of the chain's releases; body ends in a newline."""
    return f"{OPEN_MARKER}\n{body}{CLOSE_MARKER}\n"


def marked_as_current(body):
    """body between the current release's marker lines."""
    return f"{CURRENT_OPEN_MARKER}\n{body}{CURRENT_CLOSE_MARKER}\n"


def context_of(name):
    return f"#!/bin/sh\n# script/context of {name}\n"


def decisions_of(name):
    return f"#!/bin/sh\n# script/decisions of {name}\n"


def fmt_of(name):
    return f"#!/bin/sh\n# script/fmt of {name}\n"


def markdown_of(name):
    return f"#!/bin/sh\n# script/fmt.d/markdown of {name}\n"


def prime_block_of(name):
    return f"prime block of {name}\n"


def claude_block_of(name):
    return f"claude block of {name}\n"


def note_of(name):
    return f"note {name}"


def sha256_of(text):
    return hashlib.sha256(text.encode("utf-8")).hexdigest()


def files_of(name, formatter=False):
    """The release.json files map; a release that ships the formatter lists script/fmt and script/fmt.d/markdown."""
    shipped = (
        {
            "script/fmt": sha256_of(fmt_of(name)),
            "script/fmt.d/markdown": sha256_of(markdown_of(name)),
        }
        if formatter
        else {}
    )
    return {
        **shipped,
        "script/context": sha256_of(context_of(name)),
        "script/decisions": sha256_of(decisions_of(name)),
        ".beads/PRIME.md#block": sha256_of(prime_block_of(name)),
        "CLAUDE.md#block": sha256_of(claude_block_of(name)),
    }


OUTSIDE = "evil"
OUTSIDE_MARKER = "marker"


def _write_release(release, name, parent, migrate, formatter=False):
    (release / "files" / "script").mkdir(parents=True)
    (release / "files" / "script" / "context").write_text(context_of(name))
    (release / "files" / "script" / "decisions").write_text(decisions_of(name))
    if formatter:
        (release / "files" / "script" / "fmt").write_text(fmt_of(name))
        (release / "files" / "script" / "fmt.d").mkdir()
        (release / "files" / "script" / "fmt.d" / "markdown").write_text(
            markdown_of(name)
        )
    (release / "files" / "PRIME.md.block").write_text(prime_block_of(name))
    (release / "files" / "CLAUDE.md.block").write_text(claude_block_of(name))
    (release / "release.json").write_text(
        json.dumps(
            {"from": parent, "files": files_of(name, formatter), "note": note_of(name)},
            indent=2,
        )
        + "\n"
    )
    if migrate is not None:
        (release / "migrate").write_text(migrate)


class ReleaseChainBuilder:
    def __init__(self):
        self._migrations = {}
        self._parents = dict(PARENTS)
        self._current = CURRENT
        self._outside = False
        self._formatter = set()

    def with_formatter(self, *names):
        """The named releases ship script/fmt and script/fmt.d/markdown, each with its own body."""
        self._formatter.update(names)
        return self

    def with_migration(self, name):
        return self.with_migration_body(
            name, f"mkdir -p .beads\necho {name} >> .beads/migrated\n"
        )

    def with_migration_body(self, name, body):
        self._migrations[name] = body
        return self

    def with_failing_migration(self, name):
        self._migrations[name] = "exit 1\n"
        return self

    def with_current(self, name):
        """The text of the `current` file, whatever it names."""
        self._current = name
        return self

    def with_parent(self, name, parent):
        """The `from` of release name, whatever it names."""
        self._parents[name] = parent
        return self

    def with_outside_release(self):
        """A release dir `evil` beside the chain root (reached as ../evil), from R1,
        whose migrate writes a file `marker` beside the repo, outside it."""
        self._outside = True
        return self

    def build(self, root):
        """Writes the releases into root, which the caller owns; returns root."""
        root.mkdir(parents=True)
        (root / "current").write_text(self._current + "\n")
        for name in NAMES:
            _write_release(
                root / name,
                name,
                self._parents[name],
                self._migrations.get(name),
                name in self._formatter,
            )
        if self._outside:
            _write_release(
                root.parent / OUTSIDE, OUTSIDE, "R1", f"echo x > ../{OUTSIDE_MARKER}\n"
            )
        return root


def release_chain():
    return ReleaseChainBuilder()


def child_of_the_real_release(chain):
    """chain holds the real shipped release and a child that changes script/context, hashed in its own release.json."""
    real = (SKILL_DIR / "releases" / "current").read_text().strip()
    shutil.copytree(SKILL_DIR / "releases" / real, chain / real)
    shutil.copytree(chain / real, chain / "child")
    context = chain / "child" / "files" / "script" / "context"
    context.write_text(context.read_text() + "# child release\n")
    manifest = json.loads((chain / "child" / "release.json").read_text())
    manifest["from"] = real
    manifest["files"]["script/context"] = hashlib.sha256(
        context.read_bytes()
    ).hexdigest()
    (chain / "child" / "release.json").write_text(json.dumps(manifest, indent=2) + "\n")
    (chain / "current").write_text("child\n")
