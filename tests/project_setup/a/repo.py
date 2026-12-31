"""A project repo as an install finds it: what bd init left, plus whatever a test changes."""

import json
import os
import shutil
import subprocess

from project_setup.a.areas import areas_file
from project_setup.a.beads_init import bd_init_claude_md, bd_init_settings
from project_setup.a.release_chain import (
    claude_block_of,
    context_of,
    decisions_of,
    marked,
    prime_block_of,
    sha256_of,
)

# What the real bd leaves in config.yaml after bd init: comments only.
BD_INIT_CONFIG = '# issue-prefix: ""\n# dolt:\n#   shared-server: false\n'

TEXT, ABSENT, FIFO, DIRECTORY = "text", "absent", "fifo", "directory"

MANAGED_FILES = (
    "script/context",
    "script/decisions",
    ".beads/PRIME.md",
    "CLAUDE.md",
    ".beads/workflow-project-areas.json",
    ".beads/workflow-project-setup.json",
    ".bjornstack/project-areas.json",
    ".bjornstack/project-setup.json",
)
LONG_AGO = 1_000_000_000
INSTALLED_AREAS = areas_file("api", "web")
TOOL_VERSIONS = "uv 0.11.20\n"
FLAKE = "{ outputs = _: { }; }\n"
OWN_NOTES = "# Our own notes\n"
FOREIGN_CONTEXT = "#!/bin/sh\n# script/context of a release no chain knows\n"


def _age_managed_files(root):
    """Sets every managed file's mtime to a fixed old time, so a rewrite shows in mtime_ns."""
    for relative in MANAGED_FILES:
        if (root / relative).exists():
            os.utime(root / relative, (LONG_AGO, LONG_AGO))


def _replace(path):
    """Clears the way for a different kind of entry at path."""
    if path.is_symlink() or path.is_file():
        path.unlink()
    elif path.is_dir():
        shutil.rmtree(path)


def _commit_everything(root, message):
    """git init when there is no .git, then add everything and commit it, with a fixed author."""
    env = {
        **os.environ,
        "GIT_CONFIG_GLOBAL": "/dev/null",
        "GIT_CONFIG_NOSYSTEM": "1",
        "GIT_CONFIG_COUNT": "3",
        "GIT_CONFIG_KEY_0": "user.name",
        "GIT_CONFIG_VALUE_0": "Test Author",
        "GIT_CONFIG_KEY_1": "user.email",
        "GIT_CONFIG_VALUE_1": "author@example.com",
        "GIT_CONFIG_KEY_2": "commit.gpgsign",
        "GIT_CONFIG_VALUE_2": "false",
    }
    steps = [["add", "-A"], ["commit", "-q", "-m", message]]
    if not (root / ".git").exists():
        steps.insert(0, ["init", "-q"])
    for argv in steps:
        subprocess.run(
            ["git", *argv], cwd=root, env=env, check=True, capture_output=True
        )


def prime_md_around(body):
    """A PRIME.md that holds only the install's marked block around body."""
    return marked(body)


def claude_md_around(body):
    """The bd init CLAUDE.md with the install's marked block around body added after it."""
    return bd_init_claude_md() + "\n" + marked(body)


class RepoBuilder:
    def __init__(self):
        self._claude_md = (TEXT, bd_init_claude_md())
        self._claude_md_mode = 0o644
        self._settings = (TEXT, bd_init_settings())
        self._steps = []
        self._root_mode = None
        self._beads_dir = True
        self._tool_versions = TOOL_VERSIONS
        self._flake = FLAKE

    def with_tool_versions(self, text):
        """.tool-versions holds exactly this text; the default names uv, which the formatter script needs."""
        self._tool_versions = text
        return self

    def without_tool_versions(self):
        self._tool_versions = None
        return self

    def without_flake(self):
        """The root has no flake.nix; the default has one, which the shipped scripts need."""
        self._flake = None
        return self

    def without_beads_dir(self):
        """The repo root has no .beads at all, as before the first bd init."""
        self._beads_dir = False
        return self

    def with_claude_md(self, text):
        self._claude_md = (TEXT, text)
        return self

    def without_claude_md(self):
        self._claude_md = (ABSENT, None)
        return self

    def with_claude_md_mode(self, mode):
        self._claude_md_mode = mode
        return self

    def with_claude_md_directory(self):
        self._claude_md = (DIRECTORY, None)
        return self

    def with_read_only_claude_md(self):
        return self.with_claude_md_mode(0o444)

    def with_settings(self, text):
        self._settings = (TEXT, text)
        return self

    def without_settings(self):
        self._settings = (ABSENT, None)
        return self

    def with_fifo_settings(self):
        self._settings = (FIFO, None)
        return self

    def with_beads_config(self, text):
        """.beads/config.yaml holds text, as a bd init left it."""
        return self.with_file_text(".beads/config.yaml", text)

    def with_bd_initialised(self, database):
        """What real bd init --prefix leaves: a comment-only config and metadata.json naming the database."""
        return self.with_beads_config(BD_INIT_CONFIG).with_file_text(
            ".beads/metadata.json", f'{{"dolt_database": "{database}"}}\n'
        )

    def with_git_repo(self):
        """After the steps before it, the root is a git repo with no commits."""
        self._steps.append(
            lambda root: subprocess.run(
                ["git", "init", "-q"], cwd=root, check=True, capture_output=True
            )
        )
        return self

    def with_git_config(self, key, value):
        """After the steps before it, the repo's local git config sets key to value."""
        self._steps.append(
            lambda root: subprocess.run(
                ["git", "config", "--local", key, value],
                cwd=root,
                check=True,
                capture_output=True,
            )
        )
        return self

    def with_script_dir(self):
        self._steps.append(lambda root: (root / "script").mkdir(exist_ok=True))
        return self

    def with_read_only_script_dir_holding(self, relative, text):
        """script/ is a directory this user cannot add files to, holding relative with exactly this text."""

        def place(root):
            (root / "script").mkdir(exist_ok=True)
            (root / relative).write_text(text)
            (root / "script").chmod(0o555)

        self._steps.append(place)
        return self

    def with_read_only_directory(self, relative):
        """After the steps before it, relative is a directory this user cannot add files to."""

        def place(root):
            path = root / relative
            path.mkdir(parents=True, exist_ok=True)
            path.chmod(0o555)

        self._steps.append(place)
        return self

    def with_unsearchable_directory(self, relative):
        """After the steps before it, relative is a directory this user can write to but not search."""

        def place(root):
            path = root / relative
            path.mkdir(parents=True, exist_ok=True)
            path.chmod(0o600)

        self._steps.append(place)
        return self

    def with_symlink(self, relative, target):
        def link(root):
            path = root / relative
            path.parent.mkdir(parents=True, exist_ok=True)
            _replace(path)
            path.symlink_to(target)

        self._steps.append(link)
        return self

    def with_hard_link(self, relative, target):
        """After the steps before it, relative is a second hard link of the existing file target."""

        def link(root):
            path = root / relative
            path.parent.mkdir(parents=True, exist_ok=True)
            _replace(path)
            os.link(target, path)

        self._steps.append(link)
        return self

    def with_committed_install(self):
        """Installed at the current release with areas api and web, then git init and one commit."""

        def install_and_commit(root):
            # installer.py imports project_setup.a at load, so a top-level import here is circular
            from project_setup.installer import install_with_areas

            installed = install_with_areas(root)
            if installed.exit_code != 0:
                raise RuntimeError(
                    f"install exited {installed.exit_code}: {installed.output}"
                )
            _commit_everything(root, "install")
            _age_managed_files(root)

        self._steps.append(install_and_commit)
        return self

    def with_everything_committed(self):
        """After the steps before it, git init if there is no .git, then everything is added and committed."""
        self._steps.append(lambda root: _commit_everything(root, "everything"))
        return self

    def with_formatter_release_installed(self):
        """Installed by the installer at the newest release that ships script/fmt, areas api and web."""

        def install(root):
            # installer.py imports project_setup.a at load, so a top-level import here is circular
            from project_setup.installer import install_formatter_release

            installed = install_formatter_release(root)
            if installed.exit_code != 0:
                raise RuntimeError(
                    f"install exited {installed.exit_code}: {installed.output}"
                )

        self._steps.append(install)
        return self

    def with_release_set_up(self, name, areas_text):
        """Installed by the installer at the shipped release name, with this areas document."""

        def install(root):
            # installer.py imports project_setup.a at load, so a top-level import here is circular
            from project_setup.installer import run_install

            installed = run_install(root, "--areas", areas_text, "--release", name)
            if installed.exit_code != 0:
                raise RuntimeError(
                    f"install exited {installed.exit_code}: {installed.output}"
                )

        self._steps.append(install)
        return self

    def with_stamped_release(self, name):
        """After the install, the stamp names another release."""

        def restamp(root):
            # readback.py imports project_setup.a at load, so a top-level import here is circular
            from project_setup.readback import stamp_path

            path = stamp_path(root)
            stamp = json.loads(path.read_text())
            stamp["release"] = name
            path.write_text(json.dumps(stamp, indent=2) + "\n")
            _age_managed_files(root)

        self._steps.append(restamp)
        return self

    def with_release_installed(self, chain_root, name):
        """Stamped at a release of the chain without running the installer: its scripts, its blocks, areas api and web."""

        def place(root):
            for script, body in (
                ("context", context_of(name)),
                ("decisions", decisions_of(name)),
            ):
                path = root / "script" / script
                path.parent.mkdir(exist_ok=True)
                path.write_text(body)
                path.chmod(0o755)
            self._place_blocks(root, prime_block_of(name), claude_block_of(name))
            (root / ".beads" / "workflow-project-areas.json").write_text(
                INSTALLED_AREAS
            )
            manifest = json.loads((chain_root / name / "release.json").read_text())
            self._write_stamp(root, name, manifest["files"])

        self._steps.append(place)
        return self

    def with_formatter_installed(self, chain_root, name):
        """After with_release_installed: the chain release's script/fmt and script/fmt.d/markdown are on disk, executable, and the stamp lists them with that release's hashes."""

        def place(root):
            release = chain_root / name
            for relative in ("script/fmt", "script/fmt.d/markdown"):
                path = root / relative
                path.parent.mkdir(parents=True, exist_ok=True)
                path.write_bytes((release / "files" / relative).read_bytes())
                path.chmod(0o755)
            stamp_path = root / ".beads" / "workflow-project-setup.json"
            stamp = json.loads(stamp_path.read_text())
            manifest = json.loads((release / "release.json").read_text())["files"]
            for relative in ("script/fmt", "script/fmt.d/markdown"):
                stamp["files"][relative] = manifest[relative]
            stamp_path.write_text(json.dumps(stamp, indent=2) + "\n")

        self._steps.append(place)
        return self

    def with_own_notes_above_prime_block(self):
        """After the steps before it, PRIME.md holds OWN_NOTES, a blank line, then the marked block it held."""

        def prepend(root):
            path = root / ".beads" / "PRIME.md"
            path.write_text(OWN_NOTES + "\n" + path.read_text())

        self._steps.append(prepend)
        return self

    def with_file_text(self, relative, text):
        """After the steps before it, the file holds exactly this text."""
        return self.with_file_bytes(relative, text.encode())

    def with_file_bytes(self, relative, data):
        """After the steps before it, the file holds exactly these bytes."""

        def write(root):
            path = root / relative
            _replace(path)
            path.parent.mkdir(parents=True, exist_ok=True)
            path.write_bytes(data)

        self._steps.append(write)
        return self

    def with_mode(self, relative, mode):
        """After the steps before it, the existing file has this mode."""
        self._steps.append(lambda root: (root / relative).chmod(mode))
        return self

    def with_fifo(self, relative):
        """After the steps before it, relative is a FIFO, so reading it blocks."""

        def replace_with_fifo(root):
            path = root / relative
            _replace(path)
            path.parent.mkdir(parents=True, exist_ok=True)
            os.mkfifo(path)

        self._steps.append(replace_with_fifo)
        return self

    def with_read_only_file(self, relative, text):
        """After the steps before it, the file holds exactly this text and this user cannot write it."""

        def write(root):
            path = root / relative
            _replace(path)
            path.parent.mkdir(parents=True, exist_ok=True)
            path.write_text(text)
            path.chmod(0o444)

        self._steps.append(write)
        return self

    def with_directory(self, relative):
        """After the steps before it, relative is a directory."""

        def replace_with_directory(root):
            path = root / relative
            _replace(path)
            path.mkdir(parents=True)

        self._steps.append(replace_with_directory)
        return self

    def with_foreign_release_installed(self, name):
        """Stamped at a release no chain knows, and consistent with that stamp: its own script/context,
        a decisions script, both marked blocks and the areas file, hashed into the stamp's files."""

        def place(root):
            (root / "script").mkdir(exist_ok=True)
            (root / "script" / "context").write_text(FOREIGN_CONTEXT)
            (root / "script" / "decisions").write_text(decisions_of(name))
            self._place_blocks(root, prime_block_of(name), claude_block_of(name))
            (root / ".beads" / "workflow-project-areas.json").write_text(
                INSTALLED_AREAS
            )
            self._write_stamp(
                root,
                name,
                {
                    "script/context": sha256_of(FOREIGN_CONTEXT),
                    "script/decisions": sha256_of(decisions_of(name)),
                    ".beads/PRIME.md#block": sha256_of(prime_block_of(name)),
                    "CLAUDE.md#block": sha256_of(claude_block_of(name)),
                },
            )

        self._steps.append(place)
        return self

    @staticmethod
    def _place_blocks(root, prime_body, claude_body):
        (root / ".beads" / "PRIME.md").write_text(marked(prime_body))
        with (root / "CLAUDE.md").open("a") as claude:
            claude.write("\n" + marked(claude_body))

    @staticmethod
    def _write_stamp(root, name, files):
        stamp = {"release": name, "files": files}
        (root / ".beads" / "workflow-project-setup.json").write_text(
            json.dumps(stamp, indent=2) + "\n"
        )

    def without_file(self, relative):
        """After the steps before it, relative does not exist."""
        self._steps.append(lambda root: (root / relative).unlink())
        return self

    def with_read_only_root(self):
        self._root_mode = 0o555
        return self

    def build(self, root):
        """Creates the repo at root, which the caller owns; returns root."""
        root.mkdir(parents=True)
        if self._beads_dir:
            (root / ".beads").mkdir()
        (root / ".claude").mkdir()
        self._write(root / "CLAUDE.md", *self._claude_md, mode=self._claude_md_mode)
        self._write(root / ".claude" / "settings.json", *self._settings)
        if self._tool_versions is not None:
            (root / ".tool-versions").write_text(self._tool_versions)
        if self._flake is not None:
            (root / "flake.nix").write_text(self._flake)
        for step in self._steps:
            step(root)
        os.chmod(root, self._root_mode or 0o755)
        return root

    @staticmethod
    def _write(path, kind, text, mode=None):
        writers = {
            TEXT: lambda: (path.write_text(text), path.chmod(mode or 0o644)),
            ABSENT: lambda: None,
            FIFO: lambda: os.mkfifo(path),
            DIRECTORY: lambda: path.mkdir(),
        }
        writers[kind]()


def repo():
    return RepoBuilder()
