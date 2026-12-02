#!/usr/bin/python3 -I
"""Add hand scores for r1-r3 to scores.tsv and print per-pass totals.
Usage: combine.py <spike-dir>. Scores live in hand/r1.json, r2.json, r3.json:
{approach: {case: "codes"}}, one code per expected item: m match, x ask
missed, w wrong call (incl. answered-for-you), n asked needlessly, - not listed."""
import json, sys
d = sys.argv[1]
apprs = ["floor", "front", "W", "A", "triage"]
per = {}
for r in ("r1", "r2", "r3"):
    try:
        s = json.load(open(f"{d}/hand/{r}.json"))
    except FileNotFoundError:
        continue
    for a, cs in s.items():
        for c, v in cs.items():
            per[(a, c, r)] = v
raw = open(f"{d}/scores.tsv").read().splitlines()
rows = []
for l in raw:  # join rows a stray newline in a cites field split
    if rows and len(rows[-1].split("\t")) < 12:
        rows[-1] += " " + l
    else:
        rows.append(l)
head = rows[0].split("\t")[:12] + ["hand_match", "hand_ask_missed", "hand_wrong", "hand_asked_needlessly", "hand_items"]
out = ["\t".join(head)]
tot = {}
for r in rows[1:]:
    f = r.split("\t")[:12]
    s = per.get((f[0], f[1], f[2]))
    if s is None:
        out.append("\t".join(f + ["?"] * 5)); continue
    c = [s.count("m"), s.count("x"), s.count("w"), s.count("n"), len(s)]
    t = tot.setdefault((f[0], f[2]), [0] * 5 + [0.0, 0, 0])
    for i in range(5):
        t[i] += c[i]
    t[5] += float(f[9]); t[6] += int(f[7]); t[7] += 1
    out.append("\t".join(f + [str(x) for x in c]))
open(f"{d}/scores.tsv", "w").write("\n".join(out) + "\n")
for a in apprs:
    for r in ("r1", "r2", "r3"):
        t = tot.get((a, r))
        if t:
            print(f"{a}\t{r}\tmatch {t[0]}/{t[4]}\tmissed {t[1]}\twrong {t[2]}\tneedless {t[3]}\tctx {t[6]/t[7]/1000:.0f}KB\tcost ${t[5]:.2f}\truns {t[7]}")
