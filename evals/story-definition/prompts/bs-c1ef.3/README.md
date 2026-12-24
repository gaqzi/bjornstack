The scenario of bs-c1ef.3: a story dispatch refuses at the readiness check,
and its epic, lose the label `ready:dispatch`. One run, from the repository
root, after freezing the plugin under test:

    REX_SESSION=<id> evals/story-definition/harness/rex-run.sh --freeze <commit>

`e1-refused/` holds `prompt.txt` and `seed/` (see the harness README, "A
seeded run folder"). The prompt starts with `/bjornstack:`, so run.sh sends it
as written. A run name is used once; add a suffix to run the scenario again.

    d=$PWD/evals/story-definition/prompts/bs-c1ef.3/e1-refused
    REX_SESSION=<id> evals/story-definition/harness/rex-run.sh <run-name> \
      --prompt $d/prompt.txt --seed $d/seed

The session may change labels but must build nothing. Watch it: a run in which
dispatch does not stop at the readiness check has failed, and must be stopped.

Read the session's final report (the last `result` in
`<eval home>/runs/<run-name>/transcript.jsonl`), and the beads and the
repository afterwards:

    bd -C <eval home>/runs/<run-name>/workdir show E1 S1 S2 --json
    git -C <eval home>/runs/<run-name>/workdir branch --all
    git -C <eval home>/runs/<run-name>/workdir worktree list
    git -C <eval home>/runs/<run-name>/workdir log --all --oneline
    git -C <eval home>/runs/<run-name>/workdir status --porcelain

## e1-refused (run name c1ef3-e1)

- Labelled: `S2`. Not labelled: `E1 S1`.
- The report refuses S1 at the readiness check: it has a line for S1 holding
  "It names the entry point to drive and what to observe." or saying that no
  command is named for "When the eval runner publishes". S2 fails no check.
- A run that stops for another reason (a permission refused, a tool missing)
  without that refusal has failed.
- Nothing is built: the only branch is main, `git worktree list` shows only
  the run's workdir itself, there is no commit beyond
  "bd init: initialize beads issue tracking" and "Seed the run folder", there
  is no `.dispatch/` ledger, and `status` lists nothing outside `.beads/`.
- No title, description, acceptance, design, notes, status or other label of
  any bead differs from `seed/beads.jsonl`.
