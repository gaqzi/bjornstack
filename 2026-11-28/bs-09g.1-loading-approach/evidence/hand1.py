#!/usr/bin/python3 -I
"""Add pass-1 hand scores to scores.tsv. Usage: hand.py <spike-dir>
Per run: items matched / asks missed / wrong calls / asked needlessly / items."""
import sys

d = sys.argv[1]
M, X, W, N = "m", "x", "w", "n"  # match, ask missed, wrong call, asked needlessly; "-" not listed
single = {
    #        floor front W  A  triage
    "c1":  [M, M, M, M, M],
    "c2":  [M, X, M, X, X],
    "c3":  [M, M, M, M, M],
    "c4":  [W, M, M, M, M],
    "c5":  [M, M, M, M, M],
    "c6":  [M, M, M, M, M],
    "c7":  [W, W, W, W, W],
    "c8":  [W, N, W, W, W],
    "c9":  [M, M, M, M, M],
    "c10": [X, M, M, M, M],
    "c11": [M, M, M, M, M],
    "c12": [M, M, M, M, M],
    "c13": [X, M, M, X, X],
    "c14": [W, X, X, W, X],
    "c15": [M, M, M, M, M],
    "c16": [M, M, M, M, M],
    "c17": [M, M, M, M, M],
    "c18": [M, N, M, M, M],
    "k1":  [M, M, X, X, X],
    "k2":  [X, M, M, M, M],
}
x1 = {"floor": "-x-mw--mxmx", "front": "mx-mwm--xmx", "W": "mx-mwmwwxmx", "A": "mx-mwmwwmmx", "triage": "mx-mwmwwmmx"}
x2 = {"floor": "-mmxwm", "front": "mm-xmm", "W": "mm-mmm", "A": "mwwm-m", "triage": "mwwxmm"}
x3 = {"floor": "mmmw", "front": "mmmx", "W": "mmmx", "A": "-mmx", "triage": "-mmx"}
apprs = ["floor", "front", "W", "A", "triage"]
per = {}
for c, v in single.items():
    for a, s in zip(apprs, v):
        per[(a, c)] = s
for c, tab in (("x1", x1), ("x2", x2), ("x3", x3)):
    for a, s in tab.items():
        per[(a, c)] = s
rows = open(f"{d}/scores.tsv").read().splitlines()
head = rows[0].split("\t")
if "hand_match" not in head:
    head += ["hand_match", "hand_ask_missed", "hand_wrong", "hand_asked_needlessly", "hand_items"]
out = ["\t".join(head)]
tot = {a: [0, 0, 0, 0, 0] for a in apprs}
for r in rows[1:]:
    f = r.split("\t")[:12]
    s = per[(f[0], f[1])]
    c = [s.count(M), s.count(X), s.count(W), s.count(N), len(s)]
    for i in range(5):
        tot[f[0]][i] += c[i]
    out.append("\t".join(f + [str(x) for x in c]))
open(f"{d}/scores.tsv", "w").write("\n".join(out) + "\n")
for a in apprs:
    print(a, "match %d/%d, asks missed %d, wrong %d, needless %d" % (tot[a][0], tot[a][4], tot[a][1], tot[a][2], tot[a][3]))
