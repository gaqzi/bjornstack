# bs-09g.1: which way of loading guidance makes the best design calls

- Question: on single design choices, which way of loading the
  strategies makes the best calls?
- Base: none on main. Each variation was a prompt run on its own,
  without story-definition.
- Model: claude-opus-5-5. Three passes, 23 cases, 345 runs.
- Verdict: W recommended; the owner agreed.

## Variations

All in `evidence/prompts/`:

- floor: no guidance.
- front: every strategy up front.
- W: the strategies it picks, each read whole.
- A: only the steps it picks, through an index, rationale on request.
- triage: yes/no questions per area, leading to the same steps as A.

## Evidence

`evidence/`: runner, prompts, pre-generated guidance (`out/`), cases,
owner labels (`labels.json`, `bs-09g-cases.md`), logs and `scores.tsv`.
Left out: run transcripts (`runs/`, 34 MB).
