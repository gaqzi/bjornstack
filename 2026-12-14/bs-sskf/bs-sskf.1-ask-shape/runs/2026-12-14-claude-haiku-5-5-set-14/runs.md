# bs-sskf.1 run set 14, 2026-12-14, claude-haiku-5-5

- Was `plugin/skills/take-or-ask/evals/runs-14/` on the feature branch
  worktree-bs-sskf-take-or-ask; moved here before the feature landed.
- Runs: 42 (all 14 cells, three runs each); 14 prompt files.
- Command line, per run, from an empty directory outside the repository:
  `claude -p --model haiku --tools "" --strict-mcp-config --disable-slash-commands --setting-sources "" --no-session-persistence --output-format json < <cell>.prompt.txt`
- The reply is the JSON's `result`; the JSON is not kept here.
- `claude --version`: 2.1.347.
- Model: claude-haiku-5-5 in every run, num_turns 1.
- Harness commit: none. Each `<cell>.prompt.txt` is the whole input: the
  preamble, the draft between the SKILL markers, the slots and the case,
  assembled as `plugin/skills/take-or-ask/evals/cases.md` says.
- Inputs: `plugin/skills/take-or-ask/evals/cases.md` at the inputs
  commit the spike README names.
- Variations as run: the drafts as shipped,
  `plugin/skills/take-or-ask/evals/draft-inline.md` and
  `draft-front-and-appendix.md` at the inputs commit; the prompt files
  hold the same text. Nothing is rebuilt, so there is no rebuilt tree
  id.
- Files: `<cell>.prompt.txt`, the replies (`<cell>.<n>.out.txt`) and the
  (b) excerpts (`*.excerpt.txt`) where they were taken.
- Scores and verdict: `plugin/skills/take-or-ask/DESIGN.md`, Results:
  row 14 of "(a) per set, strict" and the misses by cause.
- Left out: nothing of the run set.
