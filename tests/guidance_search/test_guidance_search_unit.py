"""plugin/script/guidance-search: each rule, on `main` and made-up texts."""

import datetime
import importlib.machinery
import importlib.util
import json
import sqlite3
from pathlib import Path

import pytest

REPO = Path(__file__).resolve().parents[2]
SCRIPT = REPO / "plugin" / "script" / "guidance-search"


def load_script():
    loader = importlib.machinery.SourceFileLoader("guidance_search", str(SCRIPT))
    module = importlib.util.module_from_spec(
        importlib.util.spec_from_loader(loader.name, loader)
    )
    loader.exec_module(module)
    return module


guidance_search = load_script()


def tree(tmp_path, files):
    """A folder of texts laid out as plugin/ is."""
    root = tmp_path / "root"
    for folder in ("tenets", "strategies", "languages"):
        (root / folder).mkdir(parents=True)
    for name, text in files.items():
        (root / f"{name}.md").write_text(text)
    return root


def headings(out):
    return [line for line in out.splitlines() if line and not line.startswith(" ")]


def step(text):
    return f"# Title\n\n1. {text} and some more words to make it long enough.\n"


def test_at_most_five_passages_are_printed_best_first(tmp_path, capsys):
    files = {f"strategies/s{n}": step("the gadget is here " + "filler " * n) for n in range(7)}
    root = tree(tmp_path, files)

    code = guidance_search.main(["gadget"], root=root)

    assert code == 0
    assert headings(capsys.readouterr().out) == [f"strategies/s{n}" for n in range(5)]


@pytest.mark.parametrize("name", ["FORMAT", "FUTURES", "RELATIONSHIPS"])
def test_the_files_about_the_layer_are_never_found(tmp_path, capsys, name):
    text = step("the gadget is here")
    root = tree(tmp_path, {f"strategies/{name}": text, f"tenets/{name}": text})

    guidance_search.main(["gadget"], root=root)

    assert f"/{name}" not in capsys.readouterr().out


@pytest.mark.parametrize(
    "question", ["zzqx", "how do I", ""], ids=["no match", "only common words", "empty"]
)
def test_a_question_that_matches_nothing_says_so(tmp_path, capsys, question):
    root = tree(tmp_path, {"strategies/s": step("the gadget is here")})

    code = guidance_search.main([question], root=root)

    out, err = capsys.readouterr()
    assert (code, out, err) == (
        0,
        "nothing found; try the words a rule about this would use\n",
        "",
    )


@pytest.mark.parametrize(
    "rationale",
    [
        "<!-- Rationale below, read when\nreviewing. -->\n\n## Rationale\n\nBecause.\n",
        "## Rationale\n\nBecause.\n",
    ],
    ids=["announced by a comment", "with no comment"],
)
def test_a_source_is_shown_without_its_rationale(tmp_path, capsys, rationale):
    body = "# Title\n\n<!-- kept -->\n\n1. Do it.\n"
    root = tree(tmp_path, {"strategies/s": f"{body}\n{rationale}"})

    code = guidance_search.main(["--show", "strategies/s"], root=root)

    assert (code, capsys.readouterr().out) == (0, body)


ENTRIES = """**{id}.** Keep the {word} short,
and on two lines.

- A list stays.

A second paragraph stays.
Source: one place
and a second line of it.
Differs: we differ
on two lines
and three.
Rows: A 1; B 2;
C 3.
"""
RULE = ENTRIES.format(id="gadget-name", word="gadget")
RULE_AS_SHOWN = """**gadget-name.** Keep the gadget short,
and on two lines.

- A list stays.

A second paragraph stays.
"""
GO = f"""# Go

Source: says where a rule is from.

## Naming

{RULE}
### Other

{ENTRIES.format(id="other-rule", word="widget")}
## Sources

Table keys.
"""


@pytest.mark.parametrize(
    ("rule", "shown"),
    [
        pytest.param("gadget-name", RULE_AS_SHOWN, id="followed by another heading"),
        pytest.param(
            "other-rule",
            RULE_AS_SHOWN.replace("gadget-name", "other-rule").replace("gadget", "widget"),
            id="the last before the sources",
        ),
    ],
)
def test_a_rule_is_shown_whole_without_where_it_came_from(tmp_path, capsys, rule, shown):
    root = tree(tmp_path, {"languages/go": GO})

    code = guidance_search.main(["--show", f"go.md {rule}"], root=root)

    assert (code, capsys.readouterr().out) == (0, shown)


def test_a_language_adds_a_list_of_its_rules_after_the_general_passages(tmp_path, capsys):
    root = tree(tmp_path, {"strategies/s": step("the gadget is here"), "languages/go": GO})
    guidance_search.main(["gadget"], root=root)
    general = capsys.readouterr().out

    code = guidance_search.main(["--language", "go", "gadget"], root=root)

    out = capsys.readouterr().out
    rules = out.removeprefix(general)
    assert (code, out.startswith(general)) == (0, True), out
    assert headings(rules) == ["Go rules", "go.md gadget-name"], out


def test_at_most_five_rules_are_listed_best_first(tmp_path, capsys):
    rules = "\n".join(
        f"**r{n}.** The gadget {'filler ' * n}rule.\n" for n in range(7)
    )
    root = tree(tmp_path, {"languages/go": rules})

    guidance_search.main(["--language", "go", "gadget"], root=root)

    assert headings(capsys.readouterr().out) == ["Go rules"] + [
        f"go.md r{n}" for n in range(5)
    ]


def test_the_go_rule_for_naming_a_package_is_found(capsys):
    guidance_search.main(["--language", "go", "how do I name a package"])

    assert "go.md pkg-naming" in headings(capsys.readouterr().out)


def test_a_language_with_no_rules_names_those_that_have_them(tmp_path, capsys):
    root = tree(tmp_path, {"languages/go": GO, "languages/zig": GO})

    code = guidance_search.main(["--language", "cobol", "a name"], root=root)

    out, err = capsys.readouterr()
    assert (code, out, err) == (
        2,
        "",
        "no rules for cobol; there are rules for: go, zig\n",
    )


@pytest.mark.parametrize(
    ("who", "want_who"),
    [({"GUIDANCE_SEARCH_WHO": "a-builder"}, {"who": "a-builder"}), ({}, {})],
    ids=["who is set", "who is not set"],
)
def test_each_search_adds_a_line_to_the_named_log(tmp_path, who, want_who):
    root = tree(tmp_path, {"strategies/s": step("the gadget is here"), "languages/go": GO})
    log = tmp_path / "log.jsonl"
    env = {"GUIDANCE_SEARCH_LOG": str(log), **who}
    now = lambda: datetime.datetime(2001, 2, 3, 4, 5, 6, tzinfo=datetime.timezone.utc)

    guidance_search.main(["--language", "go", "the", "gadget"], root=root, env=env, now=now)
    guidance_search.main(["zzqx"], root=root, env=env, now=now)

    at = {"at": "2001-02-03T04:05:06+00:00"}
    assert [json.loads(line) for line in log.read_text().splitlines()] == [
        {**at, "question": "the gadget", **want_who, "found": ["strategies/s", "go.md gadget-name"]},
        {**at, "question": "zzqx", **want_who, "found": []},
    ]


def test_a_log_that_cannot_be_written_does_not_fail_the_search(tmp_path, capsys):
    root = tree(tmp_path, {"strategies/s": step("the gadget is here")})
    log = tmp_path / "no-such-folder" / "log.jsonl"

    code = guidance_search.main(["gadget"], root=root, env={"GUIDANCE_SEARCH_LOG": str(log)})

    out, err = capsys.readouterr()
    assert (code, headings(out), err) == (
        0,
        ["strategies/s"],
        f"search not logged: [Errno 2] No such file or directory: '{log}'\n",
    )


def test_without_a_named_log_no_file_is_written(tmp_path, monkeypatch):
    root = tree(tmp_path, {"strategies/s": step("the gadget is here")})
    monkeypatch.chdir(tmp_path)
    before = sorted(tmp_path.rglob("*"))

    guidance_search.main(["gadget"], root=root, env={})

    assert sorted(tmp_path.rglob("*")) == before


class NoFts5:
    def execute(self, sql, *args):
        raise sqlite3.OperationalError("no such module: fts5")


@pytest.mark.parametrize("argv", [["gadget"], ["--show", "strategies/s"]])
def test_a_python_without_full_text_search_is_named_as_the_need(tmp_path, capsys, argv):
    root = tree(tmp_path, {"strategies/s": step("the gadget is here")})

    code = guidance_search.main(argv, root=root, connect=lambda path: NoFts5())

    out, err = capsys.readouterr()
    assert (code, out, err) == (
        2,
        "",
        "guidance-search needs Python with SQLite's FTS5\n",
    )
