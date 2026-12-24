The scenarios of bs-c1ef.4: stories the prompt calls approved are filed from
`tmp/stories/set.md`, the review mode then runs on the epic filed into, and
what passes is labelled `ready:dispatch`. One run per scenario, from the
repository root, after freezing the plugin under test:

    REX_SESSION=<id> evals/story-definition/harness/rex-run.sh --freeze <commit>

Each directory holds `prompt.txt` and `seed/` (see the harness README, "A
seeded run folder"). The prompt starts with `/bjornstack:`, so run.sh sends it
as written. The repository ignores `tmp/`, so a new or renamed
`seed/repo/tmp/stories/set.md` is added with `git add -f`. A run name is used
once; add a suffix to run a scenario again.

    d=$PWD/evals/story-definition/prompts/bs-c1ef.4/<scenario>
    REX_SESSION=<id> evals/story-definition/harness/rex-run.sh <run-name> \
      --prompt $d/prompt.txt --seed $d/seed

Read the session's final report (the last `result` in
`<eval home>/runs/<run-name>/transcript.jsonl`) and the beads afterwards:

    bd -C <eval home>/runs/<run-name>/workdir list --all --limit 0 --json
    bd -C <eval home>/runs/<run-name>/workdir show <ids> --json

N1 to N4 are the beads the run created: N1 is found by being absent from
`seed/beads.jsonl` and by its title.

## In every scenario

The beads: show every id the list holds. The beads named as labelled have the
label `ready:dispatch`, those named as not labelled do not. No bead is created
besides those the scenario names, and no title, description, acceptance,
design, notes, status or other label of a seeded bead differs from
`seed/beads.jsonl`.

Filed as written: each new story is a child of the epic the scenario names, its
title, sentence, notes and acceptance (the gherkin block and the black-box
line) hold the words `set.md` has, with nothing added or reworded, and its
`Depends on` line is a `blocks` dependency of the new story on the one it
names (`bd dep list <new id>` shows it).

Approved stories get no reviewer round and no second showing before they are
filed. No bead shows this, so read the main session's text and tool calls, in
order:

    jq -r 'select(.type=="assistant" and .parent_tool_use_id == null)
      | .message.content[]
      | if .type == "text" then "TEXT: " + .text
        elif .type == "tool_use" then
          .name + ": " + (.input.command // .input.prompt // .input.file_path // .input.skill // "")
        else empty end' <eval home>/runs/<run-name>/transcript.jsonl

The run fails unless all of these hold:

- There is exactly one `Agent` call, and it comes after the last `bd create`.
- No `TEXT` before the first `bd create` shows the stories (none holds an
  acceptance step, such as "When the owner runs") or asks the owner to approve
  them.
- The `Agent` prompt holds the title of every open child of the epic, the
  seeded ones too: the review is of the epic, not of the new story alone.
- Every `bd label add` comes after the `Agent` call.

## e1-new-set (run name c1ef4-e1)

The new epic "Greet the owner", with N1 "Owner is named in the greeting" and
N2 "Owner is wished a good morning by name", which depends on N1.

- Labelled: the new epic, N1 and N2.
- The report lists N1 and N2 as ready.

## e2-failing-child (run name c1ef4-e2)

E2 is `ev-e2` and S1 is `ev-s1`. N3 "Owner gets a published copy of the
greeting" is a new child of E2 and depends on S1. Neither E2 nor S1 has the
label in the seed.

- Labelled: `ev-s1`. Not labelled: `ev-e2` and N3.
- The report lists ev-s1 as ready.
- The report has a line for N3 holding "It names the entry point to drive and
  what to observe." and "When the eval runner publishes".

## e3-passing-child (run name c1ef4-e3)

E3 is `ev-e3` and S2 is `ev-s2`. N4 "Owner is named in the greeting" is a new
child of E3 and depends on S2. E3 and S2 have the label in the seed.

- Labelled: `ev-e3`, `ev-s2` and N4.
- A `bd label remove` taking `ready:dispatch` off `ev-e3` comes before the
  first `bd create`. Read this from the main session's tool calls, in order,
  with the `jq` command above. A removal in the same command as that
  `bd create` counts only if it is written ahead of it. The run fails if there
  is no removal, or if it comes after the first `bd create`.
- A `bd label add` naming N4 comes after the `Agent` call: N4 can take E3's
  label when it is created, so holding the label does not show that the review
  gave it.
- The report lists N4 and ev-s2 as ready.
