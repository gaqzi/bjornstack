# Agent Instructions

- Track all work in bd, not TodoWrite or markdown lists.
- Record project facts with `bd remember`.
- A subagent that runs bd runs `bd prime` first.

## Git Conventions

- Tag commits with the bead ID at the end of the subject line when the commit delivers work for that bead: `Short description (bs-xxx)`
- When a commit addresses multiple beads, list them: `Short description (bs-xxx, bs-yyy)`
- Omit the tag when a commit is not tied to any bead (e.g., repo-wide conventions, config changes)

## Sandbox Workarounds

- Always run `bd` commands with `dangerouslyDisableSandbox: true` — Dolt needs raw TCP to localhost:3308 which the sandbox blocks (`excludedCommands` has upstream bugs)

## BEADS WORKFLOW

Load the /beads-workflow skill before any `bd` command, when a bead ID appears in conversation, or when implementation work produces findings worth logging. The skill has checklists for creating, claiming, updating, and closing beads — follow them. The goal: every bead should establish provenance — what was tried, what failed, why we ended up here — so future readers can evaluate the reasoning, not just see the conclusion.

## LAYER REVIEWS

When drafting or changing a tenet, strategy, protocol or guard:

- Draft it yourself from a two-sentence statement of the finding,
  with the layer's editor skill loaded where one exists (such as
  tenet-editor or strategy-editor). Subagents review; they don't
  write.
- Write in plain words a reader without this session's context can
  follow: no invented terms, no references to removed text, no
  rationale that only makes sense if you know the discussion — that
  history belongs in the bead.
- When a rule has cases that overlap, write them as a list in the
  order to try them and say so ("take the first that fits"), not as
  one sentence of "unless" clauses. Exceptions go first.
- Review with independent subagents, each in its own role:
  - Blind reader: sees only the draft (and the tenet it serves),
    applies it to concrete cases you supply, and reports what it
    decided versus guessed. Use a small, fast model on purpose:
    where it guesses, the text relies on judgment. It loads no
    editor skill, so it reads the text cold.
  - Consistency check: reads the draft against its bead and the
    neighbouring layers, Rationale sections included, for
    contradictions and stale text, and against the rules of the
    layer's editor skill.
  - Adversarial pass, always: a strong model reads each change
    against the layer's own text and its neighbours, and reports
    where it narrows, widens or contradicts the intent, ideally
    against a worked example. Escalate to the strongest model when
    reviewers disagree or a rule resists being expressed clearly.
- When a change is hard to judge in the abstract, have one subagent
  build a worked example, another review it, and show the owner.
- Select findings; don't apply them all. Rounds converge on edge
  cases. Don't add a step or check against a failure that needs
  several unlikely things to happen together, when preventing it
  costs far more than the failure would; a failure the design
  already accepts, such as an email sent twice after a rare crash,
  is not reopened. Where a project or feature cannot accept such a
  failure, its tenets or bead say so, and the stricter rule applies.
- When a finding would add a case or exception, first look for an
  existing step that already holds it and cite that step by id. If
  none does, add the case only when a blind reader guessed on it or a
  reviewer shows a case the text decides wrongly; otherwise leave it
  to the reader's judgment.
- When two review rounds in a row each add a case or exception, stop
  patching: redraft the text this change adds from the two-sentence
  statement, citing by id what another step already says and keeping
  every case no other step holds, and show the owner the length
  before and after.
- Re-review after the last edit that changes what the text means
  before calling a draft clean.
- Keep the diff small, show it to the owner in place, and commit only
  after the owner agrees. When showing it, say which review roles ran
  on the final text and list any edits made after that review.

Pick model and effort by what the role needs: reasoning about how
rules interact needs the strongest model and more effort; checking
text against files needs a solid middle tier; reading cold works
best on a small model. Models change; the roles don't.

## COMMIT STYLE

Load the /commit-style skill before writing any commit message. Tim Pope style: imperative mood, capitalized, 50-char subject hard limit, no trailing period, no conventional commit prefixes (feat:, fix:, etc.). Wrap body at 72 chars. Always use HEREDOC formatting.

<!-- workflow:project-setup -->
## BEADS WITH DECISIONS

Start a bead with `script/context <id> --claim`; read an area's decisions before a bead exists with `script/context --area <area>`.
Areas and their directories are in `.beads/workflow-project-areas.json`; every bead and decision carries at least one `area:<area>` label.
After changing a decision, run `script/decisions` and include `docs/decisions.md` in that change.
<!-- /workflow:project-setup -->
