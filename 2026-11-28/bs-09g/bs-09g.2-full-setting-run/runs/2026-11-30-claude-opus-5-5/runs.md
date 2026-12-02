# bs-09g.2 runs, 2026-11-30, claude-opus-5-5

- Command lines: `rex-run.sh --freeze <variation commit>`, then
  `rex-run.sh bs092-<w|front>-<n> --prompt <abs>/briefkasten.txt
  --stand-in <abs>/standin.txt`, as in the spike README. The exact
  invocations were not recorded. W ran 15:34 to 15:42 UTC; front's
  first three runs hung when the laptop slept and were re-run as
  bs092-front-1b to 3b, 19:34 to 19:41 UTC.
- Model: claude-opus-5-5, the CLI default; run.sh passes no --model and
  every run's model.txt says claude-opus-5-5.
- `claude --version`: not recorded.
- Harness commit: not recorded; the harness at the base 10b3e06 is the
  same through 11a31de.
- Inputs commit: a1fdd1c (prompts/bs-09g.2/, keys/briefkasten.md).
- Variations as run: w at 3496c09, front at 9a8c481 (each run's
  plugin-commit.txt names it). Rebuilt tree ids (checked 2026-12-02):
  - base, deletes, variation and build only, the tree that was frozen:
    w a130520b813e9eb25cd3028ecfd6037a64bd18d6 (= 3496c09's tree),
    front 0fb7d0092db18218a5240b973e814c8be4fe7293 (= 9a8c481's tree);
  - with the inputs checked out too (REBUILD.md):
    w 82f8f736b5a6a6da8ce26f98de50c96bf706ba74,
    front b71f32419b64582f7f0a96420e31bcf64d1208cb.
- Scores and verdict: evals/story-definition/results.md on main,
  bs-09g.2 section. W did not hold, 27 against a bar of 33.
- Kept here: `score/`, the blind scoring packets S1 to S6, the scorers'
  brief and `map.txt` (which session is which variation).
- Left out: the run directories (`~/workspace/bjornstack-evals/runs/
  bs092-*`, transcripts and workdirs), kept only on the machine that ran
  them.
