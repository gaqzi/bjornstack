"""evals/story-definition/harness/publish.sh: publishing a graded run as a bead.

The script is glue between a run directory and the tracker, so each case
runs it as a process on a copy laid out like the repo, with a stateful
stub bd on PATH. The stub backs a jsonl file and supports only the two
calls the script may make; any other call or arguments fail it.
"""

import json
import os
import shutil
import subprocess
import sys
from pathlib import Path

import pytest

SCRIPT = (
    Path(__file__).resolve().parents[2]
    / "evals"
    / "story-definition"
    / "harness"
    / "publish.sh"
)

BD_STUB = f"""#!{sys.executable}
import json, os, sys

store = os.environ["BD_STORE"]
args = sys.argv[1:]


def beads():
    if not os.path.exists(store):
        return []
    with open(store) as f:
        return [json.loads(line) for line in f if line.strip()]


if (
    len(args) == 9
    and args[:5] == ["list", "--all", "--label", "eval-run", "--title"]
    and args[6:] == ["--json", "--limit", "0"]
):
    name = args[5].lower()
    print(json.dumps([b for b in beads() if name in b["title"].lower()]))
elif (
    len(args) == 10
    and args[0] == "create"
    and args[1] == "--title"
    and args[3:] == ["--labels", "eval-run,area:plugin", "--type", "task",
                     "--silent", "--body-file", "-"]
):
    bead = {{
        "title": args[2],
        "labels": args[4].split(","),
        "description": sys.stdin.read(),
    }}
    with open(store, "a") as f:
        f.write(json.dumps(bead) + "\\n")
    print("bs-stub1")
else:
    sys.stderr.write("bd stub: unexpected call: %r\\n" % (args,))
    sys.exit(1)
"""

PROMPT = "/bjornstack:story-definition Turn mail into an Atom feed\n"

STORIES = """\
# Stories

## Story one

As a reader, I want mail as an Atom feed.

```
## Not a section
```
"""

VERDICTS = """\
| Story | Verdict |
|-------|---------|
| s1    | pass    |
| s2    | fail    |
"""

GRADED = f"""\
# Graded p1

## Questions answered again

- Which format? Atom.

## Verdicts

{VERDICTS}
## Design checks

- Every story has a scenario.
"""


@pytest.fixture
def layout(tmp_path):
    harness = tmp_path / "repo" / "evals" / "story-definition" / "harness"
    harness.mkdir(parents=True)
    shutil.copy(SCRIPT, harness / "publish.sh")
    bin_dir = tmp_path / "bin"
    bin_dir.mkdir()
    (bin_dir / "bd").write_text(BD_STUB)
    (bin_dir / "bd").chmod(0o755)
    return tmp_path


def make_run(layout, name, *, graded=True, commit=True, stories=True, prompt=True,
             stories_text=STORIES, graded_text=GRADED):
    run = layout / "runs" / name
    (run / "workdir").mkdir(parents=True)
    if prompt:
        (run / "prompt.txt").write_text(PROMPT)
    if stories:
        (run / "workdir" / "stories.md").write_text(stories_text)
    if commit:
        (run / "plugin-commit.txt").write_text("207cd0b\n")
    if graded:
        (run / "graded.md").write_text(graded_text)
    return run


def publish(layout, run):
    env = {
        **os.environ,
        "PATH": f"{layout / 'bin'}{os.pathsep}{os.environ['PATH']}",
        "BD_STORE": str(layout / "beads.jsonl"),
    }
    return subprocess.run(
        [
            "bash",
            str(layout / "repo" / "evals" / "story-definition" / "harness" / "publish.sh"),
            str(run),
            "--project",
            "P1 briefkasten",
            "--arm",
            "bjornstack-arm",
        ],
        cwd=layout / "repo",
        env=env,
        capture_output=True,
        text=True,
    )


def beads(layout):
    store = layout / "beads.jsonl"
    if not store.exists():
        return []
    return [json.loads(line) for line in store.read_text().splitlines() if line]


def sections(description):
    found, name, fence = {}, None, None
    for line in description.splitlines():
        run = len(line) - len(line.lstrip("`"))
        if fence is None and run >= 3:
            fence = run
        elif fence is not None and run >= fence and line.strip("`") == "":
            fence = None
        elif fence is None and line.startswith("## "):
            name = line[3:].strip()
            found[name] = []
            continue
        if name is not None:
            found[name].append(line)
    return {k: [line for line in v if line.strip()] for k, v in found.items()}


def test_publish_a_graded_run_creates_one_bead_with_its_context(layout):
    run = make_run(layout, "p1-r1")

    result = publish(layout, run)

    assert result.returncode == 0, result.stderr
    got = [
        (b["title"], sorted(b["labels"]), sections(b["description"]))
        for b in beads(layout)
    ]
    want = [
        (
            "p1-r1",
            ["area:plugin", "eval-run"],
            {
                "Ask": ["Turn mail into an Atom feed"],
                "Project": ["P1 briefkasten"],
                "Arm": ["bjornstack-arm"],
                "Plugin commit": ["207cd0b"],
                "Output": [
                    "workdir/stories.md",
                    "````",
                    "# Stories",
                    "## Story one",
                    "As a reader, I want mail as an Atom feed.",
                    "```",
                    "## Not a section",
                    "```",
                    "````",
                ],
                "Verdicts": [
                    "| Story | Verdict |",
                    "|-------|---------|",
                    "| s1    | pass    |",
                    "| s2    | fail    |",
                ],
            },
        )
    ]
    assert want == got


def test_publishing_a_run_again_leaves_one_bead(layout):
    run = make_run(layout, "p1-r1")
    publish(layout, run)

    result = publish(layout, run)

    assert result.returncode == 0, result.stderr
    assert ["p1-r1"] == [b["title"] for b in beads(layout)]


def test_a_run_whose_name_prefixes_a_stored_bead_gets_its_own_bead(layout):
    publish(layout, make_run(layout, "p1-r10"))

    result = publish(layout, make_run(layout, "p1-r1"))

    assert result.returncode == 0, result.stderr
    assert ["p1-r10", "p1-r1"] == [b["title"] for b in beads(layout)]


def test_a_stories_file_without_a_trailing_newline_still_closes_its_fence_alone(
    layout,
):
    run = make_run(layout, "p1-r8", stories_text="# Stories\n\n## Last heading")

    result = publish(layout, run)

    assert result.returncode == 0, result.stderr
    got = sections(beads(layout)[0]["description"])
    assert {
        "Output": ["workdir/stories.md", "```", "# Stories", "## Last heading", "```"],
        "Verdicts": [
            "| Story | Verdict |",
            "|-------|---------|",
            "| s1    | pass    |",
            "| s2    | fail    |",
        ],
    } == {k: got.get(k) for k in ("Output", "Verdicts")}


@pytest.mark.parametrize(
    "name, omit, message",
    [
        pytest.param(
            "p1-r2",
            {"graded": False, "stories": False},
            "p1-r2 has no graded file",
            id="no graded file",
        ),
        pytest.param(
            "p1-r5",
            {"commit": False, "stories": False},
            "p1-r5 has no plugin-commit.txt",
            id="no plugin commit",
        ),
        pytest.param(
            "p1-r6",
            {"prompt": False},
            "p1-r6 has no prompt.txt",
            id="no prompt",
        ),
        pytest.param(
            "p1-r7",
            {"stories": False},
            "p1-r7 has no workdir/stories.md",
            id="no stories",
        ),
    ],
)
def test_an_incomplete_run_is_refused_and_no_bead_is_created(
    layout, name, omit, message
):
    run = make_run(layout, name, **omit)

    result = publish(layout, run)

    assert (True, True, []) == (
        result.returncode != 0,
        message in result.stderr,
        beads(layout),
    )


@pytest.mark.parametrize(
    "graded_text",
    [
        pytest.param("# Graded p1\n\n## Design checks\n\n- None.\n", id="no heading"),
        pytest.param(
            "# Graded p1\n\n## Verdict\n\n" + VERDICTS,
            id="differently spelled heading",
        ),
    ],
)
def test_a_graded_file_without_a_verdicts_table_is_refused_and_no_bead_is_created(
    layout, graded_text
):
    run = make_run(layout, "p1-r9", graded_text=graded_text)

    result = publish(layout, run)

    assert (True, True, []) == (
        result.returncode == 1,
        "p1-r9 has no Verdicts table in graded.md" in result.stderr,
        beads(layout),
    )
