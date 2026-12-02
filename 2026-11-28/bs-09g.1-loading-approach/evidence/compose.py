#!/usr/bin/python3 -I
"""Compose one prompt. Usage: compose.py <spike-dir> <approach> <case> <materials-dir>"""
import sys
d, appr, case, mat = sys.argv[1:5]
r = lambda p: open(f"{d}/{p}").read().strip()
body = r(f"cases/{case}.md").replace("{{SPEC_GOAL}}", r("common/spec-goal.md"))
guide = r(f"prompts/{appr}.md").replace("{{MAT}}", mat)
if "{{FRONT}}" in guide:
    guide = guide.replace("{{FRONT}}", r("out/front.md"))
print(f"{r('prompts/base.md')}\n\n# Guidance\n\n{guide}\n\n# The feature\n\n{body}")
