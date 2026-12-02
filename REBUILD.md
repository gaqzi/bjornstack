# Spikes

This branch keeps every spike's arms and evidence. It has no history in
common with main.

- Each spike lives under the date it was first envisioned:
  `<date>/<bead id>-<what was tested>/`.
- `<date>/README.md` indexes that date's spikes: the question, the
  bead, the model, the verdict and the decision each one fed.
- A spike folder holds `arms/<arm>/` (what each variant changed) and
  `evidence/` (runner, prompts, scores, packets).
- Decisions cite an arm by its path here, for example
  `spikes:2026-12-01/bs-09g.3-index-wording/arms/w/`, not by the commit
  it was first built on.

## Rule

Everything here is kept forever. Nothing is rewritten or removed; new
spikes and corrections are only appended.

## What an arm folder holds

- `base`: the full id of the main commit the arm was built on.
- `replaces`: the repo directories the arm replaces, one per line.
- Everything else: the arm's full copy of those directories, at their
  repo paths.

## Rebuild an arm

    arm=<absolute path to a spikes checkout>/<date>/<spike>/arms/<arm>
    git worktree add --detach ../arm-rebuild "$(cat $arm/base)"
    cd ../arm-rebuild
    while read p; do git rm -rq "$p"; done < "$arm/replaces"
    (cd "$arm" && tar -c --exclude=./base --exclude=./replaces .) | tar -x
    git add -A
    git commit -m "Rebuild arm <arm> of <spike>"
    evals/story-definition/harness/rex-run.sh --freeze "$(git rev-parse HEAD)"

The rebuilt tree is the arm's original tree: each arm here was checked
that way (`git rev-parse HEAD^{tree}` against the arm's branch) before
its branch was deleted.
