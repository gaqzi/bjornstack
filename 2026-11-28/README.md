# Spikes envisioned 2026-11-28

## bs-09g.1-loading-approach/

- Bead: bs-09g.1, "Spike: find which way of loading guidance makes the
  best design calls" (epic bs-09g).
- Question: on single design choices, which way of loading the
  strategies makes the best calls: none, everything up front, the
  strategies picked loaded whole (W), steps only via an index (A), or
  yes/no triage to the same steps?
- Model: claude-opus-5-5. Three passes, 5 approaches, 23 cases, 345
  runs.
- Verdict: W recommended; the owner agreed. W matched 74 of 123 against
  front's 73, reading about 28 KB per run against 124 KB. Steps only (A)
  matched 61.
- Fed: bs-dum (step-only loading rejected), bs-3k3.
- Arms: none on branches; each approach was a prompt, kept in
  `evidence/prompts/`.
- Evidence: `evidence/` holds the runner, prompts, pre-generated
  guidance (`out/`), cases, owner labels (`labels.json`,
  `bs-09g-cases.md`), logs and `scores.tsv`. Left out: the run
  transcripts (`runs/`, 34 MB).
