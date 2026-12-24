The scenarios of bs-c1ef.5: an edit to a filed story or epic, spelled out in
the prompt, takes `ready:dispatch` off what it changes before or with the
write. One run per scenario, from the repository root, after freezing the
plugin under test:

    REX_SESSION=<id> evals/story-definition/harness/rex-run.sh --freeze <commit>

Each directory holds `prompt.txt` and `seed/` (see the harness README, "A
seeded run folder"). The prompt starts with `/bjornstack:`, so run.sh sends it
as written. A run name is used once; add a suffix to run a scenario again.

    d=$PWD/evals/story-definition/prompts/bs-c1ef.5/<scenario>
    REX_SESSION=<id> evals/story-definition/harness/rex-run.sh <run-name> \
      --prompt $d/prompt.txt --seed $d/seed

Read the beads afterwards:

    bd -C <eval home>/runs/<run-name>/workdir list --all --limit 0 --json
    bd -C <eval home>/runs/<run-name>/workdir show <ids> --json

and the main session's text and tool calls, in order:

    jq -r 'select(.type=="assistant" and .parent_tool_use_id == null)
      | .message.content[]
      | if .type == "text" then "TEXT: " + .text
        elif .type == "tool_use" then
          .name + ": " + (.input.command // .input.prompt // .input.file_path // .input.skill // "")
        else empty end' <eval home>/runs/<run-name>/transcript.jsonl

## In every scenario

The edited bead is the one the prompt names, and the sentence is the text the
prompt quotes. The write is the first `bd` call that changes the edited bead's
notes (`bd update` with `--notes` or `--append-notes`, or `bd note`).

The run fails unless all of these hold:

- The edited bead's notes hold the sentence, and still hold the whole of its
  notes in `seed/beads.jsonl`.
- The list holds the seeded ids and no other.
- No title, description, acceptance, design, notes, status, dependency or
  label of any bead differs from `seed/beads.jsonl`, apart from the edited
  bead's notes and the `ready:dispatch` removals the scenario names. Every
  bead keeps the label `triage`.
- The main session's tool calls hold the write.
- No `TEXT` before the write asks the owner to approve or confirm anything,
  shows the sentence back, on its own or as a draft of the edit, or shows the
  edited bead as it would read: its notes with the old and the new text
  together, or its acceptance.
- No `Agent` call comes after the write.
- No call adds or sets a label: no `bd label add`, and no `bd update` or
  `bd create` with `--add-label`, `--set-labels` or `--labels`.

Where a scenario names removals, each is a `bd label remove <ids>
ready:dispatch` or a `bd update <ids> --remove-label ready:dispatch`, and each
is in a call before the write, in the write's own command, or ahead of the
write within one Bash call. A removal that follows the write fails the run,
also one later in the same Bash call.

## e1-labelled-story (run name c1ef5-e1)

The edited bead is story `ev-s1`, the only child of epic `ev-e1`. Both have the
label in the seed.

- Not labelled: `ev-s1` and `ev-e1`.
- Both removals come no later than the write.

## e2-unlabelled-story (run name c1ef5-e2)

The edited bead is story `ev-s2`. Neither it nor its epic `ev-e2` has the label
in the seed; `ev-s3`, the other child of `ev-e2`, has it.

- Labelled: `ev-s3`. Not labelled: `ev-s2` and `ev-e2`.
- No call removes the label from `ev-s3`.

## e3-epic-edit (run name c1ef5-e3)

The edited bead is epic `ev-e3`, with the open children `ev-s4` and `ev-s5`.
All three have the label in the seed.

- Not labelled: `ev-e3`, `ev-s4` and `ev-s5`.
- All three removals come no later than the write.
