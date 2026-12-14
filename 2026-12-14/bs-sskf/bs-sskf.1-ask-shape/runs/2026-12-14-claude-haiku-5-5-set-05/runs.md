# bs-sskf.1 run set 5, 2026-12-14, claude-haiku-5-5

- Was `plugin/skills/take-or-ask/evals/runs-5/` on the feature branch
  worktree-bs-sskf-take-or-ask; moved here before the feature landed.
- Runs: 14 (each cell once); 14 prompt files.
- Command lines: none. Each run was a subagent of the implementer's
  session, given its prompt file as the whole task; the reply is the
  subagent's assistant message.
- `claude --version`: not recorded.
- Model: claude-haiku-5-5 in every run.
- Harness commit: none. Each `<cell>.prompt.txt` is the whole input: the
  preamble, the draft between the SKILL markers, the slots and the case,
  assembled as `plugin/skills/take-or-ask/evals/cases.md` says.
- Inputs: `plugin/skills/take-or-ask/evals/cases.md` at the inputs
  commit the spike README names. Sets 1 to 12 read the C3 case prompt
  without its one owner-approved line (bs-b3m).
- Variations as run: the drafts of the working-tree drafts of their fix
  round, as DESIGN.md's set table says. Those commits were rewritten;
  the prompt files hold the exact text each run read. Nothing is
  rebuilt, so there is no rebuilt tree id.
- Files: `<cell>.prompt.txt`, the replies (`<run>.out.txt`) and the (b)
  excerpts (`*.excerpt.txt`) where they were taken.
- Scores and verdict: `plugin/skills/take-or-ask/DESIGN.md`, Results:
  row 5 of "(a) per set, strict" and the misses by cause.
- Left out: nothing of the run set.
