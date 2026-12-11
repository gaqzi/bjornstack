"""script/protocol-coverage: every go.md rule placed once across the protocols.

The rules live in `failures(go_md, skills)`, a pure function of go.md's text
and each protocol's SKILL.md text, so every scenario row and every rule of the
story's checklist is a solitary case on it. Two black-box cases at the end run
the script as a process on a copy laid out like the repo, the first row of each
scenario outline, to prove the wiring: the paths it reads, what it prints and
its exit code.
"""

import importlib.machinery
import importlib.util
import shutil
import subprocess
import sys
from dataclasses import dataclass
from pathlib import Path

import pytest

SCRIPT = Path(__file__).resolve().parents[2] / "script" / "protocol-coverage"


def load_script(path):
    loader = importlib.machinery.SourceFileLoader(
        path.name.replace("-", "_"), str(path)
    )
    module = importlib.util.module_from_spec(
        importlib.util.spec_from_loader(loader.name, loader)
    )
    loader.exec_module(module)
    return module


coverage = load_script(SCRIPT)


def go_md(*ids):
    rules = ids or ("clock-inject", "proto-tidy")
    return "# Go\n\n" + "".join(f"**{rule}.** A rule.\nRows: A 1.\n\n" for rule in rules)


def protocol(steps=(), guard=(), not_a_step=()):
    """A SKILL.md with one step per id in steps, and the two closing lists."""
    numbered = "".join(
        f"{n}. Do the thing (go.md {rule}).\n" for n, rule in enumerate(steps, 1)
    )
    guards = "".join(f"- go.md {rule}\n" for rule in guard) or "- none\n"
    skipped = (
        "".join(f"- go.md {rule}: a reason\n" for rule in not_a_step) or "- none\n"
    )
    return (
        "---\nname: go-x\n---\n## When you start\n"
        + numbered
        + "## Guard list\n"
        + guards
        + "## Not a step\n"
        + skipped
    )


def skills(
    go_green=protocol(steps=["clock-inject"]),
    go_red=protocol(not_a_step=["proto-tidy"]),
    go_review=protocol(),
):
    return {"go-green": go_green, "go-red": go_red, "go-review": go_review}


def test_every_rule_placed_once_has_no_failures():
    assert coverage.failures(go_md(), skills()) == []


@pytest.mark.parametrize(
    "placed",
    [
        pytest.param(
            skills(go_green=protocol(steps=["clock-inject", "clock-inject"])),
            id="a protocol citing one id in two steps places it once",
        ),
        pytest.param(
            skills(
                go_red=protocol(steps=["proto-tidy"]),
                go_review=protocol(steps=["clock-inject"]),
            ),
            id="a go-review step citing an id go-green places is a check",
        ),
        pytest.param(
            skills(
                go_green=protocol(),
                go_red=protocol(),
                go_review=protocol(steps=["clock-inject"], not_a_step=["proto-tidy"]),
            ),
            id="a go-review step citing an id no other protocol places counts",
        ),
        pytest.param(
            skills(
                go_green=protocol(guard=["clock-inject"]),
            ),
            id="a guard list entry is a placement",
        ),
        pytest.param(
            skills(
                go_green=protocol(steps=["clock-inject"])
                + "## When you add code\n"
                "1. A step citing a strategy (testing#no-such-id).\n",
            ),
            id="a strategy citation is not a go.md placement",
        ),
    ],
)
def test_every_rule_placed_once_passes(placed):
    assert coverage.failures(go_md(), placed) == []


@pytest.mark.parametrize(
    "placed, want",
    [
        pytest.param(
            skills(go_red=protocol()),
            ["proto-tidy: not placed"],
            id="a rule in no protocol is not placed",
        ),
        pytest.param(
            skills(go_red=protocol(steps=["clock-inject", "proto-tidy"])),
            ["clock-inject: placed 2 times: go-green, go-red"],
            id="two protocols citing one id place it twice",
        ),
        pytest.param(
            skills(go_red=protocol(not_a_step=["clock-inject", "proto-tidy"])),
            ["clock-inject: placed 2 times: go-green, go-red"],
            id="a Not a step entry beside another protocol's step places it twice",
        ),
        pytest.param(
            skills(go_review=protocol(not_a_step=["clock-inject"])),
            ["clock-inject: placed 2 times: go-green, go-review"],
            id="a go-review Not a step entry counts beside go-green's step",
        ),
        pytest.param(
            skills(go_green=protocol(steps=["clock-inject", "no-such-id"])),
            ["no-such-id: not a go.md rule id"],
            id="an id go.md does not have is named",
        ),
    ],
)
def test_a_rule_placed_nowhere_or_twice_is_named(placed, want):
    assert coverage.failures(go_md(), placed) == want


def test_several_failures_print_in_go_md_order_then_unknown_ids_alphabetically():
    placed = skills(
        go_green=protocol(steps=["zz-unknown", "aa-unknown"]),
        go_red=protocol(steps=["proto-tidy"]),
        go_review=protocol(guard=["proto-tidy"]),
    )

    got = coverage.failures(go_md("proto-tidy", "clock-inject", "fail-loud"), placed)

    assert got == [
        "proto-tidy: placed 2 times: go-red, go-review",
        "clock-inject: not placed",
        "fail-loud: not placed",
        "aa-unknown: not a go.md rule id",
        "zz-unknown: not a go.md rule id",
    ]


def test_unknown_ids_print_alphabetically_whatever_order_they_are_cited_in():
    # Six ids, because a set's order is random per run: an unsorted result
    # matches the sorted one by chance once in 720 runs, not once in two.
    placed = skills(
        go_green=protocol(
            steps=["clock-inject", "ff-unknown", "ee-unknown", "dd-unknown"]
        ),
        go_red=protocol(
            steps=["proto-tidy", "cc-unknown", "bb-unknown", "aa-unknown"]
        ),
    )

    got = coverage.failures(go_md(), placed)

    assert got == [
        "aa-unknown: not a go.md rule id",
        "bb-unknown: not a go.md rule id",
        "cc-unknown: not a go.md rule id",
        "dd-unknown: not a go.md rule id",
        "ee-unknown: not a go.md rule id",
        "ff-unknown: not a go.md rule id",
    ]


def test_a_citation_wrapped_onto_the_next_line_is_read():
    placed = skills(
        go_green=protocol()
        + "## When you add code\n1. Do the thing that takes a long line (go.md\n"
        "   clock-inject).\n",
    )

    assert coverage.failures(go_md(), placed) == []


def test_an_argument_prints_the_usage_and_exits_2(capsys):
    code = coverage.main(["--stale-flag"])

    assert (code, capsys.readouterr().err) == (2, "usage: script/protocol-coverage\n")


@dataclass(frozen=True)
class Outcome:
    exit_code: int
    stdout: str


def run_on(tmp_path, placed):
    """Lay out go.md and the protocols as the repo does, and run a copy of the script."""
    (tmp_path / "script").mkdir()
    shutil.copy(SCRIPT, tmp_path / "script" / "protocol-coverage")
    (tmp_path / "languages").mkdir()
    (tmp_path / "languages" / "go.md").write_text(go_md())
    for name, text in placed.items():
        (tmp_path / "plugin" / "skills" / name).mkdir(parents=True)
        (tmp_path / "plugin" / "skills" / name / "SKILL.md").write_text(text)
    done = subprocess.run(
        [sys.executable, str(tmp_path / "script" / "protocol-coverage")],
        capture_output=True,
        text=True,
    )
    return Outcome(done.returncode, done.stdout)


def test_the_script_exits_0_when_every_rule_is_placed_once(tmp_path):
    assert run_on(tmp_path, skills()) == Outcome(0, "")


def test_the_script_exits_1_and_names_a_rule_placed_nowhere(tmp_path):
    assert run_on(tmp_path, skills(go_red=protocol())) == Outcome(
        1, "proto-tidy: not placed\n"
    )
