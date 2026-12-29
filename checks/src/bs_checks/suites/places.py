"""Where in the project a failed test is, from what its report says."""

import re
from urllib.parse import unquote


# What ends a path in running text, as the inside of a character class.
_ENDS_PATH = r"\s:'\"`<>=,"

# The start of a path that may lead out of the project: /x or ../x.
_LEADS_OUT = r"(?<![\w.\-/])(?:\.\.)?/+(?=[^\s/])"


def _paths_and_lines(text, root, spelled):
    """Return (path, line) for each path and line in text, in order.

    A path is one of spelled, written whole, or else holds nothing of
    _ENDS_PATH, except in the name of root when it starts with it. A relative
    path is left out when a path that leads out, with no line of its own, is
    before it on its line, because it may be the end of that path.
    """
    in_root = re.escape(f"{root}/")
    whole = "".join(
        rf"(?<![^{_ENDS_PATH}(\[{{]){re.escape(path)}|" for path in spelled
    )
    rest = rf"(?:file://)?(?:{in_root})?[^{_ENDS_PATH}]+"
    # Trying a path at each character of a long run takes time that grows with
    # the square of its length. A path found from inside a run is also found
    # from the run's start, unless it begins with something that holds what
    # ends a path: a file:// address, or a root with such a name.
    starts = [rf"(?<![^{_ENDS_PATH}])", "(?=file://)"]
    if re.search(f"[{_ENDS_PATH}]", str(root)):
        starts.append(f"(?={in_root})")
    after_a_line = re.compile(rf"({whole}{rest}):(\d+)")
    anywhere = re.compile(rf"({whole}(?:{'|'.join(starts)}){rest}):(\d+)")
    found, after_last = [], 0
    for match in _one_after_the_other(text, after_a_line, anywhere):
        path, line = match.groups()
        before = text[after_last : match.start()].rsplit("\n", 1)[-1]
        after_last = match.end()
        absolute = path.lstrip("([{").startswith(("/", "file://"))
        if absolute or not re.search(_LEADS_OUT, before):
            found.append((path, line))
    return found


def _one_after_the_other(text, after_a_line, anywhere):
    """Yield the matches in text, as re.finditer does.

    after_a_line is tried only where the last match ended, the one place inside
    a run where a path may begin; anywhere is searched for from there.
    """
    end = 0
    while match := after_a_line.match(text, end) or anywhere.search(text, end):
        yield match
        end = match.end()


def _spellings_that_would_be_cut(root, named):
    """Return how text may write the files of named whose paths would be cut.

    Those are the paths holding something of _ENDS_PATH: from root, as an
    absolute path, as a file:// address, and every end of them that still
    holds such a character. The longest is first, so that it is tried first.
    """
    cuts = re.compile(f"[{_ENDS_PATH}]")
    spelled = set()
    for path in set().union(*named.values()):
        if not cuts.search(path):
            continue
        parts = path.split("/")
        ends = ("/".join(parts[start:]) for start in range(len(parts)))
        spelled.update(end for end in ends if cuts.search(end))
        spelled.update((f"{root}/{path}", f"file://{root}/{path}"))
    return sorted(spelled, key=len, reverse=True)


def files_by_name(files):
    """Return {file name: paths with that name} of the paths in files."""
    named = {}
    for path in files:
        named.setdefault(path.rsplit("/", 1)[-1], set()).add(path)
    return named


def find_place(case, root, named):
    """Return where case is: "path:line", "path" or "" when not known.

    root is the project's folder and named its files, as files_by_name gives
    them; the path returned is from root. The first path and line of the
    error that match a file give the place, else the file attribute does.
    """
    spelled = _spellings_that_would_be_cut(root, named)
    for said, line in _paths_and_lines(case.error, root, spelled):
        path = _project_file(said.lstrip("([{"), case.class_name, root, named)
        if path is not None:
            return f"{path}:{line}"
    return _project_file(case.file, case.class_name, root, named) or ""


def _project_file(said, class_name, root, named):
    """Return the one file of named that the path said means, or None."""
    if said.startswith("file://"):
        said = unquote(said.removeprefix("file://"))
    if said.startswith("/"):
        inside = said.removeprefix(f"{root}/")
        found = inside != said and inside in _with_name_of(inside, named)
        return inside if found else None
    said = said.removeprefix("./")
    candidates = _with_name_of(said, named)
    if "/" not in said:
        shared = {
            path: _folders_shared(path, class_name) for path in candidates
        }
        most = max(shared.values(), default=0)
        if most:
            # A tie matches no file, by the rules below either.
            return _only([path for path in shared if shared[path] == most])
    if said in candidates:
        return said
    return _only([path for path in candidates if path.endswith(f"/{said}")])


def _with_name_of(path, named):
    return named.get(path.rsplit("/", 1)[-1], set())


def _folders_shared(path, class_name):
    """Count the folders that end both path's folder and class_name."""
    folders = path.split("/")[:-1]
    parts = class_name.split("/")
    shared = 0
    for folder, part in zip(reversed(folders), reversed(parts)):
        if folder != part:
            break
        shared += 1
    return shared


def _only(paths):
    return paths[0] if len(paths) == 1 else None
