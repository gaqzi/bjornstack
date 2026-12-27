"""Which files a project's .bjornstack/checks.toml leaves alone."""

import re
import tomllib
from dataclasses import dataclass

_ENTRY_KEYS = ("path", "checks", "why")
# `**/` stands for whole folders only at the start of a path or of a name.
_WILDCARD = re.compile(r"((?<![^/])\*\*/|\*\*|\*)")
_WILDCARD_REGEXES = {"**/": "(?:.*/)?", "**": ".*", "*": "[^/]*"}


class BrokenList(Exception):
    """The list cannot be used.

    mistakes holds every one found, each worded to follow the file's name in
    an error message.
    """

    def __init__(self, mistakes):
        super().__init__(*mistakes)
        self.mistakes = tuple(mistakes)


@dataclass(frozen=True)
class Exemption:
    """The checks that leave alone the files whose path matches path."""

    path: str
    checks: tuple[str, ...]


def parse_exemptions(content, known_checks):
    """Return the exemptions listed in content, the bytes of the file.

    known_checks are the names an entry may list. Raises BrokenList when
    content is not UTF-8 or not TOML, with that one mistake, or else with
    every mistake in the list.
    """
    document = _parse_toml(content)
    entries = document.get("exempt", [])
    mistakes = [
        f'has the unknown key "{key}".' for key in document if key != "exempt"
    ]
    if not isinstance(entries, list):
        mistakes.append(
            "has an exempt that is not a list of [[exempt]] tables."
        )
        raise BrokenList(mistakes)
    for number, entry in enumerate(entries, start=1):
        mistakes.extend(_entry_mistakes(number, entry, known_checks))
    if mistakes:
        raise BrokenList(mistakes)
    return tuple(
        Exemption(entry["path"], tuple(entry["checks"])) for entry in entries
    )


def is_exempt(path, check, exemptions):
    """Return whether check leaves the file at path alone.

    path is relative to the repository's root.
    """
    return any(
        check in exemption.checks and _matches(exemption.path, path)
        for exemption in exemptions
    )


def _parse_toml(content):
    try:
        return tomllib.loads(content.decode())
    except UnicodeDecodeError as error:
        raise BrokenList(["is not UTF-8."]) from error
    except tomllib.TOMLDecodeError as error:
        raise BrokenList(
            [
                f"is not TOML: {error.msg} at line {error.lineno},"
                f" column {error.colno}."
            ]
        ) from error


def _entry_mistakes(number, entry, known_checks):
    if not isinstance(entry, dict):
        return [f"has [[exempt]] entry {number} that is not a table."]
    where = f"in [[exempt]] entry {number}."
    mistakes = [
        f'has the unknown key "{key}" {where}'
        for key in entry
        if key not in _ENTRY_KEYS
    ]
    path = entry.get("path")
    if not isinstance(path, str) or not path:
        mistakes.append(f"has no path {where}")
    mistakes.extend(
        f"{mistake} {where}"
        for mistake in _checks_mistakes(entry.get("checks"), known_checks)
    )
    why = entry.get("why")
    if not isinstance(why, str) or not why.strip():
        mistakes.append(f"has no why {where}")
    return mistakes


def _checks_mistakes(checks, known_checks):
    if checks is None or checks == []:
        return ["has no checks"]
    if not isinstance(checks, list):
        return ["has checks that are not a list"]
    mistakes = []
    for check in checks:
        if not isinstance(check, str):
            mistakes.append("has a check name that is not a string")
        elif check not in known_checks:
            mistakes.append(f'has the unknown check "{check}"')
    return mistakes


def _matches(pattern, path):
    regex = "".join(
        _WILDCARD_REGEXES.get(part, re.escape(part))
        for part in _WILDCARD.split(pattern)
    )
    return re.fullmatch(regex, path, re.DOTALL) is not None
