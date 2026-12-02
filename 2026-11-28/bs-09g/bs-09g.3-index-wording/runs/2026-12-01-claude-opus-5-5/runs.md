# bs-09g.3 runs, 2026-12-01, claude-opus-5-5

- Command lines, as in the spike README; the exact invocations were not
  recorded.
  - Stage 1: `screen.py run` over v1 to v6, 15 choices, 3 repeats: 270
    calls plus one trial, none failed, $5.68. Then `screen.py score`.
  - Stage 2: `rex-run.sh --freeze <variation commit>`, then
    `rex-run.sh bs093-<ft|w|n1|n2>-<n> --prompt <abs>/briefkasten.txt
    --stand-in <abs>/standin.txt`, n = 1 to 3. All 12 sessions finished
    cleanly; none was re-run.
- Model: claude-opus-5-5 throughout.
- `claude --version`: not recorded.
- Harness commit: not recorded; the harness at the base 10b3e06 is the
  same through 11a31de. The screen script came from 8bf4ff2.
- Inputs commit: 11a31de (prompts/bs-09g.3/, prompts/bs-09g.2/,
  keys/briefkasten.md, screen/). The key the runs were scored on is
  715452a's text, the same as 11a31de's.
- Variations as run: front-tenets at a4e381d, w at 3496c09, narrow-1 at
  f29427b, narrow-2 at 8224e60 (each run's plugin-commit.txt names it).
  Rebuilt tree ids (checked 2026-12-02):
  - base, deletes, variation and build only, the tree that was frozen:
    front-tenets f325bb453568ceb8baaaae4c59775cddf81b621d,
    w a130520b813e9eb25cd3028ecfd6037a64bd18d6,
    narrow-1 4ab29111bd5e6293c664e3d32440d8c7fa44c4b0,
    narrow-2 96aa20dcabb375a1aad6121274ef5f80b63fa620, each the tree of
    its commit above;
  - with the inputs checked out too (REBUILD.md):
    front-tenets ef25db09ff7da30316fceda57b6779b253174c1c,
    w cf089fc1ecf8bd549efebca4b491a8cc6e6a6ae0,
    narrow-1 ec9dafb1387ec248d0fc91e950a9e04a94ba8c3c,
    narrow-2 05505e18ee8782b3bcee28ff8485b9e6989f5d50.
- Scores and verdict: evals/story-definition/results.md on main,
  bs-09g.3 section (commit 970abf7). w, narrow-1 and narrow-2 all held
  against front-tenets, 28 to 32 of 45 against 29; w cost and read
  least. The owner picked w (v4); decision bs-dum.
- Kept here: `screen/` (stage 1 answers per variant, choice and repeat)
  and `score/` (the blind scoring packets S01 to S12, the scorers'
  brief, their outputs and `mapping.json`).
- Left out: the run directories (`~/workspace/bjornstack-evals/runs/
  bs093-*`, transcripts and workdirs), kept only on the machine that ran
  them.
