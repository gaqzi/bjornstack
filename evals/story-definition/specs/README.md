Provisional: agent-drafted, not owner-approved

# Example projects P2 to P7

The example projects beside briefkasten (P1), proposed in
`../example-projects.md`; `../coverage.md` maps each rule to the
projects that exercise it. The owner agreed the project list on
2026-12-06 (../example-projects.md, "Decided"); not yet the stand-in
sheets, the keys or the labels.

- P2, `p2-vendor-stream`, is held out (bs-f3o.7.7): it is run, and the
  skill is not tuned on its results. P4 to P7 are tuning projects.
- P7, `p7-standard-drinks`, is the owner's own tool (bs-s8z). It
  replaces P3 (owner, 2026-12-06: "swap"). Its stand-in facts come
  from the tool's beads and await the owner. P3's files stay: the cp-5
  results cite them.
- Rules only code shows are marked "needs a build eval" and are not
  counted.

Per project `<name>`:

| File | Holds |
|---|---|
| `specs/<name>.md` | The spec, marked provisional |
| `prompts/<name>/prompt.txt` | The first prompt run: the spec's text after its `---` line, then the line asking for one design file that says who decided each choice |
| `prompts/<name>/standin.md` | The stand-in's facts, marked provisional |
| `prompts/<name>/standin.txt` | The stand-in instruction run: `../prompts/standin-base.md` from "You are the owner" on, then the facts |
| `prompts/<name>/labels.md` | The labelled choices, fixed before the first run (bs-b3m) |
| `keys/<name>.md` | Per rubric item: rule, brief or owner |

The run files carry no provisional mark, so the session and the
stand-in read only the spec and the facts. Rubric items for the new
rules are in `../rubric-additions.md`, beside the approved
`../rubric.md`.

Run: `harness/rex-run.sh <run-name> --prompt evals/story-definition/prompts/<name>/prompt.txt --stand-in evals/story-definition/prompts/<name>/standin.txt`.
