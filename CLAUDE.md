# Agent Instructions

- Track all work in bd, not TodoWrite or markdown lists.
- Record project facts with `bd remember`.
- A subagent that runs bd runs `bd prime` first.
- Run one plain command per Bash call: no chains, long pipelines or inline
  scripts. Read and edit files with the file tools. Put this line in every
  subagent brief.

## Git Conventions

- When a commit addresses several beads, list them: `Short description (bs-xxx, bs-yyy)`; omit the tag when the commit is tied to no bead

## Sandbox Workarounds

- Always run `bd` commands with `dangerouslyDisableSandbox: true` — Dolt needs raw TCP to localhost:3308 which the sandbox blocks (`excludedCommands` has upstream bugs)

## BEADS WORKFLOW

Load the /beads-workflow skill before any `bd` command, when a bead ID appears in conversation, or when implementation work produces findings worth logging. The skill has checklists for creating, claiming, updating, and closing beads — follow them. Every entry must change what the bead already tells a reader: what was tried, what failed, what is now known false. Reasoning that never left the session is noise.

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
  after the owner agrees, except a rule text that fits the agreed
  goals; see TAKING CALLS. When showing it, say which review roles ran
  on the final text and list any edits made after that review.

Pick model and effort by what the role needs: reasoning about how
rules interact needs the strongest model and more effort; checking
text against files needs a solid middle tier; reading cold works
best on a small model. Models change; the roles don't.

## SKILL TEXT CHANGES

Skill text is what an agent loads: a SKILL.md, a skill's references/
and plugin/agents/*.md. A protocol follows LAYER REVIEWS instead.
Before committing a change to skill text:

1. Run script/test; a failure blocks the commit.
2. Have one sonnet agent review the diff. Have opus review it too when
   the change adds or changes a rule (an agent would act differently),
   or when sonnet's finding is disputed. Use fable only when the two
   disagree whether a finding is major.
3. A finding is major when an agent would apply a rule differently
   because of it. Redraft and review again. After major findings in
   three reviews, take the change to the owner.
4. Run no eval by default. A fix for an observed defect gets one sonnet
   run, on the new text, of the prompt that showed it. When no single
   prompt shows it, review only and say so in the skill's DESIGN.md.
5. Before more than six eval runs, tell the owner the count and the
   reason, and wait.
6. Bring the skill's DESIGN.md up to date: the rule and why, what not to
   retry, superseded text removed.

Run all of a skill's stored evals only when the owner says yes. Suggest
it once, with the count, at the end of a feature that changed a rule in
that skill.

## COMMIT STYLE

Load the /commit-style skill before writing any commit message. One change per commit, tests land with it; structural changes (refactors that leave behaviour unchanged) in their own commits, except a refactor of code that is not pushed and has not landed on the main branch, which is squashed into the commit that wrote it. Fix unpushed commits with --fixup; autosquash before they leave the branch; never rewrite pushed commits unless the project's instructions allow rewriting pushed branches. Tim Pope style: imperative mood, capitalized, 50-char subject hard limit, no trailing period, no conventional commit prefixes (feat:, fix:, etc.). Wrap body at 72 chars. Always use HEREDOC formatting.

## RELEASING

Change the plugin version only with `script/bump major|minor|patch`,
once per session during "land the plane", before main is pushed, and
only when a change calls for it (bs-v7zm). Whoever lands a change on
main names its level, or no bump, in their report; the bump takes the
highest level that any change landed on main since the last bump calls
for.

No bump when the change touches nothing an installed plugin loads or
runs: plugin/, tenets/, strategies/ and languages/, except DESIGN.md
files and evals/ folders. So a change to only tests, evals, DESIGN.md,
docs/, CLAUDE.md or the top-level script/ needs none. Otherwise, by
semver:

- patch: a bug fix, refactor or wording change that adds nothing and
  breaks nothing;
- minor: a new skill, agent, hook, script, option or rule;
- major: a change that breaks what worked before; below 1.0, bump
  minor instead.

The Go guards (guards/go) have their own version, starting at 0.1.0,
recorded only as the tag guards/go/vX.Y.Z. Tag it only with
`script/bump --target go major|minor|patch`, once per session during
"land the plane", before main is pushed, and only when a change landed
on main since the last guards tag touches guards/go outside its .md
files. The semver levels above apply; whoever lands such a change names
its guards level, or no tag, in their report. A guards change alone
needs no plugin bump.

<!-- bjornstack:project-setup -->
## BEADS WITH DECISIONS

Start a bead with `script/context <id> --claim`; read an area's decisions before a bead exists with `script/context --area <area>`.
Areas and their directories are in `.bjornstack/project-areas.json`; every bead and decision carries at least one `area:<area>` label.
After creating or changing a decision, run `script/decisions` and include `docs/decisions.md` in that change.
<!-- /bjornstack:project-setup -->

## TAKING CALLS

Before asking the owner, test each option against tenets/, strategies/,
languages/go.md, the ruling beads, and the epic's and story's goals and
design. Take the first case that fits:

1. Landing on main (except a rule text, below), a release, the
   text of a decision bead, a permission or a hook: ask.
2. An option goes against an agreed design, goal or decision: ask.
3. One option follows from those sources and none goes against them:
   take it, even when it fills a gap in a story's acceptance (an error
   message, an ordering, a path form), settles a wording, or narrows a
   bead's title.
4. A scope or taste choice no source settles: ask.

Report every call taken as one sentence in a "Calls taken" list in the
same message, so the owner can correct a bad one. When asks go on a board
the owner answers later, put the calls there too, about ten numbered calls
per card, with the options "all good" and "comments"; never one card per
call.

A rule text (go.md, a guard or another rule) that fits the agreed goals is
committed and landed on main once its LAYER REVIEWS have run, with no ask,
and reported in one line.
