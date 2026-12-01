#!/usr/bin/env python3
"""Screen index wordings on single choices (bs-09g.3, stage 1).

Each call shows the model one index variant and one labelled choice,
and asks which guidance files it would read before deciding that
choice. No file is readable; the answer is a list of paths.

  screen.py variants <W index.md> <out dir>
      write v1.md .. v6.md, the six index variants
  screen.py run <variants dir> <choices.json> <out dir> [repeats] [workers]
      one claude -p call per variant, choice and repeat; a call whose
      answer file exists is skipped
  screen.py score <variants dir> <guidance dir> <choices.json> <out dir>
      misses, extras and bytes per variant, as a markdown table

Bytes are the variant's index plus every file it picked that exists in
the guidance dir. A miss is a needed group (any one of its files
satisfies it) with no file picked. An extra is a picked file in no
needed group.
"""
import concurrent.futures
import json
import os
import re
import subprocess
import sys
import tempfile

MODEL = "claude-opus-5-5"

HEADER = (
    "# Strategy index\n\n"
    "A strategy's file is whole/<strategy>.md; its rationale is "
    "rationale/<strategy>.md; the tenets are in tenets/.\n"
)

FOOTER = (
    "\n# Tenets\n\n"
    "- tenets/design-for-replay.md: Design for Replay\n"
    "- tenets/compute-or-coordinate.md: Compute or Coordinate\n"
)

# What each strategy is, one sentence (variant 2).
PURPOSE = {
    "boundary-communication": "Gives each piece of shared data one owning part, which the other parts reach only through its public interface.",
    "compliance-test-suites": "One shared test suite that every implementation of a boundary interface must pass.",
    "domain-first-packaging": "Splits code into packages by the business domain each owns, each named by a noun for that domain.",
    "earned-abstraction": "Adds an abstraction or dependency only after searching for existing solutions and once its consumers have earned it.",
    "failure-identity": "Gives a failure an identity a caller can compare only when some caller handles it differently from other failures.",
    "flag-your-changes": "Puts unfinished or risky behaviour behind a flag, preferring designs that grow the system instead.",
    "grow-dont-break": "Changes a public contract only by adding to it, never by removing or changing what consumers rely on.",
    "intentionally-public": "Keeps code unexported until a consumer outside the package needs it.",
    "isolated-test-execution": "Scopes each test's data under its own identity so tests that share infrastructure do not interfere.",
    "parameterized-test-structure": "Turns three or more cases of the same operation into one table-driven test.",
    "public-api-surface-testing": "Tests a package from outside, only through its exported symbols.",
    "recorded-old-forms": "Records in one conventions file each old form the code keeps on purpose while a better one exists.",
    "say-it-once": "Removes comments and docs that repeat what the code or a name already says.",
    "scrub-on-entry": "Validates the outside fields the code acts on where they enter the service.",
    "test-data-builders": "Builds test objects from per-type builders with realistic defaults, overriding only what a test is about.",
    "testing": "Picks the test layers a feature needs and what each verifies, starting from a walking skeleton.",
    "testing__black-box-integration": "Tests the whole service from outside through its public interface, with outside systems stood in for.",
    "testing__contract": "Checks the agreement with another party's API, as consumer or as provider.",
    "testing__outside-in-loop": "Builds a feature test-first, from a failing integration test inward.",
    "testing__unit": "Classifies code as computation or coordination and tests each its own way.",
    "thin-vertical-slice": "Cuts a feature into thin slices that each cross every layer and show something usable, with a slice 0 only for new infrastructure.",
    "tidy-or-change": "Keeps structural changes and behaviour changes in separate changesets.",
    "time-in-tests": "Decides how tests get the times that a time-dependent decision needs.",
    "utc-computation": "Computes dates and times of day in UTC unless one person's or one place's clock matters.",
    "whole-object-assertion": "Asserts on the whole expected object, not on selected fields.",
}

# Applies-when for the strategies whose W line is a skip-when (variants 3, 5, 6).
APPLIES = {
    "compliance-test-suites": "An interface at a boundary has two or more implementations, or a stateful test double, that must behave the same.",
    "earned-abstraction": "The design adds an abstraction, shared helper, library or dependency that more than one consumer would use.",
    "failure-identity": "The design decides how a failure reaches callers, and some caller handles one failure differently from others.",
    "flag-your-changes": "A change reaches users before it is finished, or must be released gradually or switched off.",
    "grow-dont-break": "A change alters a contract a consumer already depends on: an API, a file format, a stored schema or an interface.",
    "intentionally-public": "The design decides what a package exports.",
    "isolated-test-execution": "Tests share real infrastructure, such as a database, cache, queue or directory, and must not see each other's data.",
    "parameterized-test-structure": "Three or more test cases exercise the same operation with different inputs.",
    "public-api-surface-testing": "Tests are placed relative to a package: through its exported symbols or inside it.",
    "recorded-old-forms": "The code keeps an old form on purpose while a better form exists elsewhere in the codebase.",
    "say-it-once": "Comments or documentation are written next to code whose names may already say the same.",
    "scrub-on-entry": "Data from outside the service, such as a request, an API response or a file, enters it and the code acts on its fields.",
    "test-data-builders": "Tests build domain objects with many fields, in more than one test file.",
    "testing__contract": "The service depends on, or provides, an API owned by another team or party.",
    "testing__outside-in-loop": "New feature behaviour is built test-first.",
    "testing__unit": "Code computes on data or calls collaborators, and its unit tests are planned.",
    "tidy-or-change": "A behaviour change needs structural preparation or cleanup around it.",
    "whole-object-assertion": "A test checks the result of an operation that returns or changes a structured object.",
}

# Not-when for the strategies whose W line is an applies-when (variant 5).
NOT_WHEN = {
    "boundary-communication": "Only one part ever reads and writes the data.",
    "domain-first-packaging": "The change stays inside one existing package and adds no package, type or export.",
    "testing": "The layers are already chosen and one more test is added to one of them.",
    "testing__black-box-integration": "The test calls a function or package directly.",
    "thin-vertical-slice": "The change is structural, with no behaviour anyone can see.",
    "time-in-tests": "Nothing tested depends on the current time or the age of data.",
    "utc-computation": "No time is turned into a date or a time of day, kept from elsewhere, shown, or measured.",
}

PHASES = [
    ("Splitting and naming the code", ["domain-first-packaging", "intentionally-public", "earned-abstraction", "say-it-once", "recorded-old-forms"]),
    ("Data, outside systems and time", ["boundary-communication", "scrub-on-entry", "failure-identity", "grow-dont-break", "utc-computation"]),
    ("Cutting the work", ["thin-vertical-slice", "flag-your-changes", "tidy-or-change"]),
    ("Testing", ["testing", "testing__black-box-integration", "testing__unit", "testing__contract", "testing__outside-in-loop", "time-in-tests", "isolated-test-execution", "compliance-test-suites", "test-data-builders", "parameterized-test-structure", "public-api-surface-testing", "whole-object-assertion"]),
]


def parse_w(path):
    """Read W's index: {strategy: (title, tenet, kind, text)} in file order."""
    out = {}
    blocks = open(path).read().split("\n## ")[1:]
    for b in blocks:
        lines = b.split("\n")
        name = lines[0].strip()
        if name == "Tenets" or name.startswith("#"):
            continue
        title, tenet = lines[1].split(". TENET: ")
        kind, text = lines[2].split(": ", 1)
        out[name] = (title, tenet, kind, text)
    return out


def applies(w, s):
    title, tenet, kind, text = w[s]
    return text if kind == "Applies when" else APPLIES[s]


def not_when(w, s):
    title, tenet, kind, text = w[s]
    return NOT_WHEN[s] if kind == "Applies when" else text


def variants(w_index, outdir):
    w = parse_w(w_index)
    names = list(w)
    assert set(names) == set(PURPOSE), "strategy list differs from W's index"
    v = {}
    v[1] = HEADER + "\n" + "".join(f"- {s}: {w[s][0]}\n" for s in names) + FOOTER
    v[2] = HEADER + "".join(f"\n## {s}\n{w[s][0]}. {PURPOSE[s]}\n" for s in names) + FOOTER
    v[3] = HEADER + "".join(f"\n## {s}\n{w[s][0]}. Applies when: {applies(w, s)}\n" for s in names) + FOOTER
    v[4] = open(w_index).read()
    v[5] = HEADER + "".join(
        f"\n## {s}\n{w[s][0]}. Applies when: {applies(w, s)}\nNot when: {not_when(w, s)}\n" for s in names) + FOOTER
    body = ""
    seen = []
    for phase, ss in PHASES:
        body += f"\n# {phase}\n"
        for s in ss:
            body += f"\n## {s}\n{w[s][0]}. Applies when: {applies(w, s)}\n"
            seen.append(s)
    assert sorted(seen) == sorted(names), "phases do not cover every strategy once"
    v[6] = HEADER + body + FOOTER
    os.makedirs(outdir, exist_ok=True)
    for i, text in v.items():
        with open(os.path.join(outdir, f"v{i}.md"), "w") as f:
            f.write(text)


PROMPT = """You are about to decide one design choice for a project. Below is the
index of the project's engineering guidance. You cannot open any file
now. Name each file you would read whole before deciding this choice,
and only those: a strategy as whole/<strategy>.md, a rationale as
rationale/<strategy>.md, a tenet as tenets/<tenet>.md. Name none if
nothing applies.

End your answer with one line of JSON and nothing after it:
{{"read": ["whole/....md", ...]}}

## The project

{project}

## The choice

{choice}

## The index

{index}"""


def token():
    user = os.environ.get("USER") or os.getlogin()
    return subprocess.run(
        ["security", "find-generic-password", "-a", user, "-s", "bjornstack-evals", "-w"],
        check=True, capture_output=True, text=True).stdout.strip()


def call(prompt, out, tok):
    env = {k: v for k, v in os.environ.items() if k != "ANTHROPIC_API_KEY"}
    env["CLAUDE_CODE_OAUTH_TOKEN"] = tok
    work = tempfile.mkdtemp(prefix="bs09g3-screen.")
    r = subprocess.run(
        ["claude", "-p", "--model", MODEL, "--restricted", "--strict-mcp-config",
         "--no-session-persistence", "--tools", "", "--output-format", "json"],
        input=prompt, capture_output=True, text=True, cwd=work, env=env, timeout=600)
    os.rmdir(work)
    if r.returncode != 0:
        raise RuntimeError(f"{out}: claude exit {r.returncode}: {r.stderr[-500:]}")
    tmp = out + ".tmp"
    with open(tmp, "w") as f:
        f.write(r.stdout)
    os.rename(tmp, out)
    return out


def run(vdir, choices_path, outdir, repeats=3, workers=6):
    ch = json.load(open(choices_path))
    tok = token()
    jobs = []
    for i in range(1, 7):
        index = open(os.path.join(vdir, f"v{i}.md")).read()
        for c in ch["choices"]:
            prompt = PROMPT.format(project=ch["project"], choice=c["text"], index=index)
            for n in range(1, repeats + 1):
                d = os.path.join(outdir, f"v{i}", c["id"])
                os.makedirs(d, exist_ok=True)
                out = os.path.join(d, f"r{n}.json")
                if not os.path.exists(out):
                    jobs.append((prompt, out))
    print(f"{len(jobs)} calls to make", file=sys.stderr)
    with concurrent.futures.ThreadPoolExecutor(workers) as ex:
        futs = [ex.submit(call, p, o, tok) for p, o in jobs]
        for f in concurrent.futures.as_completed(futs):
            try:
                print(f.result(), file=sys.stderr)
            except Exception as e:  # report and go on; a rerun fills the gap
                print(f"FAILED {e}", file=sys.stderr)


def picked(result_text):
    m = re.findall(r'\{\s*"read"\s*:\s*\[.*?\]\s*\}', result_text, re.S)
    if not m:
        return None
    return [p.strip().lstrip("./") for p in json.loads(m[-1])["read"]]


def score(vdir, gdir, choices_path, outdir):
    ch = json.load(open(choices_path))
    rows = []
    for i in range(1, 7):
        ibytes = os.path.getsize(os.path.join(vdir, f"v{i}.md"))
        per_rep = {}
        cost = 0.0
        bad = 0
        for c in ch["choices"]:
            need = c["needs"]
            for f in sorted(os.listdir(os.path.join(outdir, f"v{i}", c["id"]))):
                if not f.endswith(".json"):
                    continue
                res = json.load(open(os.path.join(outdir, f"v{i}", c["id"], f)))
                cost += res.get("total_cost_usd", 0.0)
                p = picked(res.get("result", ""))
                if p is None:
                    bad += 1
                    p = []
                p = sorted(set(p))
                miss = sum(1 for g in need if not set(g) & set(p))
                extra = sum(1 for x in p if not any(x in g for g in need))
                b = ibytes + sum(os.path.getsize(os.path.join(gdir, x)) for x in p
                                 if os.path.isfile(os.path.join(gdir, x)))
                r = per_rep.setdefault(f, [0, 0, 0])
                r[0] += miss; r[1] += extra; r[2] += b
        reps = list(per_rep.values())
        k = len(reps)
        rows.append((i, sum(r[0] for r in reps) / k, max(r[0] for r in reps) - min(r[0] for r in reps),
                     sum(r[1] for r in reps) / k, sum(r[2] for r in reps) / k, ibytes, k, bad, cost))
    print("| Variant | Misses (of %d) | Miss spread | Extras | Bytes | Index bytes | Repeats | Unparsed | Cost |"
          % sum(len(c["needs"]) for c in ch["choices"]))
    print("|---|---|---|---|---|---|---|---|---|")
    for r in rows:
        print(f"| v{r[0]} | {r[1]:.1f} | {r[2]} | {r[3]:.1f} | {r[4]:,.0f} | {r[5]:,} | {r[6]} | {r[7]} | ${r[8]:.2f} |")


def detail(outdir, choices_path, variant):
    """Per choice: the files each repeat picked."""
    ch = json.load(open(choices_path))
    for c in ch["choices"]:
        d = os.path.join(outdir, f"v{variant}", c["id"])
        picks = []
        for f in sorted(os.listdir(d)):
            if f.endswith(".json"):
                picks.append(picked(json.load(open(os.path.join(d, f))).get("result", "")))
        print(c["id"], "needs", c["needs"], "picked", picks)


if __name__ == "__main__":
    cmd, args = sys.argv[1], sys.argv[2:]
    if cmd == "variants":
        variants(*args)
    elif cmd == "run":
        run(args[0], args[1], args[2], *(int(a) for a in args[3:]))
    elif cmd == "score":
        score(*args)
    elif cmd == "detail":
        detail(*args)
    else:
        sys.exit(f"unknown command {cmd}")
