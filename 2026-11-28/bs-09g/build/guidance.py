#!/usr/bin/python3 -I
"""Build the guidance copies the bs-09g variations read.

Usage: guidance.py <repo checkout> <guidance dir>

From <repo checkout>/strategies and /tenets it writes, under <guidance dir>:
  whole/<s>.md      a strategy down to its ---, every step carrying an id
  rationale/<s>.md  the text below ---
  tenets/<t>.md     the tenets named in steps.json, unchanged

The step ids and the split of utc-computation step 2 come from steps.json
and the file it names, next to this script. This is the part of the bs-09g.1
spike's extract.py that the variations use; on base 10b3e06 it gives the
same files as that spike's out/whole, out/rationale and out/tenets.
"""
import json
import os
import re
import sys

HERE = os.path.dirname(os.path.abspath(__file__))
SKIP_FILES = {"FORMAT.md", "FUTURES.md", "RELATIONSHIPS.md"}
STEP = re.compile(r"^(\d+)\. (?:\*\*([a-z0-9-]+)\.\*\* )?")


def parse(path):
    lines = open(path).read().split("\n")
    title = lines[0].lstrip("# ").strip()
    sep = lines.index("---") if "---" in lines else len(lines)
    head, rationale = lines[:sep], lines[sep + 1:]
    steps, cur = [], None
    for line in head:
        if line.startswith("OUTCOMES:"):
            break
        m = STEP.match(line)
        if m:
            cur = {"n": m.group(1), "id": m.group(2), "lines": [line]}
            steps.append(cur)
        elif cur is not None:
            cur["lines"].append(line)
    whole = "\n".join(head).rstrip() + "\n"
    return title, whole, "\n".join(rationale).strip() + "\n", steps


def inject(sid, body):
    """Give a step without a bold id its id, in place."""
    m = STEP.match(body)
    if m and not m.group(2):
        body = f"{m.group(1)}. **{sid}.** " + body[m.end():]
    return body if body.endswith("\n") else body + "\n"


def tail(whole):
    """The part of a strategy from OUTCOMES: down to its ---."""
    i = whole.find("\nOUTCOMES:")
    return whole[i + 1:] if i >= 0 else ""


def write(path, text):
    os.makedirs(os.path.dirname(path), exist_ok=True)
    with open(path, "w") as f:
        f.write(text if text.endswith("\n") else text + "\n")


def main(repo, out):
    data = json.load(open(os.path.join(HERE, "steps.json")))
    sdir = os.path.join(repo, "strategies")
    for fn in sorted(os.listdir(sdir)):
        if not fn.endswith(".md") or fn in SKIP_FILES:
            continue
        s = fn[:-3]
        title, whole, rationale, steps = parse(os.path.join(sdir, fn))
        step_ids = data["step_ids"].get(s, {})
        split = data["split"].get(s, {})
        write(f"{out}/rationale/{s}.md", f"# {title}: rationale\n\n{rationale}")
        entries = []
        for st in steps:
            if st["n"] in split:
                text = open(os.path.join(HERE, split[st["n"]])).read()
                for part in re.split(r"(?m)^## ", text)[1:]:
                    pid, body = part.split("\n", 1)
                    entries.append((pid.strip(), body))
                continue
            sid = st["id"] or step_ids.get(st["n"]) or f"step-{st['n']}"
            entries.append((sid, "\n".join(st["lines"]).rstrip() + "\n"))
        whole = "\n".join(whole.split("\n")[:2]) + "\n\n" + "".join(
            inject(sid, body) for sid, body in entries) + "\n" + tail(whole)
        write(f"{out}/whole/{s}.md", whole)
    for t in data["tenets"]:
        write(f"{out}/tenets/{t}.md", open(os.path.join(repo, "tenets", t + ".md")).read())


if __name__ == "__main__":
    main(sys.argv[1], sys.argv[2])
