"""PATH shims that fail one command, for the install failure tests."""

import json
import os
import shutil


def command_failing_on(tmp_path, command, *globs):
    """An env whose PATH starts with a command that fails when any argument matches a glob and runs the real one otherwise."""
    shim = tmp_path / f"{command}-shim"
    shim.mkdir()
    (shim / command).write_text(
        "#!/bin/sh\n"
        f'for arg in "$@"; do case "$arg" in {"|".join(globs)}) exit 1;; esac; done\n'
        f"exec '{shutil.which(command)}' \"$@\"\n"
    )
    (shim / command).chmod(0o755)
    return {"PATH": f"{shim}:{os.environ['PATH']}"}


def commands_failing_on(tmp_path, *shims):
    """An env whose PATH starts with every given (command, globs) shim, each failing on its globs."""
    dirs = [
        command_failing_on(tmp_path, command, *globs)["PATH"].split(":")[0]
        for command, globs in shims
    ]
    return {"PATH": ":".join([*dirs, os.environ["PATH"]])}


def mv_failing_on_calls(tmp_path, *rules):
    """An env whose PATH starts with an mv that fails, for each (glob, n) rule, the nth call whose last argument matches the glob, and runs the real mv otherwise."""
    shim = tmp_path / "mv-shim"
    shim.mkdir()
    lines = ["#!/bin/sh", "for last; do :; done"]
    for index, (glob, n) in enumerate(rules):
        counter = f"{tmp_path}/mv-calls-{index}"
        lines.append(
            f"case \"$last\" in {glob}) count=$(( $(cat '{counter}' 2>/dev/null || echo 0) + 1 )); "
            f"echo $count > '{counter}'; [ $count = {n} ] && exit 1;; esac"
        )
    lines.append(f"exec '{shutil.which('mv')}' \"$@\"")
    (shim / "mv").write_text("\n".join(lines) + "\n")
    (shim / "mv").chmod(0o755)
    return {"PATH": f"{shim}:{os.environ['PATH']}"}


# What the real bd 1.3.3 leaves in config.yaml after `bd init --prefix P`:
# comments only. The prefix lives in .beads/metadata.json, not in the config.
BD_INIT_CONFIG = '# issue-prefix: ""\n# dolt:\n#   shared-server: false\n'

# The bd calls the install makes, as the shim logs them (arguments joined by spaces).
INIT_CALL = (
    "init --prefix sh --shared-server --non-interactive --skip-hooks --skip-agents"
)
SHARED_SERVER_CALL = "config set dolt.shared-server true"
AUTO_COMMIT_CALL = "config set dolt.auto-commit on"
HOOKS_INSTALL_CALL = "hooks install --beads"
REMOTE_LIST_CALL = "dolt remote list --json"
PUSH_CALL = "dolt push"
# Where the shim keeps the dolt remotes of a repo, one "name url" per line.
FAKE_DOLT_REMOTES = ".beads/fake-dolt-remotes"
BEADS_HOOK_FILES = (
    "post-checkout",
    "post-merge",
    "pre-commit",
    "pre-push",
    "prepare-commit-msg",
)

FAKE_BD = """#!/bin/sh
echo "$*" >> "$BD_SHIM_LOG"
store=.beads/fake-dolt-remotes
derived_url() {
  case "$1" in
    https://*) echo "git+https://${1#https://}" ;;
    http://*) echo "git+http://${1#http://}" ;;
    ssh://*) echo "git+ssh://${1#ssh://}" ;;
    file://*) echo "git+file://${1#file://}" ;;
    /*) echo "git+file://$1" ;;
    *:*) rest=${1#*:}; echo "git+ssh://${1%%:*}/${rest#/}" ;;
  esac
}
[ "$1" = init ] && mkdir -p .beads
case "$*" in "$BD_SHIM_FAIL"*) [ -n "$BD_SHIM_FAIL" ] && { echo boom; exit 1; };; esac
case "$1" in
  init)
    shared=
    while [ $# -gt 0 ]; do
      [ "$1" = --prefix ] && prefix=$2
      [ "$1" = --shared-server ] && shared=1
      shift
    done
    printf '# issue-prefix: ""\\n# dolt:\\n#   shared-server: false\\n' > .beads/config.yaml
    printf '{"dolt_database": "%s"}\\n' "$prefix" > .beads/metadata.json
    [ -z "$shared" ] || mkdir -p "$HOME/.beads/shared-server/dolt/$prefix"
    origin=$(git config --get remote.origin.url 2>/dev/null)
    if [ -n "$origin" ]; then
      url=$(derived_url "$origin")
      case "$origin" in
        /*|file://*) printf 'sync:\\n    remote: %s\\n' "$origin" >> .beads/config.yaml ;;
        *) printf 'sync:\\n    remote: "%s"\\n' "$url" >> .beads/config.yaml ;;
      esac
      echo "origin $url" > "$store"
    fi
    ;;
  dolt)
    case "$2 $3" in
      "remote list")
        if [ "$4" = --json ]; then
          printf '['
          sep=
          [ ! -f "$store" ] || while read -r name url; do
            printf '%s{"name": "%s", "url": "%s", "sql_url": "%s", "status": "ok"}' "$sep" "$name" "$url" "$url"
            sep=,
          done < "$store"
          printf ']\\n'
        elif [ -s "$store" ]; then
          while read -r name url; do printf '%-20s %s\\n' "$name" "$url"; done < "$store"
        else
          echo "No remotes configured."
        fi
        ;;
      "remote add")
        name=$4
        url=$5
        allowed=
        for arg in "$@"; do [ "$arg" = --allow-git-origin ] && allowed=1; done
        origin=$(git config --get remote.origin.url 2>/dev/null)
        case "$origin" in /*|file://*) origin= ;; esac
        if [ -n "$origin" ] && [ "$(derived_url "$origin")" = "$url" ] && [ -z "$allowed" ]; then
          echo "Error: refusing to add \\"$url\\" as a Dolt remote - this URL matches the git origin." >&2
          exit 1
        fi
        { grep -v "^$name " "$store" 2>/dev/null; echo "$name $url"; } > "$store.tmp"
        mv "$store.tmp" "$store"
        ;;
      "remote remove")
        grep -v "^$4 " "$store" > "$store.tmp"
        mv "$store.tmp" "$store"
        ;;
    esac
    ;;
  hooks)
    mkdir -p .beads/hooks
    for hook in pre-commit post-merge pre-push post-checkout prepare-commit-msg; do
      printf '#!/bin/sh\\n' > ".beads/hooks/$hook"
      chmod +x ".beads/hooks/$hook"
    done
    git config core.hooksPath "$PWD/.beads/hooks"
    ;;
  config)
    key=$3
    case "$4" in true|false) value=$4;; *) value="\\"$4\\"";; esac
    case "$key" in
      dolt.*)
        grep -q '^dolt:' .beads/config.yaml || echo 'dolt:' >> .beads/config.yaml
        printf '    %s: %s\\n' "${key#dolt.}" "$value" >> .beads/config.yaml
        ;;
      sync.*)
        grep -v -e '^sync:$' -e '^    remote: ' .beads/config.yaml > .beads/config.yaml.tmp
        mv .beads/config.yaml.tmp .beads/config.yaml
        printf 'sync:\\n    remote: %s\\n' "$value" >> .beads/config.yaml
        ;;
      *) printf '%s: %s\\n' "$key" "$value" >> .beads/config.yaml ;;
    esac
    ;;
esac
"""


def shared_home(tmp_path, *prefixes):
    """A HOME holding the shared dolt server, with one database directory per prefix."""
    home = tmp_path / "home"
    directory = home / ".beads" / "shared-server" / "dolt"
    directory.mkdir(parents=True)
    for prefix in prefixes:
        (directory / prefix).mkdir()
    return home


def dolt_dir(tmp_path, *prefixes):
    """The shared dolt server directory of shared_home, for beads-plan's --dolt-dir."""
    return shared_home(tmp_path, *prefixes) / ".beads" / "shared-server" / "dolt"


def fake_bd_env(tmp_path, home, fail_on=""):
    """An env whose PATH starts with a bd that logs every call to bd_calls_path(tmp_path).

    The shim mirrors the real bd (see BD_INIT_CONFIG,
    contract/test_beads_init_read.py and contract/test_beads_hooks_read.py):
    `bd init --prefix P` writes a config.yaml of comments only,
    .beads/metadata.json with dolt_database P, and with --shared-server a
    directory P in $HOME's shared dolt dir; with --skip-hooks --skip-agents
    (which it ignores) real bd installs no git hooks and writes no CLAUDE.md
    block or settings.json, so the shim writes none either;
    `bd hooks install --beads` makes .beads/hooks with the five hook files
    and sets core.hooksPath to the ABSOLUTE path of that directory, as real
    bd does;
    `bd config set dolt.K V` writes K nested under dolt:; `sync.remote V`
    writes `sync:` with `    remote: "V"` under it. In a git repo with
    remote.origin.url set, `bd init` adds the dolt remote origin at the
    origin's derived url (scp-like -> git+ssh://host/path keeping user@,
    https -> git+https, absolute path or file:// -> git+file://path) and
    writes it as sync.remote, except that a path or file:// origin is written
    raw and unquoted, as real bd does; with no origin it does
    neither (contract/test_dolt_remote_read.py). The dolt remotes live in
    FAKE_DOLT_REMOTES: `bd dolt remote list [--json]` reads them (a JSON list
    of name/url entries), `remote add NAME URL [--allow-git-origin]` refuses
    the derived url of an https, http, ssh or scp-like origin without the flag
    (a path or file:// origin is never refused) and otherwise records it
    (replacing the same name), `remote remove NAME` drops it, and `bd dolt
    push` succeeds. A call whose
    arguments start with fail_on prints boom and exits 1 (init has made
    .beads first). HOME is `home`, where beads-plan looks for the shared
    dolt server by default.
    """
    shim = tmp_path / "bd-shim"
    shim.mkdir()
    (shim / "bd").write_text(FAKE_BD)
    (shim / "bd").chmod(0o755)
    return {
        "PATH": f"{shim}:{os.environ['PATH']}",
        "BD_SHIM_LOG": str(bd_calls_path(tmp_path)),
        "BD_SHIM_FAIL": fail_on,
        "HOME": str(home),
    }


def bd_calls_path(tmp_path):
    return tmp_path / "bd-calls.log"


def bd_listing_dolt_remotes(tmp_path, remotes):
    """An env whose PATH starts with a bd that answers `dolt remote list --json` with remotes (a list of dicts) and fails every other call."""
    shim = tmp_path / "bd-remote-shim"
    shim.mkdir()
    (shim / "bd").write_text(
        "#!/bin/sh\n"
        'case "$*" in "dolt remote list --json") cat <<\'JSON\'\n'
        f"{json.dumps(remotes)}\n"
        "JSON\n"
        "exit 0;; esac\n"
        "exit 1\n"
    )
    (shim / "bd").chmod(0o755)
    return {"PATH": f"{shim}:{os.environ['PATH']}"}


def bd_printing(tmp_path, text, status):
    """An env whose PATH starts with a bd that prints text and exits with status, whatever it is asked."""
    shim = tmp_path / "bd-printing-shim"
    shim.mkdir()
    (shim / "bd").write_text(f"#!/bin/sh\necho '{text}'\nexit {status}\n")
    (shim / "bd").chmod(0o755)
    return {"PATH": f"{shim}:{os.environ['PATH']}"}
