#!/usr/bin/python3 -I
"""Score the spike runs by script. Usage: score.py <spike-dir>

Reads runs/<approach>/<case>/r<n>/{result.md,summary.json,reads.txt} and
labels.json. Writes scores.tsv (one row per run) and hand-queue.md (what an
agent must judge by hand: ground truth, conditional labels, compound cases).

Script-scored, per run:
  verdict  match | miss | either | hand | noblock  (single and cold cases)
  cites_ok every cited id exists in out/steps or as a tenet id
  expect   cited every expected settling step (yes/no/-)
  context  prompt bytes + bytes read
"""
import json, os, re, sys

d = sys.argv[1]
labels = json.load(open(f"{d}/labels.json"))
valid = set()
for s in os.listdir(f"{d}/out/steps"):
    for f in os.listdir(f"{d}/out/steps/{s}"):
        valid.add(f"{s}#{f[:-3]}")
for f in os.listdir(f"{d}/out/tenets"):
    t = f[:-3]
    valid.add(t)  # a tenet cited whole, for a part with no id
    for m in re.finditer(r"\*\*([a-z0-9-]+)\.\*\*", open(f"{d}/out/tenets/{f}").read()):
        valid.add(f"{t}#{m.group(1)}")

BLOCK = re.compile(r"CHOICE\s*(\S+?):\s*(.*?)\n\s*VERDICT:\s*(\w+).*?\n\s*DECISION:\s*(.*?)\n\s*CITES:\s*(.*?)\n\s*WHY:\s*(.*?)(?=\n\s*CHOICE|\n```|\Z)", re.S)


def parse(text):
    return [{"n": m[0], "choice": m[1].strip(), "verdict": m[2].upper(), "decision": m[3].strip(),
             "cites": norm(m[4]), "why": m[5].strip()} for m in BLOCK.findall(text)]


def norm(c):
    if c.strip().lower() in ("none", "-", ""):
        return []
    out = []
    for x in re.split(r"[,;]\s*", c):
        x = re.sub(r"\s*\(.*?\)\s*$", "", x.strip().strip("`")).replace("strategies/", "").replace("tenets/", "").replace(".md", "")
        if x:
            out.append(x)
    return out


rows, queue = [], []
for appr in sorted(os.listdir(f"{d}/runs")):
    for case in sorted(os.listdir(f"{d}/runs/{appr}")):
        for r in sorted(os.listdir(f"{d}/runs/{appr}/{case}")):
            rd = f"{d}/runs/{appr}/{case}/{r}"
            if not os.path.isfile(f"{rd}/summary.json"):
                continue
            s = json.load(open(f"{rd}/summary.json"))
            blocks = parse(open(f"{rd}/result.md").read())
            lab = labels[case]
            cites = [c for b in blocks for c in b["cites"]]
            bad = [c for c in cites if c not in valid]
            reads = [l.split("\t", 1)[1].strip() for l in open(f"{rd}/reads.txt") if "\t" in l]
            if not blocks:
                verdict = "noblock"
            elif lab["label"] == "compound":
                verdict = "hand"
            elif lab["label"] == "hand":
                verdict = "hand"
            elif lab["label"] == "either":
                verdict = "either"
            else:
                verdict = "match" if blocks[0]["verdict"] == lab["label"].upper() else "miss"
            exp = lab.get("expect") or []
            expect = "-" if not exp else ("yes" if all(e in cites for e in exp) else "no")
            notes = []
            if lab.get("must_not_cite") and cites:
                notes.append("cites a rule where none settles it")
            for m in lab.get("must_read", []):
                if m not in reads:
                    notes.append(f"did not read {m}")
            if len(blocks) > 1 and lab["label"] != "compound":
                notes.append(f"{len(blocks)} blocks")
            ctx = (s.get("prompt_bytes") or 0) + (s.get("bytes_read") or 0)
            rows.append([appr, case, r, verdict, "yes" if not bad else "no:" + "|".join(bad), expect,
                         str(len(blocks)), str(ctx), str(s.get("files_read")), f"{s.get('cost_usd') or 0:.4f}",
                         str(s.get("duration_s")), "; ".join(notes)])
            queue.append(f"## {appr} {case} {r}\n\nLabel: {lab['label']}" + (f" ({lab['hand']})" if lab.get("hand") else "")
                         + f"\nScript: verdict {verdict}, cites {'ok' if not bad else 'bad ' + ','.join(bad)}, expected cites {expect}"
                         + (f", {'; '.join(notes)}" if notes else "") + "\n\n"
                         + "\n".join(f"- {b['n']}. {b['verdict']}: {b['choice']} -- {b['decision']} [cites: {', '.join(b['cites']) or 'none'}]" for b in blocks)
                         + "\n\nJudge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.\n")
head = ["approach", "case", "run", "verdict", "cites_ok", "expect", "blocks", "context_bytes", "files_read", "cost_usd", "duration_s", "notes"]
with open(f"{d}/scores.tsv", "w") as f:
    f.write("\t".join(head) + "\n" + "".join("\t".join(r) + "\n" for r in rows))
with open(f"{d}/hand-queue.md", "w") as f:
    f.write("# Hand-score queue\n\n" + "\n".join(queue))
print("\t".join(head))
for r in rows:
    print("\t".join(r))
