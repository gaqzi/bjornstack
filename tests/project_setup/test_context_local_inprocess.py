"""Sociable tests of script/local/context.py wiring in script/context, run in-process.

context.main runs in this process against the fake bd, with the repo's
script/local/context.py written by the case, so the six knob rows, the
--area hook row, the refused-call rows and the no-module invariant are
covered without growing the black-box budget, which holds the one hook row
that proves script/context imports its module. The pure rules beneath are
pinned in test_context_local_unit.py.

The default state: an areas file listing api, core and web; bead rb-b1
"Export one order" labelled area:api; decision rb-d1 "Handlers return typed
errors" accepted for api. A case overrides only what it needs.
"""

import pytest

from project_setup import a
from project_setup.scripts import env_with_first_on_path, load_script

context = load_script("context")

WEB_DECISION = (
    a.decision()
    .with_id("rb-d3")
    .with_title("Pages render on the server")
    .with_labels("area:web")
    .accepted()
)
ALL_DECISIONS = "CONTEXT_ALL_DECISIONS = 1\n"
NO_EPIC_DESIGN = "CONTEXT_EPIC_DESIGN = 0\n"
AFTER_HOOK = (
    "def context_after(bead_id, areas):\n"
    "    print('after', bead_id or '-', *areas)\n"
    "    return 3\n"
)

DEFAULT_OUTPUT = (
    "rb-b1 [OPEN] Export one order\n"
    "Labels: area:api\n"
    "\n"
    "DESCRIPTION\n"
    "  Write one order as JSON.\n"
    "\n"
    "━━ Dependencies\n"
    "\n"
    "(none)\n"
    "\n"
    "━━ Decisions for: api\n"
    "\n"
    "rb-d1  Handlers return typed errors\n"
    "\n"
    "Read a decision in full, with its rationale: bd show <id>\n"
)


def areas_text(**api):
    return a.areas().with_area("api", **api).with_area("core").with_area("web").text()


def default_records(*more):
    errors = (
        a.decision()
        .with_id("rb-d1")
        .with_title("Handlers return typed errors")
        .accepted()
    )
    return a.jsonl(a.bead().build(), errors.build(), *[m.build() for m in more])


def under_epic():
    epic = (
        a.bead()
        .with_id("rb-e1")
        .epic()
        .with_title("Orders")
        .with_design("Orders are append-only.")
    )
    return a.jsonl(a.bead().with_parent("rb-e1").build(), epic.build())


def repo_with(
    tmp_path, monkeypatch, fake_bin, areas=None, records=None, local=None, files=None
):
    """The repo as the case needs it; `local` is the text of script/local/context.py, absent when None."""
    repo = tmp_path / "repo"
    (repo / "script").mkdir(parents=True)
    (repo / ".beads").mkdir()
    (repo / ".bjornstack").mkdir()
    (repo / ".bjornstack" / "project-areas.json").write_text(areas or areas_text())
    answer = tmp_path / "records.jsonl"
    answer.write_text(records or default_records(), encoding="utf-8")
    if local is not None:
        (repo / "script" / "local").mkdir()
        (repo / "script" / "local" / "context.py").write_text(local)
    for relative, text in (files or {}).items():
        (repo / relative).parent.mkdir(parents=True, exist_ok=True)
        (repo / relative).write_text(text)
    for name, value in env_with_first_on_path(
        fake_bin, BD_FAKE_RECORDS=str(answer)
    ).items():
        monkeypatch.setenv(name, value)
    monkeypatch.setattr(context, "__file__", str(repo / "script" / "context.py"))
    monkeypatch.chdir(tmp_path)
    return repo


def output_of(capsys, *args):
    context.main(["script/context", *args])
    return capsys.readouterr().out


def test_without_a_local_module_the_bead_context_is_what_it_is_today(
    tmp_path, monkeypatch, capsys, fake_bin
):
    repo_with(tmp_path, monkeypatch, fake_bin)

    assert output_of(capsys, "rb-b1") == DEFAULT_OUTPUT


@pytest.mark.parametrize(
    "local",
    [
        pytest.param("", id="an_empty_file"),
        pytest.param(
            "# CONTEXT_ALL_DECISIONS = 1\n# def context_after(b, a): return 3\n",
            id="only_comments",
        ),
    ],
)
def test_a_local_module_with_nothing_but_comments_changes_nothing(
    tmp_path, monkeypatch, capsys, fake_bin, local
):
    repo_with(
        tmp_path,
        monkeypatch,
        fake_bin,
        records=default_records(WEB_DECISION),
        local=local,
    )

    assert output_of(capsys, "rb-b1") == DEFAULT_OUTPUT


def test_all_decisions_switched_on_prints_the_decisions_of_an_area_the_bead_does_not_carry(
    tmp_path, monkeypatch, capsys, fake_bin
):
    repo_with(
        tmp_path,
        monkeypatch,
        fake_bin,
        records=default_records(WEB_DECISION),
        local=ALL_DECISIONS,
    )

    assert "Pages render on the server" in output_of(capsys, "rb-b1")


def test_all_decisions_switched_on_still_prints_the_decisions_of_the_beads_own_area(
    tmp_path, monkeypatch, capsys, fake_bin
):
    repo_with(
        tmp_path,
        monkeypatch,
        fake_bin,
        records=default_records(WEB_DECISION),
        local=ALL_DECISIONS,
    )

    assert "Handlers return typed errors" in output_of(capsys, "rb-b1")


def test_all_decisions_in_a_comment_prints_no_decision_of_another_area(
    tmp_path, monkeypatch, capsys, fake_bin
):
    repo_with(
        tmp_path,
        monkeypatch,
        fake_bin,
        records=default_records(WEB_DECISION),
        local="# CONTEXT_ALL_DECISIONS = 1\n",
    )

    assert "Pages render on the server" not in output_of(capsys, "rb-b1")


def test_all_decisions_switched_on_prints_the_decisions_of_every_area_on_the_area_path_too(
    tmp_path, monkeypatch, capsys, fake_bin
):
    repo_with(
        tmp_path,
        monkeypatch,
        fake_bin,
        records=default_records(WEB_DECISION),
        local=ALL_DECISIONS,
    )

    assert "Pages render on the server" in output_of(capsys, "--area", "api")


def test_rules_are_read_from_the_directory_the_local_module_names(
    tmp_path, monkeypatch, capsys, fake_bin
):
    repo_with(
        tmp_path,
        monkeypatch,
        fake_bin,
        areas=areas_text(rules=["api"]),
        local='CONTEXT_RULES_DIR = ".claude/agent-rules"\n',
        files={".claude/agent-rules/api.md": "Call the API through the client.\n"},
    )

    assert "Call the API through the client." in output_of(capsys, "rb-b1")


def test_rules_of_the_default_directory_are_not_read_when_the_local_module_names_another(
    tmp_path, monkeypatch, capsys, fake_bin
):
    repo_with(
        tmp_path,
        monkeypatch,
        fake_bin,
        areas=areas_text(rules=["api"]),
        local='CONTEXT_RULES_DIR = ".claude/agent-rules"\n',
        files={".claude/rules/api.md": "Default rules text.\n"},
    )

    assert "Default rules text." not in output_of(capsys, "rb-b1")


def test_a_bead_under_an_epic_prints_the_epics_design_by_default(
    tmp_path, monkeypatch, capsys, fake_bin
):
    repo_with(tmp_path, monkeypatch, fake_bin, records=under_epic())

    assert "Orders are append-only." in output_of(capsys, "rb-b1")


def test_epic_design_switched_off_prints_no_design_of_the_epic(
    tmp_path, monkeypatch, capsys, fake_bin
):
    repo_with(
        tmp_path, monkeypatch, fake_bin, records=under_epic(), local=NO_EPIC_DESIGN
    )

    assert "Orders are append-only." not in output_of(capsys, "rb-b1")


def test_epic_design_switched_off_prints_no_epic_heading(
    tmp_path, monkeypatch, capsys, fake_bin
):
    repo_with(
        tmp_path, monkeypatch, fake_bin, records=under_epic(), local=NO_EPIC_DESIGN
    )

    assert "━━ Epic" not in output_of(capsys, "rb-b1")


def test_epic_design_switched_off_still_prints_the_bead(
    tmp_path, monkeypatch, capsys, fake_bin
):
    repo_with(
        tmp_path, monkeypatch, fake_bin, records=under_epic(), local=NO_EPIC_DESIGN
    )

    assert "Export one order" in output_of(capsys, "rb-b1")


def hooked_areas():
    return (
        a.areas()
        .with_area("api", loads=["core"])
        .with_area("core")
        .with_area("web")
        .text()
    )


def test_the_hook_on_the_area_path_runs_last_with_no_bead_and_the_areas_with_their_loads_and_sets_the_exit_code(
    tmp_path, monkeypatch, capsys, fake_bin
):
    repo_with(tmp_path, monkeypatch, fake_bin, areas=hooked_areas(), local=AFTER_HOOK)

    with pytest.raises(SystemExit) as exited:
        context.main(["script/context", "--area", "api,web"])

    assert (exited.value.code, capsys.readouterr().out.splitlines()[-1]) == (
        3,
        "after - api core web",
    )


def test_the_hook_on_the_bead_path_runs_last_with_the_bead_and_its_areas_with_their_loads(
    tmp_path, monkeypatch, capsys, fake_bin
):
    repo_with(tmp_path, monkeypatch, fake_bin, areas=hooked_areas(), local=AFTER_HOOK)

    with pytest.raises(SystemExit) as exited:
        context.main(["script/context", "rb-b1"])

    assert (exited.value.code, capsys.readouterr().out.splitlines()[-1]) == (
        3,
        "after rb-b1 api core",
    )


def test_a_hook_that_returns_nothing_leaves_the_run_ending_normally_after_its_output(
    tmp_path, monkeypatch, capsys, fake_bin
):
    repo_with(
        tmp_path,
        monkeypatch,
        fake_bin,
        areas=hooked_areas(),
        local="def context_after(bead_id, areas):\n    print('after')\n",
    )

    context.main(["script/context", "rb-b1"])

    assert capsys.readouterr().out.splitlines()[-1] == "after"


@pytest.mark.parametrize(
    "args, want_code",
    [
        pytest.param([], 2, id="a_call_with_no_arguments"),
        pytest.param(
            ["--area", "billing"], 2, id="an_area_the_areas_file_does_not_list"
        ),
        pytest.param(["rb-zzz"], 1, id="a_bead_bd_does_not_export"),
    ],
)
def test_a_refused_call_does_not_run_the_hook(
    tmp_path, monkeypatch, capsys, fake_bin, args, want_code
):
    repo_with(tmp_path, monkeypatch, fake_bin, areas=hooked_areas(), local=AFTER_HOOK)

    with pytest.raises(SystemExit) as exited:
        context.main(["script/context", *args])

    captured = capsys.readouterr()
    assert (exited.value.code, "after" in captured.out + captured.err) == (
        want_code,
        False,
    )


def test_a_call_that_cannot_be_read_does_not_load_the_local_module(
    tmp_path, monkeypatch, capsys, fake_bin
):
    repo_with(tmp_path, monkeypatch, fake_bin, local="print('loaded')\n")

    with pytest.raises(SystemExit):
        context.main(["script/context"])

    captured = capsys.readouterr()
    assert ("loaded" in captured.out + captured.err) is False


def test_rules_are_read_from_the_directory_the_local_module_names_on_the_area_path_too(
    tmp_path, monkeypatch, capsys, fake_bin
):
    repo_with(
        tmp_path,
        monkeypatch,
        fake_bin,
        areas=areas_text(rules=["api"]),
        local='CONTEXT_RULES_DIR = ".claude/agent-rules"\n',
        files={".claude/agent-rules/api.md": "Call the API through the client.\n"},
    )

    assert "Call the API through the client." in output_of(capsys, "--area", "api")


def test_the_hook_on_the_bead_path_gets_no_areas_when_the_areas_file_cannot_be_read(
    tmp_path, monkeypatch, capsys, fake_bin
):
    repo_with(tmp_path, monkeypatch, fake_bin, areas="not json", local=AFTER_HOOK)

    with pytest.raises(SystemExit) as exited:
        context.main(["script/context", "rb-b1"])

    assert (exited.value.code, capsys.readouterr().out.splitlines()[-1]) == (
        3,
        "after rb-b1",
    )


BAD_RULES_DIRS = [
    pytest.param("5", "5", id="a_number"),
    pytest.param("['x']", "['x']", id="a_list"),
    pytest.param("'/outside/rules'", "/outside/rules", id="an_absolute_directory"),
    pytest.param("'../outside'", "../outside", id="a_leading_parent_component"),
    pytest.param(
        "'rules/../other'", "rules/../other", id="a_parent_component_in_the_middle"
    ),
]


@pytest.mark.parametrize("value, shown", BAD_RULES_DIRS)
def test_a_rules_directory_that_cannot_be_used_ends_the_call_with_nothing_printed_and_no_hook(
    tmp_path, monkeypatch, capsys, fake_bin, value, shown
):
    repo_with(
        tmp_path,
        monkeypatch,
        fake_bin,
        local=f"CONTEXT_RULES_DIR = {value}\n" + AFTER_HOOK,
    )

    with pytest.raises(SystemExit) as exited:
        context.main(["script/context", "rb-b1"])

    assert (exited.value.code, capsys.readouterr().out) == (2, "")


@pytest.mark.parametrize("value, shown", BAD_RULES_DIRS)
def test_the_refusal_of_a_rules_directory_that_cannot_be_used_names_the_value_on_stderr(
    tmp_path, monkeypatch, capsys, fake_bin, value, shown
):
    repo_with(tmp_path, monkeypatch, fake_bin, local=f"CONTEXT_RULES_DIR = {value}\n")

    with pytest.raises(SystemExit):
        context.main(["script/context", "rb-b1"])

    err = capsys.readouterr().err
    assert (err.startswith("script/context: CONTEXT_RULES_DIR"), shown in err) == (
        True,
        True,
    )


@pytest.mark.parametrize("value, shown", BAD_RULES_DIRS)
def test_a_rules_directory_that_cannot_be_used_leaves_the_bead_unclaimed(
    tmp_path, monkeypatch, capsys, fake_bin, value, shown
):
    repo_with(tmp_path, monkeypatch, fake_bin, local=f"CONTEXT_RULES_DIR = {value}\n")

    with pytest.raises(SystemExit):
        context.main(["script/context", "rb-b1", "--claim"])

    assert (tmp_path / "records.jsonl").read_text(encoding="utf-8") == default_records()


def test_a_rules_directory_whose_name_only_starts_with_two_dots_is_not_refused(
    tmp_path, monkeypatch, capsys, fake_bin
):
    repo_with(tmp_path, monkeypatch, fake_bin, local='CONTEXT_RULES_DIR = "..rules"\n')

    assert output_of(capsys, "rb-b1") == DEFAULT_OUTPUT
