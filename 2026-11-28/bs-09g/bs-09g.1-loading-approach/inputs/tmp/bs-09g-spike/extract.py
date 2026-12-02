#!/usr/bin/python3 -I
"""Throwaway step extractor for spike bs-09g.1. Usage: extract.py <repo> <out-dir>

Writes, from <repo>/strategies and the tenets named in format/format.json:
  whole/<s>.md       a strategy down to its --- (approach W, front-loaded)
  steps/<s>/<id>.md  one file per step (approaches A and triage)
  rationale/<s>.md   the text below ---, read on request
  tenets/<t>.md      the tenets, read on request
  index.md           approach A's index; triage.md, the triage questions
  front.md           every strategy whole, one after another
"""
import json, os, re, sys

HERE = os.path.dirname(os.path.abspath(__file__))
SKIP_FILES = {"FORMAT.md", "FUTURES.md", "RELATIONSHIPS.md"}
STEP = re.compile(r"^(\d+)\. (?:\*\*([a-z0-9-]+)\.\*\* )?")


def parse(path):
    lines = open(path).read().split("\n")
    title = lines[0].lstrip("# ").strip()
    tenet = lines[1].strip()
    sep = lines.index("---") if "---" in lines else len(lines)
    head, rationale = lines[:sep], lines[sep + 1:]
    steps, cur, end = [], None, None
    for i, l in enumerate(head):
        if l.startswith("OUTCOMES:"):
            end = i
            break
        m = STEP.match(l)
        if m:
            cur = {"n": m.group(1), "id": m.group(2), "lines": [l]}
            steps.append(cur)
        elif cur is not None:
            cur["lines"].append(l)
    skip = ""
    for i, l in enumerate(head):
        if l.startswith("SKIP WHEN:"):
            j = i
            buf = [l[len("SKIP WHEN:"):].strip()]
            while j + 1 < len(head) and head[j + 1].strip():
                j += 1
                buf.append(head[j].strip())
            skip = " ".join(buf)
    return title, tenet, "\n".join(head).rstrip() + "\n", "\n".join(rationale).strip() + "\n", steps, skip


def first_sentence(text):
    t = " ".join(text.split())
    t = STEP.sub("", t)
    t = re.sub(r"^\d+[ab]?\. \*\*[a-z0-9-]+\.\*\* ", "", t)
    m = re.match(r"(.+?[.:])(\s|$)", t)
    return (m.group(1) if m else t)[:200]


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
    fmt = json.load(open(os.path.join(HERE, "format", "format.json")))
    idx, tri, front = ["# Strategy index", "",
                       "Each strategy: when it applies, then its steps by id. A step's file is steps/<strategy>/<id>.md.",
                       "The rationale of a strategy is rationale/<strategy>.md; the tenets are in tenets/.", ""], \
        ["# Triage", "", "Answer each question yes or no for the decision in front of you. For each yes, read the files it lists.", ""], \
        ["# All strategies", ""]
    tri_b = {}
    for b, qs in fmt.get("tenet_questions", {}).items():
        tri_b.setdefault(b, []).extend(f"- {q} Yes: {p}" for q, p in qs)
    sdir = os.path.join(repo, "strategies")
    for fn in sorted(os.listdir(sdir)):
        if not fn.endswith(".md") or fn in SKIP_FILES:
            continue
        s = fn[:-3]
        title, tenet, whole, rat, steps, skip = parse(os.path.join(sdir, fn))
        f = fmt["strategies"].get(s, {})
        write(f"{out}/rationale/{s}.md", f"# {title}: rationale\n\n{rat}")
        entries = []
        for st in steps:
            if st["n"] in f.get("split", {}):
                text = open(os.path.join(HERE, f["split"][st["n"]])).read()
                for part in re.split(r"(?m)^## ", text)[1:]:
                    pid, body = part.split("\n", 1)
                    entries.append((pid.strip(), body))
                continue
            sid = st["id"] or f.get("step_ids", {}).get(st["n"]) or f"step-{st['n']}"
            entries.append((sid, "\n".join(st["lines"]).rstrip() + "\n"))
        # whole/ and front.md carry the same ids as steps/, so every approach cites alike.
        whole = "\n".join(whole.split("\n")[:2]) + "\n\n" + "".join(
            inject(sid, body) for sid, body in entries) + "\n" + tail(whole)
        write(f"{out}/whole/{s}.md", whole)
        front += [f"<!-- strategy file name: {s} -->", whole, ""]
        ids = set()
        for sid, body in entries:
            assert sid not in ids, (s, sid)
            ids.add(sid)
            write(f"{out}/steps/{s}/{sid}.md", f"# {title}, step {sid}\n{tenet}\n\n{body}")
        applies = f.get("applies_when") or (f"Skip when: {skip}" if skip else "")
        idx += [f"## {s}", f"{title}. {tenet}", f"Applies when: {applies}" if f.get("applies_when") else applies]
        idx += [f"- {sid}: {first_sentence(body)}" for sid, body in entries] + [""]
        bucket = next(b for b, ss in fmt["buckets"].items() if s in ss)
        if f.get("triggers"):
            for q, sids in f["triggers"]:
                for sid in sids:
                    assert sid in ids, (s, sid)
                tri_b.setdefault(bucket, []).append(f"- {q} Yes: " + ", ".join(f"steps/{s}/{x}.md" for x in sids))
        else:
            tri_b.setdefault(bucket, []).append(f"- Does {title} apply here? ({'Skip when: ' + skip if skip else ''}) Yes: steps/{s}/ (all files)")
    for b in list(fmt["buckets"]) + [b for b in tri_b if b not in fmt["buckets"]]:
        if b in tri_b:
            tri += [f"## {b}", ""] + tri_b[b] + [""]
    tlist = []
    for t in fmt["tenets"]:
        txt = open(os.path.join(repo, "tenets", t + ".md")).read()
        write(f"{out}/tenets/{t}.md", txt)
        tlist.append(f"- tenets/{t}.md: {txt.splitlines()[0].lstrip('# ')}")
    idx += ["# Tenets", ""] + tlist
    tri += ["", "Tenets, for choosing between strategies:"] + tlist
    write(f"{out}/index.md", "\n".join(idx))
    w = [l for l in idx if not l.startswith("- ") or l.startswith("- tenets/")]
    w[2:4] = ["Each strategy: when it applies. A strategy's file is whole/<strategy>.md; its rationale is rationale/<strategy>.md; the tenets are in tenets/."]
    write(f"{out}/index-w.md", "\n".join(w))
    write(f"{out}/triage.md", "\n".join(tri))
    write(f"{out}/front.md", "\n".join(front))


if __name__ == "__main__":
    main(sys.argv[1], sys.argv[2])
