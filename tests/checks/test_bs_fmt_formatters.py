"""bs-fmt running a project's own formatters from script/fmt.d/.

Run in process on real git repositories. The formatters are real shell
scripts that record how they were started, outside the repository; the
markdown formatter is the fake in repos.py.
"""

import os
from dataclasses import dataclass
from pathlib import Path

import pytest

from bs_checks.cli import main
from checks.repos import (
    MESSY,
    TIDY,
    commit,
    formatter,
    git,
    replace_with_link,
    tidy,
    write,
)

pytestmark = pytest.mark.slow

GO = "package a\n"


def logged(path):
    return path.read_text().splitlines() if path.exists() else []


@dataclass(frozen=True)
class Run:
    status: int
    stdout: str
    stderr: str
    # Each call but file-types, as (formatter, argument, ...).
    calls: list


def passed(*calls):
    return Run(0, "", "", list(calls))


@pytest.fixture
def run(repo, capfd):
    def run_(argv=(), ci=None):
        status = main(
            list(argv),
            environ={} if ci is None else {"CI": ci},
            format_markdown=tidy,
        )
        printed = capfd.readouterr()
        calls = [
            tuple(line.split("|")[:-1])
            for line in logged(repo.parent / "calls")
        ]
        return Run(status, printed.out, printed.err, calls)

    return run_


def test_a_formatter_gets_the_uncommitted_files_of_its_types_in_one_call(run):
    formatter("go", types="go")
    commit()
    write("c.go", GO)
    write("b.txt", "text\n")
    write("a.go", GO)

    assert run() == passed(("go", "fmt", "a.go", "c.go"))


def test_a_formatter_gets_a_file_committed_on_the_branch(run):
    formatter("go", types="go")
    commit()
    git("switch", "-q", "-c", "work")
    write("a.go", GO)
    commit()

    assert run() == passed(("go", "fmt", "a.go"))


@pytest.mark.parametrize(
    "types,argv,ci,calls",
    [
        pytest.param(
            "*",
            [],
            None,
            [("own", "fmt")],
            id="a star formatter runs with nothing changed",
        ),
        pytest.param(
            "*",
            [],
            "true",
            [("own", "fmt", "--check")],
            id="a star formatter gets --check and no file under CI",
        ),
        pytest.param(
            "go",
            [],
            None,
            [],
            id="a formatter with no file of its types is not run",
        ),
        pytest.param(
            "go",
            [],
            "true",
            [("own", "fmt", "--check", "a.go")],
            id="under CI a formatter gets --check and then the tracked files",
        ),
        pytest.param(
            "py go",
            [],
            "true",
            [("own", "fmt", "--check", "a.go")],
            id="a formatter of two types gets the files of either",
        ),
        pytest.param(
            "go",
            ["--all"],
            None,
            [("own", "fmt", "a.go")],
            id="--all gives a formatter the tracked files without --check",
        ),
    ],
)
def test_how_a_formatter_is_started(run, types, argv, ci, calls):
    formatter("own", types=types)
    write("a.go", GO)
    commit()
    git("switch", "-q", "-c", "work")

    assert run(argv=argv, ci=ci) == passed(*calls)


def test_a_formatter_gets_no_deleted_file_and_no_symlink(run):
    formatter("go", types="go")
    write("a.go", GO)
    write("gone.go", GO)
    Path("link.go").symlink_to("a.go")
    commit()
    Path("gone.go").unlink()

    assert run(argv=["--all"]) == passed(("go", "fmt", "a.go"))


def test_a_formatter_gets_no_file_behind_a_symlinked_directory(run):
    formatter("go", types="go")
    write("../outside/a.go", GO)
    write("docs/a.go", GO)
    commit()
    git("switch", "-q", "-c", "work")
    replace_with_link("docs", "../outside")
    commit()

    assert run() == passed()


def test_a_path_that_starts_with_a_dash_is_given_after_dot_slash(run):
    formatter("ts", types="ts")
    commit()
    write("--plugin=./evil.ts", "export {}\n")
    write("a.ts", "export {}\n")

    assert run() == passed(("ts", "fmt", "./--plugin=./evil.ts", "a.ts"))


def test_from_a_subdirectory_a_formatter_runs_at_the_root_with_root_paths(
    run, repo, monkeypatch
):
    formatter("go", types="go", on_fmt="pwd -P")
    commit()
    write("web/src/a b.go", GO)
    monkeypatch.chdir("web")

    assert run() == Run(
        0, f"{repo.resolve()}\n", "", [("go", "fmt", "web/src/a b.go")]
    )


def test_a_formatter_sees_the_path_and_pythonpath_of_the_process(
    run, monkeypatch
):
    path = f"/project/bin{os.pathsep}{os.environ['PATH']}"
    monkeypatch.setenv("PATH", path)
    monkeypatch.setenv("PYTHONPATH", "/project/lib")
    formatter("env", on_fmt='echo "$PATH"; echo "$PYTHONPATH"')

    assert run() == Run(0, f"{path}\n/project/lib\n", "", [("env", "fmt")])


def test_only_what_fmt_prints_and_the_stderr_of_file_types_are_passed_on(run):
    formatter(
        "own",
        on_types="echo types-err >&2",
        on_fmt="echo fmt-out; echo fmt-err >&2",
    )

    assert run() == Run(
        0, "fmt-out\n", "types-err\nfmt-err\n", [("own", "fmt")]
    )


def test_formatters_run_in_name_order(run):
    formatter("c")
    formatter("a")
    formatter("b")

    assert run() == passed(("a", "fmt"), ("b", "fmt"), ("c", "fmt"))


def test_formatters_run_after_the_markdown_formatter(run):
    formatter("own", on_fmt="cat a.md")
    write("a.md", MESSY)

    assert run() == Run(0, TIDY, "", [("own", "fmt")])


def test_a_failed_markdown_file_does_not_stop_the_formatters(run):
    formatter("own")
    commit(a=MESSY)

    assert run(ci="true") == Run(
        1,
        "",
        'Error: File "a.md" is not formatted.\n',
        [("own", "fmt", "--check")],
    )


A_RUN = ("a", "fmt")
B_RUN = ("b", "fmt")


@pytest.mark.parametrize(
    "on_types,on_fmt,calls",
    [
        pytest.param(
            "exit 1",
            "",
            [B_RUN],
            id="a formatter whose file-types exits 1 is not run and fails",
        ),
        pytest.param(
            "",
            "exit 1",
            [A_RUN, B_RUN],
            id="a formatter whose fmt exits 1 fails",
        ),
        pytest.param(
            "",
            "exit 2",
            [A_RUN, B_RUN],
            id="a formatter whose fmt exits 2 makes the run exit 1",
        ),
        pytest.param(
            "",
            "kill -TERM $$",
            [A_RUN, B_RUN],
            id="a formatter killed by a signal fails",
        ),
    ],
)
def test_a_failed_formatter_does_not_stop_the_next(
    run, on_types, on_fmt, calls
):
    formatter("a", on_types=on_types, on_fmt=on_fmt)
    formatter("b")

    assert run() == Run(1, "", "Error: script/fmt.d/a failed\n", calls)


def a_script_with(text):
    write("script/fmt.d/a", text)
    Path("script/fmt.d/a").chmod(0o755)


def with_a_missing_interpreter():
    a_script_with("#!/nonexistent\n")


def with_no_interpreter_line():
    a_script_with("echo go\n")


def no_longer_executable_after_file_types():
    formatter("a", on_types='chmod -x "$0"')


@pytest.mark.parametrize(
    "arrange,reason",
    [
        pytest.param(
            with_a_missing_interpreter,
            "No such file or directory",
            id="a formatter with a missing interpreter fails with the reason",
        ),
        pytest.param(
            with_no_interpreter_line,
            "Exec format error",
            id="a formatter with no #! line fails with the reason",
        ),
        pytest.param(
            no_longer_executable_after_file_types,
            "Permission denied",
            id="a formatter whose fmt call cannot be started says why",
        ),
    ],
)
def test_a_formatter_that_cannot_be_started_fails(run, arrange, reason):
    arrange()
    formatter("b")

    assert run() == Run(
        1, "", f"{reason}\nError: script/fmt.d/a failed\n", [B_RUN]
    )


def test_each_failed_formatter_gives_its_own_line(run):
    formatter("a", on_fmt="exit 1")
    formatter("b", on_fmt="exit 1")

    assert run() == Run(
        1,
        "",
        "Error: script/fmt.d/a failed\nError: script/fmt.d/b failed\n",
        [A_RUN, B_RUN],
    )


def test_a_failed_formatter_name_is_shown_escaped(run):
    path = "script/fmt.d/a\n\x1b[2J"
    write(path, "#!/usr/bin/env sh\n[ \"$1\" = file-types ] && echo '*'\n")
    Path(path).chmod(0o755)

    assert run() == Run(
        1, "", "Error: script/fmt.d/a\\n\\x1b[2J failed\n", []
    )


@pytest.mark.parametrize("name", ["markdown", "size"])
def test_an_executable_formatter_named_like_a_shared_check_stops_the_run(
    run, repo, name
):
    formatter("a")
    formatter(name)
    write("a.md", MESSY)

    got = run()

    assert (got, logged(repo.parent / "asked"), Path("a.md").read_text()) == (
        Run(
            2,
            "",
            f'Error: File "script/fmt.d/{name}" is named like a shared check.'
            " Remove it or give it another name.\n",
            [],
        ),
        [],
        MESSY,
    )


def test_a_file_in_fmt_d_that_is_not_executable_is_skipped(run):
    formatter("go", executable=False)
    formatter("markdown", executable=False)
    formatter("size", executable=False)
    write("a.md", MESSY)

    got = run()

    assert (got, Path("a.md").read_text()) == (passed(), TIDY)
