#!/usr/bin/python3 -I
"""Print compact single/cold-case results. Usage: compact.py <spike-dir> <run> <case...>"""
import sys, os, re
d, run, cases = sys.argv[1], sys.argv[2], sys.argv[3:]
BLOCK = re.compile(r"CHOICE\s*(\S+?):\s*(.*?)\n\s*VERDICT:\s*(\w+).*?\n\s*DECISION:\s*(.*?)\n\s*CITES:\s*(.*?)\n\s*WHY:\s*(.*?)(?=\n\s*CHOICE|\n```|\Z)", re.S)
for c in cases:
    print(f"### {c} {run}")
    for a in ["floor", "front", "W", "A", "triage"]:
        p = f"{d}/runs/{a}/{c}/{run}/result.md"
        if not os.path.exists(p):
            print(f"{a}: MISSING"); continue
        bl = BLOCK.findall(open(p).read())
        if not bl:
            print(f"{a}: NOBLOCK"); continue
        for b in bl:
            dec = re.sub(r"\s+", " ", b[3])[:600]
            cit = re.sub(r"\s+", " ", b[4])[:120]; print(f"{a}: {b[2]} | {dec} [cites {cit}]")
    print()
