"""Where the project-setup scripts live, and how tests reach them."""

import importlib.machinery
import importlib.util
import os
from pathlib import Path

REPO_ROOT = Path(__file__).resolve().parents[2]
SKILL_DIR = REPO_ROOT / "plugin" / "skills" / "project-setup"


def release_dir():
    current = (SKILL_DIR / "releases" / "current").read_text().strip()
    return SKILL_DIR / "releases" / current


# the newest release that ships script/fmt and script/fmt.d/markdown
FORMATTER_RELEASE = "c54af8c0de422842484779dfa376b2c0067399e05570e0ea29eb327491049666"


def formatter_release_dir():
    return SKILL_DIR / "releases" / FORMATTER_RELEASE


def script_path(name):
    return release_dir() / "files" / "script" / name


def env_without_beads():
    return {k: v for k, v in os.environ.items() if not k.startswith("BEADS_")}


def real_bd_env(directory):
    """Env for a real bd run in `directory`: its own HOME beside it, no shared server, no BEADS_* leaks."""
    home = directory.parent / f"{directory.name}-home"
    home.mkdir(exist_ok=True)
    # an empty HOME has no ~/.gitconfig, and bd takes a bead's owner from the user.email of git
    identity = {
        "GIT_CONFIG_COUNT": "2",
        "GIT_CONFIG_KEY_0": "user.name",
        "GIT_CONFIG_VALUE_0": "Test Author",
        "GIT_CONFIG_KEY_1": "user.email",
        "GIT_CONFIG_VALUE_1": "author@example.com",
    }
    return {
        **env_without_beads(),
        **identity,
        "HOME": str(home),
        "BEADS_DOLT_SHARED_SERVER": "false",
        # in an empty HOME bd writes a config with metrics on and sends usage events
        "BD_DISABLE_METRICS": "1",
    }


def load_script(name):
    path = script_path(name)
    loader = importlib.machinery.SourceFileLoader(
        f"project_setup_script_{name}", str(path)
    )
    spec = importlib.util.spec_from_loader(loader.name, loader)
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


def env_with_first_on_path(bin_dir, **extra):
    return {**os.environ, "PATH": f"{bin_dir}{os.pathsep}{os.environ['PATH']}", **extra}


def load_skill_script(name):
    """Load an extensionless python script from the skill's own script/ directory."""
    path = SKILL_DIR / "script" / name
    loader = importlib.machinery.SourceFileLoader(
        f"project_setup_skill_script_{name.replace('-', '_')}", str(path)
    )
    spec = importlib.util.spec_from_loader(loader.name, loader)
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module
