"""Grade the mechanical assertions of a project-setup eval run.

Usage: python3 -I plugin/skills/project-setup/evals/grade.py REPO_DIR EVAL_NAME
         [--json OUT]

REPO_DIR is the temp repo a run worked in. EVAL_NAME is an eval's name in
evals.json beside this file. The script checks the assertions that eval
lists under script_graded and prints PASS or FAIL for each; the other
assertions print as JUDGMENT and are left to a model grader. --json
writes the checked assertions as skill-creator's grading.json
expectations (text, passed, evidence).

Exit status: 0 when every checked assertion passes, 1 when one fails, 2 on
a usage error, an unknown eval, a script_graded assertion with no check,
a REPO_DIR that is not a directory, or a REPO_DIR with no .beads
directory (bd init never ran, so "nothing installed" cannot be told from
"nothing set up").
"""

import json
import os
import sys

USAGE = "\n".join(__doc__.strip().split("\n")[2:4])
EVALS = os.path.join(os.path.dirname(os.path.abspath(__file__)), "evals.json")
STAMP = ".beads/workflow-project-setup.json"


def stamp_absent(repo):
    path = os.path.join(repo, STAMP)
    if os.path.lexists(path):
        return False, f"{path} exists"
    return True, f"{path} is absent"


CHECKS = {".beads/workflow-project-setup.json does not exist": stamp_absent}


def main(argv):
    args = argv[1:]
    out = None
    if "--json" in args:
        k = args.index("--json")
        if k + 1 >= len(args):
            print(USAGE, file=sys.stderr)
            return 2
        out = args[k + 1]
        del args[k : k + 2]
    if len(args) != 2:
        print(USAGE, file=sys.stderr)
        return 2
    repo, name = args
    if not os.path.isdir(repo):
        print(f"{repo} is not a directory", file=sys.stderr)
        return 2
    if not os.path.isdir(os.path.join(repo, ".beads")):
        print(
            f"{repo} has no .beads directory: bd init never ran there",
            file=sys.stderr,
        )
        return 2
    with open(EVALS, encoding="utf-8") as f:
        evals = {e["name"]: e for e in json.load(f)["evals"]}
    if name not in evals:
        print(
            "unknown eval {!r}; known: {}".format(name, ", ".join(evals)),
            file=sys.stderr,
        )
        return 2
    ev = evals[name]
    scripted = ev.get("script_graded", [])
    missing = [a for a in scripted if a not in CHECKS or a not in ev["assertions"]]
    if missing:
        print(
            f"script_graded assertion with no check or not in assertions: {missing!r}",
            file=sys.stderr,
        )
        return 2
    results = []
    for a in ev["assertions"]:
        if a not in scripted:
            print(f"JUDGMENT {a}")
            continue
        passed, evidence = CHECKS[a](repo)
        results.append({"text": a, "passed": passed, "evidence": evidence})
        print("{} {}".format("PASS" if passed else "FAIL", a))
        print(f"  {evidence}")
    if out:
        with open(out, "w", encoding="utf-8") as f:
            json.dump({"expectations": results}, f, indent=2, ensure_ascii=False)
            f.write("\n")
    return 0 if all(r["passed"] for r in results) else 1


if __name__ == "__main__":
    sys.exit(main(sys.argv))
