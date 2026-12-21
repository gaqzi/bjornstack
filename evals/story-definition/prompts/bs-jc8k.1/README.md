# bs-jc8k.1: the bs-09g.3 comparison on the new testing text

Fixed before the first run (bs-b3m). The arm trees are built from the
commit "Give a web page its own black-box budget (bs-yqbr)", called the
base below, then the head of the feature branch
worktree-bs-jc8k-browser-test-layers. A rebase rewrites its sha, so it
is named by its subject and by the trees the guidance is made from, as
run: `strategies/` c670a68991e6e578a271ca0ca14f92ecade2c84e and
`tenets/` d7adacd24227403b28bbb60246e9e1ec5d695aff. They hold the
testing text of bs-x5gi.

## Arms

The four whole-session arms of bs-09g.3, three briefkasten sessions
each. Stage 1's single-choice screen is not re-run: it only picked
narrow-1 and narrow-2, and bs-b3m judges on whole sessions.

| Arm | SKILL.md | Index |
|---|---|---|
| front+tenets | `front-tenets/SKILL.md` | none |
| W | spikes `variations/w/` | the base's `guidance/index.md` |
| narrow-1 (v3) | spikes `variations/narrow-1/` | `narrow-1/index.md` |
| narrow-2 (v6) | spikes `variations/narrow-2/` | `narrow-2/index.md` |

The files here are the bs-09g.3 spike's, each with one line added for
`testing__web-ui`, the strategy that did not exist then, in the arm's
own wording. So every arm can load the same guidance text. W's index is
the shipped one, which is W's index kept up to date: it also carries the
two "Skip when" lines that changed since (parameterized-test-structure
and test-data-builders).

## Build

Each arm is the base with:

1. `plugin/skills/story-definition/guidance/`, `references/`, `evals/`
   and `DESIGN.md` removed;
2. the arm's SKILL.md and index added;
3. the guidance copies made by the spike's
   `2026-11-28/bs-09g/build/guidance.py` from the `strategies/` and
   `tenets/` trees above, run with the dev shell's `python3 -I`.

Each arm commit is frozen with `rex-run.sh --freeze` and run with
`rex-run.sh <name> --prompt <abs>/prompts/bs-09g.2/briefkasten.txt
--stand-in <abs>/prompts/bs-09g.2/standin.txt`.

## Labels and scoring

`keys/briefkasten.md`, `prompts/bs-09g.3/cases-x1-x3.md` and the spec
and stand-in in `prompts/bs-09g.2/` are unchanged since 11a31de, the
inputs commit of bs-09g.3. `rubric.md` has changed since only in a
slicing Check, which is not scored. `score-brief.md` is bs-09g.3's
scorer brief with the readings bs-09g.3 added after its runs written in
up front.

## Verdict rule

As bs-09g.3: an arm holds against front+tenets when its matches are at
least front+tenets' minus the larger spread, and no choice is wrong in
every run of the arm while right in every front+tenets run.
