# dispatch: design record

For humans developing this skill. Not referenced from SKILL.md, so
agents never load it. It is the current expected state of the skill:
what it is for, the rules in force and why, how it is judged, what the
runs taught. History is in git.

## Description (what and why)

A coordinator skill that takes one or more stories that
story-definition has made question-free and runs them to landed on
main, using a fleet of agents so that the main session stays small
enough to keep planning in. The implementer builds in a worktree; a
test-writer and a green agent alternate per layer; an arbiter rules on
test disputes; independent reviewers check the diff; fix rounds are
bounded; the coordinator merges. A chain of stories runs serially and
paces itself against the account's usage window.

The problem it solves: the main session is where the user and the
model plan, track, and decide. Every line of code read or written
there is context that planning no longer has, and a session that has
implemented three stories can no longer hold the fourth's design.
Delegation without structure replaces that with a different failure:
an implementer that reviews its own work, weakens a test to pass it,
or decides something the user would have decided differently.

Goals, in priority order:

1. Nothing that is the user's decision is decided by an agent. It
   flows up, analysed, with a recommendation.
2. A test cannot be changed by the agent trying to pass it.
3. The main session sees statuses, findings, and packets, not code.
4. Review is independent of production: different agents, chosen by
   the coordinator, not by the implementer.
5. Models and effort match the role: cheap where the work is
   mechanical, strongest where a judgement is made.
6. A chain leaves a slice of every usage window for the user's own
   work.

Non-goals:

- Defining or slicing stories. story-definition does that, and a story
  that fails the dispatch checks goes back there. The checks are in
  `references/readiness.md`.
- Knowing where decisions are stored. The project decides (a tracker,
  a log, a file); the skill asks the project's instructions, and when
  nothing says, the final report is the record.
- Parallel waves across stories. Chains are serial.
- Deciding when to push or open a pull request. The project and the
  user do (see "A push waits to be told").

## Design (how)

### Decisions

**Own skill in the workflow plugin, not an adopted framework.** The two
mature candidates, obra/superpowers' subagent-driven-development and
EveryInc's compound-engineering, both own brainstorm-to-ship and would
fight story-definition, commit-style, and beads-workflow. Pieces are
borrowed instead (see Sources). Same plugin rather than a separate one
because the agents load skills: green `go-green`, reviewer-quality
`quality-review` and implementer `commit-style` through their frontmatter,
and test-writer `go-red` or `generic-red` with the Skill tool, by the
language of the test file; plugin-qualified names also resolve, so this
is now a preference, not a constraint.

**Name: dispatch.** Pairs with story-definition as the verb that
follows it, and does not say "code", because the loop is meant to take
other profiles.

**Generic loop, code profile first.** Produce against an acceptance,
review through lenses, bounded rounds, escalate, land. A profile
replaces four parts: producer, what counts as green, the lenses, what
landing means. The code profile lives in `references/code-profile.md`.

**A standalone story that changes only skill text is not
dispatched.** Skill text is the text an agent loads (SKILL.md,
agents/*.md, a skill's references/*.md) and the docs that ship with it
(DESIGN.md, README). A story with no epic whose every changed file is
skill text goes to a majordomo worker. A story of an epic goes through
dispatch with its epic even when it changes only skill text, because
features land through dispatch and the quick route is for small
single beads; a story that also changes scripts, tests or other code
is dispatched whole, its skill text included (both the human's
rulings on wf-a9j). It is the first check before dispatching, judged
from the story's text: a story whose text names no files is
dispatched as usual, since most code stories name an entry point, not
files. If any requested story is a standalone skill-text story, the
whole dispatch stops before its first write (no ledger, branch, or
worktree), tells the user which stories and that they go to a
majordomo worker, and waits. For skill text the
implementer, test-writer, green and reviewer loop catches nothing that
script/test and the reviews the project's instructions require do
not, and it is slow (tenet 1). The coordinator stops rather than
rerouting the story or running the rest of the chain, because the user
asked for a dispatch as requested (tenet 8). Decision wf-6r7; story
wf-a9j. Untested by eval.

**Implementer spawns red, green, and arbiter; the coordinator spawns
reviewers.** Both superpowers and compound-engineering forbid
implementers from spawning anything, because a reviewer the
implementer picks inherits its blind spots and makes fix loops hard to
track. The user wanted the implementer to drive its own red/green,
which does not have that problem: those agents produce, they do not
judge. Reviewers stay with the coordinator. Depth check: main is zero,
implementer one, test-writer, green, and arbiter two; the default
nesting limit is three.

**Separate red and green agents, run per layer.** bjornstack's bs-2rf
says one builder owns the TDD decomposition, and the outside-in loop
alternates layers, which does not suit one red batch. Reconciled by
keeping the split but running it per layer: the implementer drives the
outside-in order and dispatches a test-writer then a green agent for
each layer. The adversarial property survives: the author of a test and
the agent passing it are never the same mind.

**Green never edits a test; the test-writer owns tests.** Enforced
twice: the plugin's PreToolUse hook refuses Edit, Write, MultiEdit, and
NotebookEdit on test paths when `agent_type` is `bjornstack:green`, and
the implementer diffs test files after each green run and reverts any
change. Legitimate test changes do not originate from green: a change to
a test's setup, calls to the code included, its place or the names in it,
made to fit a structural change, is part of the structural commit the
implementer does before red, with the test-writer; an assertion change
goes through the arbiter and is applied by the test-writer. Any request
from green to change a test is a `BLOCKED_ON_TEST` claim and goes up.
Confirmed by the user.

**Constraints steer green's change; they are not a second goal.** A
story's constraints say what no test shows, such as where a concept
lives. Green was told to write the smallest change and nothing of
constraints, which favours stacking on what is there, and a breach was
caught first by reviewer-spec, at the cost of a fix round. Telling green
to "honour" the constraints was rejected in review: it could then
refactor, or build behaviour, that no test asks for. So it names a
constraint it could not keep, and the implementer sees to it or hands it
back as a concern (bs-au40). Reviewed only; no eval.

**Arbiter rules on facts; the human rules on deviations.** bjornstack's
practicality-beats-purity says a self-approved deviation is a
violation, so an agent cannot waive a tenet or rewrite a story. The
arbiter answers two questions from evidence: does the test assert what
the story says, and is green's impossibility claim true. Anything that
would change the story or a constraint returns `NEEDS_DECISION` with a
packet. Per bjornstack's strategy-editor skill, an escalation arrives
analysed with a recommendation; "where should this go?" is not
acceptable.

**A decision put to the user leads with the pick and its why
(wf-bgj).** What reaches the user opens with the question, the
recommended option and why, then the alternatives with pros and cons,
so the user reads the reason before the comparison; majordomo's
"Decisions" holds the full form. Untested by eval.

**The unattended grant reaches dispatch as one request line
(wf-3srb).** Majordomo defines the grant once, and only the user's own
words give it; a dispatch honours it only when its request states
`Grant: unattended`, which a dispatcher takes from majordomo's opening
message or a Continue, trusting that message's sender. The line is not kept
in the ledger: a Continue without it leaves the chain under no grant,
so a restarted human session that never gave the grant does not
inherit one, and the line grants nothing by itself. Under the grant an
escalation packet with a recommendation, no recorded rule settling it
and an option none of the always-asked kinds is taken: the implementer
resumes with it under Rulings, marked as taken under the grant on the
named recommendation and not the user's, and such an entry settles no
later question and is not copied into later briefs, so an agent's call
does not spread as the user's. No `questions.md` entry is written. A
packet with no recommendation is asked, never taken on the
coordinator's pick. A leftover finding that is not a `must` takes the
reviewer's named option when it is land and file or reject, else land
and file; a named fix now is asked. A finding the implementer disputes
is always asked, whatever the reviewer named, and so is a leftover
`must` finding, whatever the reviewer named: when the session
coordinates a dispatch its request has signed off the merges, so a
`must` taken here would reach main unseen. The user ruled the disputed
case so. A failing suite on main and an option of any kind the
always-asked list keeps (landing, a decision's text, changing a
permission or a hook, contradicting what was agreed, no why) are asked
as without the grant; dispatch states that list itself because a
dispatcher does not load majordomo. A packet taken under the grant is
not parked. Every other kind in What reaches the user goes to the user
as before. The user: "I feel I am answering too many questions right
now, where the agent's suggestion is already aligned with me most of
the time". Without the line nothing changes. Untested by eval.

**A push waits to be told, and is never asked for (bs-phbr).** Pushing
was on the always-asked list, so a push was asked even where the project
has a standing instruction to push. The user wants it "easily overidden
by CLAUDE.md or a session, so it doesn't decide that it needs to keep
asking me to do it". So it is off that list, the grant never covers it,
and without an instruction the session names what is unpushed instead of
asking, unless the user or the project says to ask. A spike's push is
asked each time: its secret check comes after the owner's yes, and
bs-bic's "push before the first run" would otherwise settle it in
take-or-ask, so it is named beside the kept kinds there. Do not put
pushing back on the list: the list beats a standing instruction.
Majordomo states the same rule for its own session. Reviewed only: no
single prompt shows the defect.

**A case the story's why settles is a call, not a question.** A case
the acceptance leaves open that the story's stated why settles is
taken as a call and listed at landing, grant or not, unless it is a
kind the grant keeps; it is written as a call no rule settled, its
`Rests on:` quoting the story's why, so the landing entry quotes it.
An answer majordomo sends marked as taken under the user's OK or taken
from the goals is written the same way, never as a ruling, so close-out files no agent answer as
the user's. The user asked
why such a question was raised when it was squarely in line with the
story (wf-bmqh, wf-5t4u; user picked this, ruling wf-cj8d). Untested
by eval.

**Every call taken without the user is listed where the landing
question is (wf-3srb).** A dispatcher writes each call it took, rule
settled or taken under the grant, to `calls.md` beside `questions.md`:
in full (`Impact:`, `Rests on:`, `Example:`, `Asked:`, `Why:`, a
`Checked:` line per option not taken, `Source: no rule, over <the
options it beat>`) when no rule settled it; when one did, the
`Checked:` lines and `Source: <file:line or bead id>, over <the
options it beat>`. A dispatch with no dispatcher writes
every call, rule-settled ones included, into its ledger in the same
layout and with the same `call` line, grant or not, so majordomo's
landing summary has them to quote and count. A rule-settled call is a
question that would otherwise reach the human and a recorded source
answered, never one of the always-asked kinds or a failing suite on
main; a memory settles only a question of fact, never scope, behaviour
or taste, and a memory that disagrees with a ruling is asked, since any
agent writes memories (the user: "agreed, between majordomo and
dispatcher and memory only settle facts"); and a ruling is only a user-ruling line, a brief's Rulings
entry not marked as taken under the grant, or a closed bead labelled
`ruling`, never a `call` line, because
a dispatcher loads neither majordomo nor worker.md where those
safeguards otherwise live; pacing and ordinary running are not calls. The `Land wf-X on
main?` entry names the path, quotes the calls no rule settled with all
their lines and names each rule-settled call by its heading and
`Source:` line, so the user sees what was decided for them before the
yes. The yes covers only a call so quoted or named, including one in
majordomo's landing summary and the rule-settled calls counted there:
"Raise the rulings" asks no separate agreement for it, and still asks
for any other. Majordomo files a follow-up for a call the user
overrules with the yes, and the yes still lands; close-out's follow-up
is for calls not shown. A ruling bead is trusted by convention only
(any agent can add the label; the user approved this 2026-11-20), is
never a `bd remember` (decision wf-n0xk), and two that disagree settle
nothing: the user ruled "ask, the goal is to then probably rework the
rulings so they're clearer", and the answer is a new ruling bead. Each entry has a ledger line beside it,
`<time> call <story id>: <question> - taken: <option> | source: <rule>`,
because "Raise the rulings" reads the ledger, not `calls.md`. The user:
"my fear overall is that I just accept what the agents say without
ever looking". Untested by eval.

**A call is headed with the decision, not the question (wf-cote).**
A `calls.md` entry's heading is `## <story id>: <the decision taken>`,
one rule that reads alone, in a decision title's form; under it, for a
call no rule settled, `Impact:`, `Rests on:` (a goal sentence quoted
verbatim with its story or epic, or `no goal sentence, the
recommendation only`), `Example:`, `Asked:`, `Why:`, a `Checked:` line
per option not taken and `Source: no rule, over <the options it beat>`.
No other heading sits inside an entry, so a folded file shows one line
per call. A goal sentence is one of the epic's or story's
description or acceptance. The layout is stated here as well as in
majordomo and worker.md because a dispatcher loads neither. The user:
"The heading should be the outcomes so I can quickly see what was
decided because that's what I care about, and what the impact of that
decision is intended to be", and "the sentence here should be in the
same format as the decision bead titles". Untested by eval.

**The implementer's report ends with what it assumed, left unchecked or
cut (wf-ejf).** `## Assumed, unchecked, cut` is the report's last
section; a missing section counts as `none`. The coordinator has an
assumed or unchecked item checked and asks for a cut item only when a
step that edits touches that file or output, by resuming the same
implementer; when the next step is a review (the usual one after DONE)
it carries the section into the reviewer's prompt and resumes nothing. Scouts and reviewers are deliberately out.
Untested by eval.

**Relayed frustration names the rule at fault, not the agent (wf-lq6).**
Fix rounds holds the same rule as majordomo's Briefing: quote the
rule at stake from the brief the agent actually holds (brief.md, fix-brief.md or
the reviewer's spawn prompt), say what to do about the work, ask how to
make sure the problem does not happen again (any kind of fix) without
applying it; the suggestion goes to the user before anything acts on it;
no brief rule means say so and propose one. It holds at any stage, Build
included. A reviewer drops a finding only under a rule its prompt
already holds; a rule the coordinator proposes goes to the user first,
and a `must` is never withdrawn this way (it goes up as a finding to
reject, with a recommendation). Nothing about the agent's care, effort or ability. Untested by
eval.

**Triage selects findings; not all are applied.** Order is spec, then
security, then quality. Every `must` is selected; a `should` is
selected when the finding or the code shows it occurs in normal use
or abuse, is a security issue, or shows a run or real data hitting it;
the rest is deferred with a reason in the story ledger and, when the
project's tracker is beads, on its below-bar collector. A `must` is
selected whatever the bar, since the reviewers' `must` criteria are
narrow (user ruling). The bar is set by the user so that an
agreed story is built without back-and-forth (user ruling); the
collector, one deferred bead labelled `review:below-bar` per project,
keeps what falls below it for a periodic triage. Its definition lives
in code-profile because dispatch ships to projects whose instructions
do not define it. The coordinator judges the bar from the finding and
the code, since the reviewer prompts do not ask for it. The
coordinator triages because findings are short and the judgement is
the coordinator's job. The user's CLAUDE.md says select findings,
because rounds converge on edge cases and an implementer handed twelve
findings fixes the easy nine. A `should` on a failure the project
records as accepted, or one needing several unlikely things to line up,
is deferred even when it would occur in normal use or abuse, unless
the project or story says it cannot accept it
(wf-vfoz, wf-mc0; ruling wf-4nid). Selection is by cost: the user said
"failures I've accepted are okay to be left out", on the understanding
that they are marked "in case that has to change later", so only a
recorded acceptance counts; the unlikely-things half needs none. A
security `should` is deferred only on a recorded acceptance, never as
unlikely, so a deferred security finding always has a record behind
it (user's pick, ruling wf-tk6f). There is no abuse carve-out. A
`must` is untouched. The
collector comment names the accepting record or the unlikely things, and
promotes the finding when that record changes (accepted) or a run or
data shows the things lining up (unlikely).

**Per story, spec review; per feature, quality once, and security when
the change gives it something to find.**
A story gets code checks and `bjornstack:reviewer-spec`, which asks
whether it delivered what it asked. After the epic's last story has
landed on the feature branch, over every dispatch that continued it
and follow-ups added to a chain included, one reviewer-quality and,
when its rule fits, one reviewer-security run over
`<recorded head>..<feature branch>`. A story with no epic gets the same
before main. Security is per feature, never per boundary story. A lens
over the whole diff sees what three per-story slices miss, with fewer
agents. CLAUDE.md tenets 2 and 3, per decision wf-jdc and epic wf-mid.

**The security review runs on new data, changed reach or high risk.**
The user said it took many tokens and rarely gave anything (bs-au40.4).
Of 20 past feature reviews 11 found nothing in round one, and 4 found a
`must`. Sorted by one reader from titles, diffs and ledgers, the rule
would have skipped about 9, with no `must` lost and two fixed `should`
findings lost. "Data" includes what a project or a program wrote: a
`must` came from a module path pasted into a linter config, so reading
requests alone is too narrow, and so is counting only data never read
before. Data shown in a new place on a page is left out to keep the
saving; the cost is that an unsafe display gets no look unless another
reason fits. High risk cites the model table's row, which changes for
another reason than this rule does. The coordinator reads no diff, so
the implementer's `## New data and reach` tells it what was built; the
section covers the whole story on every hand-back because each report
replaces the last. In doubt it runs, and a skip is told to the user at
landing, since a wrong skip is otherwise invisible. Checked by review,
and by one fresh haiku agent that decided ten example changes and two
fix rounds as meant; no eval run.

**A chain is one feature.** A dispatch's stories are one epic's, or a
single story with no epic. Requested stories that span several
features are not sent back: the coordinator tells the user each
feature is its own dispatch and asks which to run first.
The human's ruling, 2026-11-02: it removes cross-feature ordering,
waiting, and per-feature bookkeeping from the chain.

**A phased feature is dispatched one sub-epic at a time (bs-2mkn).** The
owner's rule makes each phase a sub-epic "dispatched and landed by
itself", so an epic with open sub-epics and no open story of its own is
not dispatched. One with an open feature branch and ledger still is, or
an epic holding both kinds, with its own stories built but not on main,
could never be continued or landed. Neither is a sub-epic while an epic
it is blocked by is open: a later phase's stories can carry
`ready:dispatch`, so dispatch is what holds them until the earlier
phase is closed; a deferred story keeps it unclosed. Both are checked
before readiness, and a dispatcher, with nobody to ask, stops before Set
up. Do not make either a readiness refusal: it takes off
`ready:dispatch`, which comes back only when story-definition has gone
through the phase again.

**An epic dispatched over several chains is one feature branch and one
ledger.** The branch is `<epic-id>-<short-summary-slug>` (a story with
no epic uses its own id), with no `feature/` prefix, and the ledger
directory takes the same name, so a later dispatch of the epic finds
both by the epic id and continues them instead of starting new ones. A
story the ledger records landed is not open, whatever its tracker
status, since landed stories stay claimed in the tracker until the
feature reaches main and the coordinator closes them. Otherwise its
tracker status decides: open, in progress, blocked or hooked is open;
any other, deferred included, is not. A sub-epic is never one of its
epic's stories, or an open one would hold up the feature review of
stories that do not need it (bs-2mkn). A deferred story holds no
feature review; landing closes only the stories that landed, leaves
the deferred ones and the epic unclosed, and asks whether to review
them now (bs-wmli).
A chain that ends with the feature unmerged (the week's pause, a
declined ruling) keeps the chain ledger's branch,
worktree, main head and landed stories at close-out, so the next dispatch
can continue, does not count the landed stories from 0, and the feature
review's main check has its reference. A chain that
finishes while its epic has open stories leaves the branch, worktree and
ledgers in place and is not closed out; the feature review and the
landing on main wait until the epic has no open story the ledger does
not record as landed. The epic's whole diff is then reviewed once, where
a review per chain would see only that chain's slice (observed on
wf-mid, whose feature review was run by hand). Shipping part of an epic
early is left to the user's hand. wf-5xw.

**The coordinator counts the feature record's stories anew on every
write.** A story another session reopened or deferred is then not missed,
and no last count has to be kept. `stories` is the landed stories plus
those still open and not turned down: the epic's, or for a story with no
epic, that story and those added to its chain, as the writer refuses more
stories done than stories.

**The chain's stories land on a feature branch; main takes the finished
feature.** The branch, `<feature-branch>`, is made from main in its own
worktree (a dispatcher's is the one it enters, see "A dispatcher works
in its own feature worktree"), never checked out in the main checkout. Each story's branch
starts from it and lands on it by fast-forward, so main does not move
until the feature is reviewed. Once every story of the epic has landed,
the feature review runs. Selected findings are a fix round on that
branch, given to one implementer spawned with a fix-round brief in
`.dispatch/<feature-name>/feature/` (the findings in place of the
story, the feature's worktree and branch `<feature-branch>`); its
`NEEDS_DECISION` or `BLOCKED` goes to the user as in Build, later rounds
resume it, and a failed resume follows wf-yiz. Each correction is `git
commit --fixup=<story sha>`, squashed in at once; a fix that adds
behaviour or proof no commit had is its own commit. The fix diff, the
tree diff from the head recorded before the round, is re-reviewed under
the Fix rounds limits. The feature review's triage, rounds and leftovers go in
the feature ledger; story findings stay in the story ledger. No story or
ticket is added; a fix worth tracking gets a comment on its story's
ticket. The stories' own implementers are not resumed for it: one agent
in one worktree owns the round. After a clean review any fixup left is
autosquashed on the feature branch (decision wf-irj), main takes it by
fast-forward, the head main took is checked against the head that
passed the test command, and the branch and worktree are removed. Review fixes then never become stories of their own, and
main holds only reviewed features. Main's head is recorded when the
branch is made, and the feature review diffs from it, so it sees only
the epic's own commits even when main moved between two dispatches of
the epic. Landing checks that the branch's head is the one the clean
review saw, squashes the fixups, rebases onto main if main moved, and
runs the test command on what the squash and the rebase left unproven
(`--tested`, below); a clean rebase with a passing run lands without
another review, since it changes no reviewed line. A rebase conflict
or a failing suite goes to the feature's implementer to fix, since the
coordinator edits no code; the feature review then runs again and
landing restarts from the top, so no step needs a resume point or a
head recorded mid-landing (the human, wf-5xw, after five reviews of a
step-resume design drew majors on its sequencing). Rebasing after the
squash means no fixup points at a rewritten commit. Main is checked
again before the fast-forward; a commit that reached main or the
branch another way stops landing. A squash conflict is aborted by
`squash-fixups`, so the branch is back at the reviewed head, and goes to
the feature's implementer like a rebase conflict: it squashes and
resolves, the feature review runs again on the result, so no
unreviewed resolution reaches main, and landing restarts from the top.
The user is asked nothing: resolving a conflict is the implementer's
work and needs no decision of theirs (wf-2st).
Close-out names a feature left unmerged (a parked story, the feature
review open, an unfixed squash conflict or rebase at landing, the
week's pause) by its branch, and its branch and worktree stay; picking
it up later is a new dispatch the user starts. The chain ends when the
feature has reached main, when the week's pause closes it, or when the
user says they will not rule now on one of: the parked stories; the
feature fix round's `NEEDS_DECISION`, `BLOCKED`, round-five leftovers
or failed resume (a failed resume waits for the user, per wf-yiz), a
landing fix included. Story wf-mid.3.

**A feature's stories and its epic close when the feature reaches
main.** After main's head is checked at landing, the coordinator
closes every story of the epic and then the epic in the project's
tracker, the way the project's instructions say, each with a reason
naming main's new head. Closing only after that check means a failing
merge leaves every bead in progress, so the tracker says done only for
what main holds; closing a story when it lands on the feature branch
would mark done code main does not have. A close the tracker refuses
goes to the chain ledger and the final report as open, keeps the epic
open, and does not stop landing, since main already holds the
feature. A project with no tracker gets no close. This
replaces leaving ticket closing to the user, under which landed
stories stayed open after the feature reached main. The human's
ruling, 2026-11-03. wf-e4h.

**The feature's epic closes with its last sub-epic (bs-2mkn).** Without
it, a finished feature stays open in the tracker. An epic with an
unclosed sub-epic stays open too when its own stories land, since it has
work left. The feature's epic closes only when every child is a closed
sub-epic, so a feature with a deferred phase and a long-running epic
with stories of its own stay open. A feature whose next phase is not
filed yet closes too, and is reopened when that phase is filed.

**A story's implementer gets its own isolated worktree (wf-r03q.2).**
The coordinator spawns each story's
implementer with worktree isolation, so Claude Code makes a worktree
(`.claude/worktrees/agent-<id>`, branch `worktree-agent-<id>`) for it,
and the commits of the implementer, its test-writer and its green agent
pass inside the sandbox; a plain `git worktree add` by another session
fails on `git add` there, and a story worktree made that way cost a
retry outside the sandbox for each commit. The brief has no worktree
path before the spawn: its Worktree line says to work in the
implementer's own worktree, its Base line names the feature branch's
head, and the Agent result's path and branch go in the story ledger
with the Base. The harness's worktrees start at the remote's main
unless the setting `worktree.baseRef` is `head`, so the implementer's
first git step compares HEAD with Base and runs `git reset --hard`
only when they differ; a refused reset is `BLOCKED` with git's message.
The coordinator runs no git inside a story worktree (no `cd`, no `git
-C`, which the harness refuses from an isolated session); it reads the
report and ledger there with the Read tool and cleans up with the
script's one call (Land a story). In the user's own session the feature's
worktree stays the coordinator's, made from main with `git worktree
add` under `.claude/worktrees/` (`feature-<feature-branch>`); a
dispatcher's is its own (next entry). Evidence:
spike notes in tmp/judgement-review-2026-11/ (spike-worktree-flow.md,
spike2-part1.md), inferred from them, not run from a dispatcher.

**A dispatcher works in its own feature worktree (wf-r03q.4).** Its
merges and rebases pass inside the sandbox only in a worktree
that its own session made or entered through Claude Code, so it
enters one instead of making a plain `git worktree add` one: `EnterWorktree` with `name` `<feature-name>` for a new
feature (`.claude/worktrees/<feature-name>`, branch
`worktree-<feature-name>`, the prefix Claude Code adds and wf-yhv
keeps), and with `path` to adopt the one its ledger names or the one it
finds by the epic id. The user: "I do want this built because I want to
remove the retries so things run smoother. I want the process to be
made clear and explicit."; "ok" that a dispatcher's files live in its
feature worktree, read through the status script; "ok" to keep Claude
Code's branch names; on restarts, approvals should be clear "so I don't
get asked to re-approve this when we come back to work later". The
worktree is entered before any file is written, so Set up step 1 and
Build step 1 swap order for a dispatcher: the ledger directory is made
in the worktree, and the one write outside it is the `.dispatch/` line
appended to `.git/info/exclude`. Majordomo launches with `--settings
'{"worktree":{"baseRef":"head"}}'` so a story's isolated worktree
starts at the feature worktree's head; `claude respawn` takes no
settings, so a restored dispatcher has none, and the Base line's
compare-and-reset keeps the base right. A new worktree's head is
compared with local main (M) and reset only when they differ, in case
`EnterWorktree` does not honour the setting; a refused reset is
`failed` with git's message. A ledger path outside `.claude/worktrees/`
is a dispatch started before this rule and is continued from the main
checkout as before. A dispatcher runs every git command as one plain
command in its own worktree, since the harness refuses `cd ...; git`
and `git -C <main checkout>` from a pinned session; so Build step 2's
main-checkout check is majordomo's, run before it starts or restores a
dispatcher (user: "majordomo does checks on main"), and the user's own
session keeps the per-story check ("dispatch in main session stays on
main is good and then worktrees that merge to main, push as before
where I approve"). The feature worktree's removal after main landed is
described in the next entry.
Evidence: spike2-part1.md steps 1, 2, 5
and 6, spike2-part2.md steps 2 to 7, inferred from them, not run
through a real dispatch.

**A dispatcher leaves its feature worktree's removal to the coordinator
(wf-r03q.5, wf-ln1x.2).** After Closing out has deleted the ledger
directory, the dispatcher writes `cleanup-landed worktree-<feature-name>`
(this skill's script, by absolute path) as a cleanup line in the final
report, and the coordinator runs it. The user: "I do want this built
because I want to remove the retries so things run smoother. I want the
process to be made clear and explicit." The script refuses to remove the
worktree it runs from (exit 2), and a dispatcher stands in its feature
worktree, so it cannot remove its own; a line for the coordinator is the
only way the removal is one call. Only a dispatcher in its
feature worktree writes the line; an old-style one at the project root
cleans up in Land the feature step 8. A feature that has not reached main
gets no line.

**A denied permission-list widening goes up, never around
(wf-0hw; wf-r03q.2).** The auto-mode classifier judges an agent's own
transcript, so a ruling quoted in a brief does not clear the edit for
the agent; and a denial is usually right, so no agent retries or
routes around it. The implementer returns `BLOCKED` with the exact
change. The coordinator applies none: it edits no file in a story
worktree, which its implementer owns. A widening goes to the user with the exact change,
allowed by the brief or the user's rulings or not, and the user
applies it (a `questions.md` entry in a dispatcher, a message in the
user's own session); the story waits as a parked one does. Once the
user says it is applied, the implementer is resumed to commit it and
the story is reviewed and landed through the normal flow. Evidence:
wf-07w.1's ALLOWED_TOOLS edit was denied twice with the ruling in the
brief and went through at once from the session; the user ruled the
rest.

**The user's uncommitted changes are raised before a story starts
(wf-1mu.2).** Before each story's implementer is spawned, the coordinator
lists the main checkout's uncommitted changes. One under the story's
directories (its areas' directories where the project maps them, else
those of its brief's Entry point and Existing patterns paths) goes to
the user, and the story waits as a parked one does while independent
stories run. Any other is told in one line and the story starts. The
coordinator never commits, stashes or discards them: they are the
user's work. An overlap found only at review or landing costs a
rebase: in wf-jd3 uncommitted eval edits overlapped a bulk reformat. A
dispatcher runs none of this: the harness refuses its `git status` in
the main checkout, so majordomo runs it before it starts or restores a
dispatcher (wf-r03q.4).

**The coordinator claims a story when its brief is ready, and holds
all tracker state (wf-qxy).** Right before spawning the story's
implementer, the coordinator claims the story the way the project's instructions say
to start work and records the claim in the story ledger, so the tracker
shows what is in progress; a project that names no tracker or start
step gets no claim. A refused claim goes to the user and the story
waits as a parked one does. The brief tells the implementer to
claim, close or update nothing in the tracker, and carries the story's
constraints and the project decisions for its areas, so the
implementer has no reason to read the tracker or follow the project's
start-work step a second time. In a beads
project the brief also carries a Memories line, `bd memories
<keyword>` with the coordinator's keyword for the story's subject,
because an implementer gets no bd memories and could not otherwise
run the check that a question the project's record settles is not
asked; a project without beads gets no such line. A Rulings line
beside it carries the search for the user's ruling beads
(`--label asked:<category>`, the category written in by the
coordinator), for the same reason. In the wf-cqu and wf-49j dispatches
briefs told implementers not to claim, the coordinator never claimed,
and stories went from open to closed.

**Implementer commits in its worktree; coordinator merges.** The user
prefers worktrees and wants the coordinator to merge as work finishes.
Commit-style is preloaded into the implementer so each commit follows
it. Every brief, a feature fix round's included, has a Commits line
telling the implementer to commit to its branch freely, without
asking, unless the project's instructions say otherwise (decision
wf-lhp): a branch commit changes nothing anyone sees until it lands,
so asking costs a round trip (wf-jd3, wf-1mu.1), while a project
whose instructions speak to commits, even branch commits, keeps its
rule. Such a project's implementer stops before each commit and
dispatch has no relay for it; that waits until real use shows the
case (tenet 5). Merging stays the coordinator's, and landing on main
follows the project's instructions, which a dispatch request can sign
off up front. Landing a story is the implementer, told "land onto <feature
branch>", rebasing onto it with the test command run only on what the rebase
left unproven (`rebase-and-exec-per-commit --tested`; it has already
squashed each fixup),
then the coordinator fast-forwarding it there and removing the story's
worktree and branch. A conflict or failing commit at that rebase
leaves the branch at its head before it and goes back as a fix round's
findings; the feature branch does not move, and the user is asked
nothing. Landing a feature is check the reviewed head, squash, run
the test command on every commit the same way (feature landing runs
`<dispatch skill dir>/script/rebase-and-exec-per-commit`, our own wrapper that runs git where
the harness guard cannot see it, decision wf-irj; it aborts on a failing
commit or a conflict, refuses input it cannot act on with exit 2, and
exits 4 when git exits 0 without running the command on every commit,
as git 2.53 does in the sandbox when it cannot create its rebase
state; counting the "passed" lines against the commits catches it),
rebase onto main if it moved (again with the test command, in both runs only where
the rebase left commits unproven: `--tested <the head checked>` runs it on every
commit when a commit's patch id or the commit count changed, once on the new
head when only the head moved, and not at all when nothing moved; a feature
landing is not followed by another full run), fast-forward merge, check
that main took the head that passed, then remove the feature's worktree. The
per-commit run proves every commit passed on some base, so a squash
that left a broken commit mid-history is caught before main (user ruling).
On the landed base only the head is proven when no commit changed, so git
bisect may meet a commit that was never run there (tenet 3). With nothing to
replay, `git rebase --exec` rewrites no commit (see Sources); a
failing commit goes back as a fix round like a conflict.

**A story is one behaviour commit; later layers are fixups, squashed at
once.** The implementer's first red-green pass makes the story's
behaviour commit and each later layer's pass is a fixup to it, squashed
in as soon as it is made, so the story leaves one behaviour commit plus
any structural commit. A later layer of the same story is part of that
change, not a "new change" in the sense of commit-style's correction
rule, which is why its pass is a fixup though it adds tests and files;
the ground is commit-style Scope. A story aims for one commit: at most one structural and one
behavioural. In the
user's words: "if you need more than 2 (behavior/structure) then it's
likely too large a step". The implementer works hard to find the cut
that makes it two. A further commit is accepted only when every other
cut is too much work, which is rare and the bar is high. Three cases
are examples that clear it, not a closed list: a later refactor of
the story's new code that also touches old code (it fits neither
commit); two behaviours on separate paths with separate tests (a
story-slicing miss); a file move that must be its own commit so git
shows it as a move and cannot fold into an unrelated structural
commit. The user on these cases: "these cases I all find as
acceptable reasons ... so if that's the bar then we won't have
issues", and (wf-dks5): "the 3 cases aren't exhaustive, they're
examples of what is allowed" / "because the point is that we strive
to avoid more than 2 but will accept them when it's too much work to
do anything else, but it's rare and the bar is high". The run never
stops on commit shape. The story lands as it is: the
implementer returns `DONE_WITH_CONCERNS` with the concern line "more
than one commit of a kind (structural or behavioural): <the
commits>" and the reason any other cut was too much work, a listed
example or its own, and the coordinator writes it to the
chain ledger, lands the story as usual and lists it, with its
commits, in the final report. Nothing is asked, grant or not. A
commit with no ledger line is classified by its diff and noted, not a
stop, for the same reason. The user's ruling
(wf-r03q.6, 2026-11-23): "as long as it's rare I'd rather the split
just happens and is reported in the end so we cna decide what to do. I
don't want an overnight run to be stopped because a clean cut for a
git commit couldn't be found", and "the whole point is *still* that it
should be exceedingly rare". Before every DONE the implementer counts
`git log <H>..HEAD`, leaving out `fixup! ` subjects and classifying
the rest by its ledger lines (structural or behavioural, keyed by
subject, which survives a squash). H is the latest base the ledger
records, not the first: after a landing failure or a fork the story
is rebased onto a moved feature branch, and the first base would
count other stories' landed commits, which have no ledger line.
Feature fix rounds have no `Base:` and are not counted. The count
does not run at "land onto <branch>": the rebase adds or removes no
commit, and it ran before the earlier DONE.
A refactor of code that landed before the story is the structural commit.
There is no fixed order between it and the behaviour commit. The user
(T101): "I don't care if the behavioral or structural commit comes
first, I just care about them being different." And, as the rule for
the implementer: "I don't mind encouraging to look for the structural
change first and then look for the business change, but I don't care
which goes first." So the implementer looks for a structural change
before the behaviour change and makes it first when it sees one, and
never reorders: a reorder needs `git rebase -i` with a program as
sequence editor, which the harness refuses from a worktree-isolated
agent. A later refactor of such code is a fixup to the structural
commit. A refactor of the story's own unlanded code is a fixup to the
behaviour commit: "for unlanded code just squash it, the intention is
that it's as clean as possible for the human when they do see it". The
user's ruling: "I don't want a commit per layer" (commit-style Scope,
decision wf-njm, whose Decision and commit-style Scope carry the
unlanded-refactor exception in the wording the user approved).
Rebuilding from git after a compaction still works: the ledger holds the
head recorded before each squash.

**Fixups are squashed as soon as they are made.** The user: "a fixup
always moves to the targeted commit and then is amended into that
commit ... it should fold it into the commit that the change came
from", and when a behaviour concern needs both the behaviour and the
structural commit changed, "that's where it's best if the commit is
squashed as soon as it is created so it can be fixed knowing what needs
to happen and with fewer other things in the way". Confirmed as "yes,
squash immediately, I never understood why there was a push to only
squash after landing". So an implementer squashes each fixup into the
commit it changes by commit-style's "Squashing the fixups" right away,
in a build pass and in a fix round alike, with the story's base
(<onto>, as implementer.md defines it) as the base (commit-style's merge-base with main would
replay the whole feature branch), and when that breaks an earlier
commit it fixes both places then. Commits keep their order, so the fix
goes inside the earlier commit's own code and the later commit is
adjusted to still apply. The implementer runs
`rebase-and-exec-per-commit` after each squash, since a break in an
earlier commit shows only there. No commit is moved at landing.
Reviewers of a fix round get the tree diff from the head the
coordinator recorded before the round, since the squash leaves that
head out of the history and a log range would not show the fix. The
per-commit test at landing (`rebase-and-exec-per-commit`) stays as the
check that every commit passes. A fix that adds behaviour or proof no commit had, in
a feature's fix round, is its own commit. A conflict at landing
stops per commit-style and goes back to the implementer as a fix round,
because the coordinator does not fix code. The mechanics are
commit-style's; dispatch says only who and when. Decision wf-irj.

**A story's fix round is checked against the decisions and tenets
before it starts.** The coordinator runs `script/context --area` for
the story's areas and checks each selected finding and each call it
took since the last round against the printed decisions and the
CLAUDE.md tenets. One that would change or waive either goes to the
user as a `technical` question with a `Missed by:` line, and that
story's round waits; under the grant it is asked, as something that
contradicts what was agreed, so the grant's kept list needs no new
entry. Everything else stays decided and told, because the user wants
fewer questions while building. Evidence: in the wf-z6wn dispatch a
coordinator's ruling needed approved text changed, and the clash
surfaced a round late. `Missed by:` names the step that let the clash
through, so the setup can be improved (user ruling). Before
dispatching gets no such check: "it'd be wasteful" (user ruling). The
feature's fix round is not checked; the story text does not ask for
it.

**A failed resume is stated once, in Fix rounds.** The coordinator
spawns no replacement, tells the user which story or the feature's
fix round could not be resumed, and that story or the feature waits
(decision wf-yiz). Feature review refers to it. Its two exceptions,
an implementer lost when a dispatcher's session stopped and one whose
worktree is gone before its first commit, are stated in Running as a
dispatcher and in Build, and pointed to from Fix rounds.

**An implementer whose worktree is gone before its first commit is
replaced, not resumed.** Claude Code deletes an isolated worktree and
its branch when the agent ends with no changes, so an implementer that
stops at `NEEDS_DECISION` or `BLOCKED` before committing loses both. A
resume then runs in the coordinator's worktree and comes back
`BLOCKED` (wf-sbia, seen in the wf-5ljr dispatch). So before such a
resume the coordinator looks for the worktree in `git worktree list`;
when it is gone and the story branch is gone or has no commit past the
base, it runs Build steps 3 and 4 again on the same `brief.md` with
its Rulings, and writes one chain-ledger line. Nothing is lost: there
was no commit and nothing uncommitted to keep. A branch that still has
a commit is a failed resume, since its work would be dropped. This is
decision wf-yiz's second exception, in a dispatcher and in the user's
own session alike, and it is the second way, beside Fork a fresh
implementer, that a story gets a fresh implementer. A missing branch
counts as no commit because the harness removes the branch with the
worktree; the observed run had no branch left to read.

**An agent past 200,000 tokens is replaced at the round boundary, not
resumed.** Before a fix round or a re-review, the coordinator reads the
last completion notice of the agent it would resume; past 200,000
tokens a fresh agent of the same role takes the round. A fresh
story implementer is forked from the story's branch (next paragraph); a
fresh feature implementer gets `fix-brief.md` beside the feature ledger
and works in the feature's worktree, as the feature's fix round
always did. A ledger with no line for the round's findings is first settled by one resume, so the fresh agent
starts from a complete record; that resume failing is a failed resume
(wf-yiz), and no fresh agent is spawned. At round four the fresh
implementer starts on the raised model. A fresh reviewer gets what its
first run had, the fix diff, and the round's selected findings. The
count is the one size the coordinator sees, and resumed context only
grows (an implementer reached about 184k over three rounds in wf-7ad).
Decision wf-dkf; story wf-egq.

**A fresh story implementer is forked from the story's branch, in a
worktree of its own.** A non-isolated agent from a worktree-pinned
dispatcher is refused git in another worktree, so the old design (a
fresh implementer working in the old worktree) cannot run in the sandbox
(wf-r03q.3 spike). The fork is one procedure, Fork a fresh implementer,
for three ways a story gets a fresh implementer: past 200,000
tokens at a fix round, past 200,000 tokens at a land, and a dispatcher's
lost implementer. A worktree gone before the first commit has nothing
to fork and reruns Build instead. The coordinator copies the old
worktree's ledger into the story's directory, keeps the old
implementer's last report there as `report-<agentId>.md`, and spawns
the fresh implementer with isolation and `Base: <old head>`; the
existing Base rule is the fork step, so there is no separate reset.
Past 200,000 tokens the old implementer is first resumed once to commit
whatever it left uncommitted as one `wip` commit; that commit, not a
refused remove, is how "its work committed" (wf-dkf) is established,
since the harness refuses `git -C` at another worktree and the
coordinator runs no `git status` there. The fresh implementer undoes
the `wip` commit with `git reset HEAD~` at its first start and finishes
the changes as its own, and the round's recorded head is the `wip`
commit's parent so the review shows them. A `wip` head at a land is
therefore a fix round, tested and reviewed before it lands (the
owner's ruling: "it would have to validate that it's working using
tests and review"). The old worktree is not removed at the fork: a
sandbox denial of that remove stopped a chain at the 200,000-token
limit with all work committed, which the owner called "this holdup is
unacceptable" (bs-p37r). Its remove is a cleanup line, run at landing
before B1 is deleted, since git would delete a branch a worktree still
holds; the story ledger alone records which branch is current. The
restart case keeps the remove with no `--force` as its proof of
"the worktree has no uncommitted changes" (wf-yiz): the old agent is
gone and cannot commit, so a lock or any refusal there waits for the
user. The copy comes first because the remove deletes ignored files. The fresh implementer
squashes onto the story's base (<onto>, as implementer.md defines it:
the Worktree line's `onto`, or the head a resume message gives after a
landing failure), not onto its Base, which is the old head. The story branch is then the fresh one,
the old branch is deleted at landing once its head is confirmed to be
the recorded start, and the story ledger holds both ledgers in order.
Stories only; a feature's fix round keeps its non-isolated fresh
implementer in the feature worktree.

**The implementer waits for its agents' completion notices; a
hand-back with no status is resumed, and a second in a row fails.** The Agent tool runs every
child in the background whatever the call asks for, so an implementer
that returned while its test-writer, green or arbiter ran handed back
mid-story (wf-j4n). The harness notifies a parent only when a child
stops with no live child of its own, so ending a turn while children
run is a wait, not a return; the implementer text says so, makes
every stop wait for running children, and makes a resumed implementer
rebuild its state, since children from before the resume send it
nothing. A hand-back with no status line is not a finish: the
coordinator resumes it with the same rebuild instruction, and a
second one in a row is a failed resume under wf-yiz (wf-zo2). The
count is by status line, not ledger entries or tool counts, because
the coordinator sees the status line directly and writes to the
story ledger itself.

**Ledger at `.dispatch/<feature-name>/`, one subdirectory per story
and `feature/` for the feature review, excluded via
`.git/info/exclude`.** A single story is a chain of one. `feature/` has
a fixed name because a ledger has one feature; a story slug is never
`feature` or the feature's name, so neither the ledger
directory nor the story's branch collides. The directory is at the
project root in the user's own session and in the feature worktree for
a dispatcher, which cannot write the project root.
The ledger survives compaction and is readable from the worktree by
absolute path. A dispatcher's ledger sits under
`.claude/worktrees/<name>/`; the `.dispatch/` exclude line keeps it out
of git.

**An implementer writes its ledger in its worktree's `.dispatch/` and
hands its report back; the coordinator writes the report to
`report.md` in the story's directory (wf-8jpb).** The harness refuses
a subagent's write of a report file ("Subagents should return
findings as text"), so the report travels in the hand-back. It was
refused in the main checkout in wf-ht0 (also wf-07w, wf-5gs), and in
the worktree's own `.dispatch/` in wf-dylq, wf-5ljr, wf-nn6i and every
story of wf-h752, while the ledger write beside it went through. The
user, on the reports: "write the reports, that's always supposed to
happen right?" A coordinator-written `report.md` meets that, so the
implementer writes no report file, there is no fallback write, and
nothing looks the report up in a transcript. The coordinator writes
each hand-back's report before any reviewer is spawned, so the
reviewers get a path, and a fix round's goes to `feature/report.md`.
Before removing a worktree it appends the worktree ledger after its
own lines, never overwriting them, and records the append in one line
so a step repeated after compaction does not append twice. The
feature review and close-out read the story directories, since the
story worktrees are gone by then. The `.git/info/exclude` entry
`.dispatch/` covers every worktree, since worktrees share it. A
refused ledger write is `BLOCKED` naming the path, as wf-0hw's rule
says.

**Model and effort chosen per spawn, defaults in the agent
definitions.** Sonnet medium for the producers, opus high for arbiter
and reviewers. The coordinator overrides by situation: haiku for a
mechanical change; fable at xhigh for the story's reviewer-spec and
the feature's quality and security reviewers on auth, money,
deletion, or other users' data; opus for the implementer at round
four; xhigh for the arbiter on a story with a long epic. The arbiter
is never weaker than its default. Rule from bjornstack's layer
reviews: pick model and effort by what the role needs.

**Security is an unsourced lens.** bjornstack has no security
dimension; the closest material is scrub-on-entry and the sanitised-
errors line in the outside-in loop. The user asked for the angle. The
lens is written from general boundary reasoning.

**Rulings are raised at close-out, not recorded as they happen.**
During the work only the ledger is written, one line per ruling with
its category and the options put. At close-out every decision an
agent made (arbiter rulings, triage, dropped approaches) and every
ruling the user gave during the work (on a packet, on leftover
findings, on a disputed finding) are listed in the final report. An
agent's ruling gets a suggested record (story decision, project
decision, or none) and asks for agreement; nothing reaches the
project's record before the user's reply confirms it. The user's own
ruling needs neither: in a project with beads it is recorded then as
a closed bead labelled `ruling` and `asked:<category>`, the report
lists its id and proposes no record (the user: "I feel I am answering
too many questions right now, where the agent's suggestion is already
aligned with me most of the time"). Never recorded this way: a call
an agent took, an entry taken under the grant, a landing yes with or
without an amendment (feedback's capture files the amendment), an
answer to a cleanup ask (bs-18ok), an agent's ruling the user only agreed to (user approved 2026-11-20). A
bead the tracker refuses is listed in full and not retried (tenet 4,
following the refused-close pattern). User text reaches bd through a file, never the shell: the description is written to the scratchpad with the Write tool and passed as `--body-file`; only the title goes on the command line, through a quoted heredoc (as feedback does). The user's
rulings are written to the chain ledger when made, because the brief
that also holds them dies with `.dispatch/`; a chain stop for parked
packets is therefore not a chain end, and the ledgers wait for the
user to rule or decline. Forced by the first real run, which wrote
statuses to the project tracker as it went and left entries that were
noise historically, and by a `NEEDS_DECISION` ruling that survived
close-out only because an agent happened to restate it.

**Ledgers are deleted at close-out after promotion.** They are scratch
state for one delivery. Before deletion the coordinator keeps only
entries that change later work and writes each as the generic rule
with the incident as one line of evidence, because entries written as
the incident proved impossible to generalise from. Where the cause is
fixable the report names where the fix belongs. The user asked for
both: learnings reused, ledgers gone after delivery.

**Chains run serially and park on questions.** Several stories in one
dispatch run in dependency order, each landing on the feature branch
before the next starts. A `NEEDS_DECISION` parks the story and its
dependents; independent stories continue; the chain stops when
nothing runnable is left and reports every packet at once. The user's
first real use was exactly this: stories that were not
parallelisable, dispatched together to keep the main session small.

**A story added mid-chain waits for the user's go, unless the user's
answer created it.** A story the dispatch request did not name is filed
and briefed. One an answer of the user's own created (an option they
picked or words they wrote, never a call) starts at once, and its full
text, what the brief adds and any acceptance line an
implementer would have to interpret come with the landing ask
(`Land wf-X on main?`, put in the user's own session too, before the
fast-forward, when the chain holds such a story or the request holds
the merge back; otherwise the dispatch request's sign-off of the
landing steps is the approval), so landing still needs the user's yes
and an unread story never reaches main. There, a "not now" ends the
chain with the feature unmerged, and main moving while the yes is
pending redoes landing steps 1-4 on the yes, as a dispatcher's Land
request does. The owner: "build bead: the story starts at once, and
you still read its text before it lands on main" (bs-fu6t).
Any other, a small structural story included, is shown to the user in
the same way at filing and waits for their go: an answer approves the
direction, not the text, and no answer of the user's created this one.
Only it and its dependents wait; independent stories keep running, and
it is not shown again when the chain stops. A land-and-file follow-up
does not join the chain, since land and file means later work. It is filed outside the
epic, linked as discovered from it, because land and file means the
feature lands, and an open child would hold the feature review (the
human, wf-5xw). Forced by wf-5gs.17 (wf-wcz).

**Pacing lives in the skill, driven by a script, fed by the status
line.** The usage window is readable nowhere but the status line's
stdin JSON, so a status line command writes `~/.claude/usage.json` and
`script/pace.sh` turns it into one of OFF, CONTINUE, PAUSE, or
PAUSE_WEEK. A script rather than prose because the rule has edges (a
stale file, a window dropped after its reset, the weekly window) that
prose gets wrong under compaction and a script gets right every time,
and because it can be tested with fake files. Not a hook: hooks see no
usage data and could only block, not schedule a resume. Not memory:
the coordinator must not have to remember a number. The gate runs
before every spawn and before each story starts, because within one
story the spends are the spawns. Default 95 at the user's request; a
spawn allowed just under it can still use more than the remaining
slice, which the user accepts. Wake-up is a one-shot session cron at
the reset plus a minute, with a background sleep as fallback; neither
survives closing the terminal, and the ledger is the recovery. The
coordinator, in a dispatch not run as a dispatcher, is the session
the human talks to, never a subagent (decision wf-jdc), so the
wake-up it schedules fires where it is needed.

**The skill knows almost nothing about beads.** Where an agent's
rulings and findings land is the project's decision, found in the
project's instructions. The one fixed use is the user's own rulings,
recorded as ruling beads in a project with `.beads/`, so a later
question can be searched against them. The constant is that decisions
flow to the human.

**Cleanup of landed work is one script, approved once a session
(wf-ln1x.2, bs-18ok).** Every cleanup of work provably landed runs through
`script/cleanup-landed` (wf-ln1x.1): Land a story step 3 with `--into
<feature branch> <story branch>`, Land the feature step 8 with the
feature branch, majordomo's landed worker with its branch, a
dispatcher's own feature worktree as a cleanup line for the coordinator.
The user: "my problem is that I keep being asked to repeat that I want
cleanup to happen, when I give my approval just make it happen instead of
reasking 3 times", and "*no* git refusals because the cleanup has to run
outside the sandbox are allowed, I don't want to ever see them again when
I've said 'land the plane' and cleanup. ... anything that has landed and
provably is on main can be cleaned up and it will be". Their earlier
picks, "t3: a, this sounds good" and "t13: sure" (a settings entry, no
ask or prompt), are replaced by their steer, "if you need to explicit
approval to do an action ask for that rather than asking me to run
commands and only show the command if I ask for it", and their pick:
"The session asks one yes, then runs the cleanup through the permission
prompt." So cleanup follows tenet 6's retry through the permission
prompt, after one yes a session, with "land the plane" counting as the
yes.

What guards it is the script's proof, read before any write: the
branch's head is an ancestor of the target (`--into`), or of main, or
rebased or squashed onto main; it never forces, deletes with
`git update-ref -d` on the sha it proved, and unlocks only a lock whose
pid is gone. So the "land the plane" check weighs neither a worktree
path nor a branch's name: it checks only the form. A line passes only as the
script's own absolute path with an optional `--into <branch>` and branch
operands, the B1 `git update-ref -d` form (B1 matching
`worktree-agent-[0-9a-f]+`, checked out nowhere, S1 a 40-hex sha), or
`git worktree prune`; every operand matches `[A-Za-z0-9._/-]+`, does not
start with `-` and holds no `..`. A forged line can name only a branch the
script proves landed. Open risk, not accepted: a branch with no commits
of its own, such as another session's freshly made feature worktree, is
an ancestor of main and counts as proven, and git does not lock a
worktree made with `git worktree add -b`, so a forged line could remove
it with its ignored files. The user, asked about it: "yes to suggestion,
it's probably someone elses so don't remove it." Follow-up wf-95h7 (keep
a worktree that holds ignored files out of cleanup-landed unless told to
remove it) covers it. Accepted risk: the script, run outside the
sandbox, executes what the repo's git config tells git to run (it needs
write access to `.git/worktrees/<name>/` or the repo config). The user,
asked about it: "a" (ruling bead wf-orfh). The check names the script's path,
since a ledger a worktree agent wrote could name another file called
`cleanup-landed`.

Outcomes: `removed` and `gone` pass silently; `in-use` is a cleanup line
tried again at "land the plane" and goes to the user once if still in
use; `unproven`, `refused` and exit 2 go to the user once with the
script's output and the same call is not retried in the session (a
retry cannot change the proof). Any version folder of this
skill's script passes the check, since a line a dispatcher wrote under
one plugin version is run by a coordinator on another. A `blocked` line
(the script's own probe found a directory it must write unwritable, as
the sandbox leaves it) is a blocked call, never put to the user as a
refusal. A call is one `--into` per call: all
feature branches in one call with none, one call per feature for its
story branches. At "land the plane" every cleanup line runs without `--into` (the user's
ruling, wf-pydy), so it is proven against main, the check applies to the
line as run, and a story not on main comes back `unproven` and is asked
once. A fork's remove in its restart case
(Fork a fresh implementer) stays out of this: a failed resume, with no
retry, since the fresh implementer needs W1 gone. B1's
`git update-ref -d`, a past-200,000-token fork's bare `git worktree
remove <W1>` and the bare `git worktree prune` line stay out of the
script too, as cleanup lines of their own.

A dispatcher runs the script itself and writes a blocked call as a
cleanup line in its final report, with no settings text. A coordinator
in the user's session retries a blocked call once outside the sandbox
through the permission prompt, after one yes a session: "land the
plane", or a yes to an earlier cleanup ask, is that yes; otherwise the
first blocked call after a landing is approved asks it, showing no
command. A no, or a blocked call before any landing is approved, leaves
a cleanup line and gives the user no command to run. Where
`Land wf-X on main?` is put (bs-fu6t), only the yes to it approves a
landing; elsewhere any landing the user approved counts, such as a
dispatch request that signs off the landing steps up front, as
majordomo's agreed design has a coordinated one do.
The Settings,
once section tells the user the entries for the other helpers, as
rex-review's does: `{"permissions":{"allow":["Bash(<dispatch
scripts>/save-diff *)", ...]}}`, with the real paths filled in when
shown. The allow list has one entry per helper that takes no shell
command, by name: save-diff, fast-forward, squash-fixups, make-ledger,
write-record and list-records. A new helper needs its own line.
rebase-and-exec-per-commit has none and still prompts, because it runs
a command; usage-tee.sh and pace.sh are not called bare. It is shown
when a call to any script in the two script folders other than
cleanup-landed is blocked or prompts, and such a call gets no cleanup
line. A permission rule matches only when nothing is chained to a
call, so every call is bare. The script's probe writes nothing and
prints `blocked` when it cannot write, so a worker's worktree is never
half-deleted (wf-ah7). The text never edits settings.

**Agents open with the facts of their job.** Each file in
workflow/agents/ states in its opening paragraph that the agent does
one thread of work and may be continued, that its brief is its whole
context, who lands its work (or that it changes nothing), who reads
it, and in one sentence what the role's work enables. The human wants
to work with agents the way they work with humans, so a new hire's
orientation is the model (Counting House, wf-gfz). The enabling
sentence names no target and no individual agent. (wf-b6o)

**Dispatcher mode is marked by a trailing `as dispatcher`.** The
session is a background session started by majordomo, one per epic,
with no human in it. The marker is a suffix, not a story argument,
because the argument is otherwise an epic id; it tells the same skill it
runs with no human present, so every other dispatch is unchanged.

**The dispatcher keeps `status` and `questions.md` in the ledger
directory, so majordomo answers from files instead of the dispatcher's
context.** `status` is rewritten whole on every change to any field, so
it never shows a state the chain has left; `questions.md` exists only
while a question is open. Everything dispatch would put to the user is an
entry instead of a message and is not kept in the ledger too, and the
only push is the one-line count notice (a failed send writes `failed`
with an entry, no workaround), so a status question never needs the
ledger. An answer is recorded in the chain ledger before its entry is
removed, so a crash between the two cannot lose the ruling. SKILL.md has
the formats and the order; majordomo's `references/dispatch-contract.md`
records the files and messages majordomo relies on, and changes with
them.

**One general rule covers every stop but a wait on other work.** Only
`running`, `ready to land`, the two pauses, `waiting on other work` and
`failed` (`BLOCKED` or a broken environment, with the reason as an
entry) are specified; every other stop writes `waiting on the human` and
asks nothing in the session. A `PAUSE` schedules its own
wake-up, since a wake-up fires only in the session that scheduled it,
and writes `failed` with an entry if it cannot; a `PAUSE_WEEK` schedules
nothing. Enumerating dispatch's tell-the-user sites would re-specify its
stop rules (see Lessons).

**A chain waiting on other work does not read as waiting on the
owner.** A dispatcher told to stop until another session's change reached
main had only two things a blocked record could wait on, the owner or a
time, so it wrote a question nobody needed to answer. The owner: "why do
I see two […] sessions blocked on me when I see no open threads […]?"
(bs-6vj5). So a pause names the work and why, the state is `waiting on
other work`, and no question is written. The feature's record names the
other work even while a question is open, because an answer alone does
not let the chain run and a search of the records must find every wait. A
running agent finishes, as at a usage pause, since stopping it leaves
half-done work; unlike a usage pause nothing lands, since the other work
may change what is being built. Only a Continue naming the awaited work
ends the wait, so a reboot's Continue leaves it standing, and dispatch
never takes another unit's record or bead as the sign it is over, because
a landing does not always update them (bs-aqew). Finding out that the
work landed is the sender's job. One story cannot be paused while the
rest of its chain runs, and a wait names one piece of work; `why` can
name what else must hold. A `BLOCKED` or other failure during a wait
keeps the state, since `failed` waits on the owner and would hide the
wait. The coordinator, in either mode, asks the writer's check whether it
would refuse a pause's work id, path or why before it stores anything: a
dispatcher may run no `git -C`, and a refusal after the ledger line would
leave a wait that no record shows. A refused why is not cleaned up or
shortened; there is no pause. Untested by eval.

**The dispatcher never lands main.** It stops after Land the feature
step 4 with state `ready to land` and a `Land wf-X on main?` entry,
whatever the dispatch request said: main is the human's call. The yes
reaches it as a land request, which answers the entry and redoes steps
1-4 on main's head (fix round included, nothing asked); a request sent
again because main moved is not an answer, and one whose fix round
escalated is replied to once the fix lands, with no second entry.
Majordomo fast-forwards main, and "main landed" runs steps 7-9 and
close-out.

**Step 6 is skipped in a dispatcher session.** Step 6 runs no test
command: it checks that the head the fast-forward printed is the head
that passed. In a dispatcher session majordomo moved main, and Main
landed checks main against the head last reported ready to land.

**After a reboot the ledger, not `status`, says where the chain
stands.** "Continue wf-X from <ledger path>" is a new opening message,
since the human's session may have restarted; it carries its own
`Grant: unattended` line or the chain is under no grant. The state is derived from
the ledger and files, not reset to `running`; entries stay; a landed
epic's fresh start is told in its prompt to close out only; an
implementer that cannot be resumed becomes an entry, with no replacement
(decision wf-yiz), except a lost one, as the next paragraph says.

**A quiet ping is answered, and changes nothing.** Majordomo's watchdog
pings a live dispatcher whose transcripts have been still for 20 minutes
(`<epic-id>: quiet since <time>; what are you doing?`). The dispatcher
answers a ping from the recorded address of the human's session with one
line naming the step in hand and what it waits on. The answer is itself
activity, and no state, entry or story changes. A message reaches a
session only at its next tool round, so a dispatcher inside a blocking
command cannot answer, and majordomo reads no answer as blocked, not
dead.

**A dispatcher's implementer lost on a restart is replaced on a fix
brief.** A dispatcher's subagents do not survive its session: after a
restart the resume fails with "No transcript found", and in the wf-z6wn
run that cost the human two questions whose only answer was a fresh
implementer. So in a dispatcher session, one resume is tried; an error
containing "No transcript found" with a clean worktree (the fork's
`git worktree remove` succeeds) and a story-ledger line for the step in
flight forks a fresh implementer, with one chain-ledger line and no
entry; the resume that would send "land onto" is covered too. The clean worktree and the
ledger line mean the agent was lost between steps, not cut off mid-step,
so the fresh one starts from a complete record, as at a round boundary
(wf-dkf). Any other error, an unclean worktree, and every failed resume
in the human's own session still wait for the human. The dispatcher
cannot see a respawn, so in a dispatcher session the error itself is
taken as the sign of a restart. It holds on
Continue and on Answer's resume of a parked packet's implementer, since
majordomo's `claude respawn` restarts the session without a Continue.
Decision wf-yiz.

**Messages are acted on only from the human's session.** Any local
session can send a message, so Answer, Land request, Main landed and
Pause are acted on only when `from` is the recorded address of the
human's session, and a premature "main landed" is checked against main's head
and the head last reported ready to land before the ledgers are
deleted. Continue may change the address, because the human's session
can restart, but only when it carries the dispatcher's own ledger path.
That change of address cannot be authenticated: a local session that
knows the path can take it over, which is accepted because the path is
not secret from the user's other sessions and the alternative is no
resume after a restart. A wrong sender gets a reply beginning "sender
mismatch", which majordomo answers with a separate `re-address` message
and one resend, so a restarted human session is re-addressed without the
human. Continue is wrong for a live dispatcher: it means the chain
stopped, so it re-derives state, resumes implementers and treats a
pending land request as lost. Re-address only replaces the address and
rewrites `status`. It carries the same unauthenticated trust Continue
already accepts, with the same own-ledger-path check.

**dispatch-status, not the dispatcher, decides whether a long command
mark is proven, from `long-commands` alone.** The dispatcher only writes
what it did: a `long-commands` line after a command that ran 20 minutes or
more, and a `long command until` mark before a repeat of it. A mark
excuses a quiet dispatcher only when `long-commands` holds a readable
line of 20 minutes or more for the same command, so a first long run is
never marked. The user's words: "for 3, the bar for long-running command
needs to be high. it needs to provably be that it will run that long."

**What dispatch takes and asks goes through take-or-ask.** Dispatch loads
`bjornstack:take-or-ask` for an escalation packet's question, a leftover
finding and a case the acceptance leaves open, and states its slots
there. A question a goal sentence settles is taken by dispatch itself,
written to `calls.md` with a `Checked:` line per option it did not take,
and never sent up. Where take-or-ask's step 4 gives an ask (two or more
options left, or none), it is a `questions.md` entry whose body is
take-or-ask's ask. A leftover finding that is no kept kind and has one
option left is taken without the grant; fix now on a round-five
leftover is a kept kind, because it runs past the round-five stop. A
fact or constraint the asking agent supplies in answer to a `Need:`
counts only once dispatch has checked it at a file:line or in the
tracker's text, since the agent that wants an option could otherwise
rule out the others itself. Every `Source:` line ends `, over <the
options it beat>`, so a rule-settled call shows what it beat too, and
the landing entry names each call once: a call no rule settled quoted
whole, a rule-settled one by its heading and `Source:` line. The reason:
the epic's aim is that every decision point goes through one procedure
before it reaches the user, so what the project's own words settle is
not asked, and what is taken shows the options it beat and the text
that ruled them out, for the user to check at landing. The ledger's
`call` line, the always-asked list and the leftover-finding rules under
the grant stay as their own entries state them.

**A refused story loses `ready:dispatch`.** When the readiness check
fails a story, dispatch removes the label from it and from its epic, so
the label never names a story dispatch will push back. The owner's
words on the label: "they've passed through so dispatch won't reject a
story. Then they run unattended to deliver." The removal runs once per
failing story. Dispatch never adds the label, not even when a refused
story passes on a Continue (bs-c1ef.3).

**What has landed loses its labels.** The owner, after 169 closed beads
were found with `ready:dispatch`: "I want to make sure all those labels
disappear when they're not relevant" (2026-12-30). Both labels go, as bd
copies an epic's labels to its stories. Before the landing the epic keeps
its label, since it still waits to be finished (bs-au40.6.3).

### Alternatives considered

- Adopting superpowers or compound-engineering whole. Rejected: each
  owns brainstorm-to-ship and would fight the workflow's other skills.
- Implementers forbidden from spawning anything, as both frameworks
  do. Rejected for red and green, which produce rather than judge;
  kept for reviewers.
- One red batch, then green. Rejected: the outside-in loop alternates
  layers, so red and green run per layer.
- Pacing as a hook or as memory. Rejected: hooks see no usage data and
  cannot schedule a resume; memory would make the coordinator carry a
  number across compaction.
- Recording rulings in the tracker as they happen. Rejected after the
  first real run: the entries were noise. Only the user's own rulings
  are recorded, and at close-out.

### Sources

- git 2.53.0, probed: `git rebase --exec '<cmd>' <base>` on a branch
  already on `<base>` keeps every commit hash; `git blame
  <base>..HEAD` names the latest commit in the range for a line
  changed twice, and marks a line older than the range with `^`.
- obra/superpowers, subagent-driven-development: brief and report
  files, status protocol, fix-round ladder with tier escalation at
  four and a stop at five, the git-ignored ledger for compaction
  recovery, diff packaging for the reviewer.
- EveryInc/compound-engineering-plugin, execution-strategy: worktree
  workers, coordinator inspects the tree before merging.
- anthropics/claude-code plugins/code-review: parallel single-lens
  reviewers, severity filter.
- bjornstack docs/WORKFLOW.md: coordinator does not load tenet content;
  review is heavily parallel; violations define the boundary, not the
  interior.
- bjornstack CLAUDE.md: select findings; layer-review roles with model
  and effort per role; re-review after the last substantive revision.
- bjornstack bead bs-2rf: review dimensions and priority; one builder
  owns TDD decomposition (reconciled above).
- bjornstack bead bs-b9n: strategies loaded as process, not as an
  after-the-fact checklist; informs loading the test rules into the
  producers rather than handing them to reviewers only.
- bjornstack tenets compute-or-coordinate, be-your-name, earned-
  abstraction, fail-early-and-loud, practicality-beats-purity, and
  strategies testing__outside-in-loop, testing__unit, tidy-or-change,
  say-it-once, scrub-on-entry: the green agent's rules and the quality
  lens's flag and skip lists.

Platform facts, confirmed by a throwaway plugin run headlessly with
`--plugin-dir` on Claude Code 2.1.308:

- The Agent tool accepts `plugin:agent` as `subagent_type`.
- `skills:` in agent frontmatter resolves a bare same-plugin name and a
  plugin-qualified name (`workflow:commit-style`).
- PreToolUse input carries `agent_type` as `plugin:agent` and the
  worktree `cwd`; SubagentStop carries the same.
- A worktree subagent's children run in the parent's worktree, and the
  Agent result includes `<worktree>` with path and branch
  (`.claude/worktrees/agent-<id>`, branch `worktree-agent-<id>`).
- Hooks shipped in the plugin's `hooks/hooks.json` fire and block: the
  green agent's write to `foo_test.go` was refused with the guard's
  message, and its write to `foo.go` went through.

## Acceptance (how we judge it)

The skill works if, on a real story in a real repo:

1. The main session's context after a landed story contains no file
   contents from the codebase, only the brief, statuses, findings,
   and packets.
2. The green agent never changes a test: the hook log and the
   implementer's diff checks show zero reverts, or every revert is
   recorded.
3. Every `NEEDS_DECISION` that reached the user carried options and a
   recommendation, and none could have been answered from the brief,
   the ledger, or the project's instructions.
4. Reviewers never see the implementer's reasoning as evidence; a
   finding cites file and line.
5. After compaction mid-story, the coordinator resumes from the ledger
   without asking the user what happened.
6. The merged branch's commits are each structural or behavioural,
   never both, except a refactor of the story's own unlanded code, and
   follow commit-style.

Method: run the skill on two or three stories produced by
story-definition in a small real repo, across the default models, then
inspect the ledger, the hook log, and the main-session transcript
against the six criteria. Count user questions and classify each as
necessary or avoidable. No eval suite exists yet. `script/pace.sh` is
checked against fake usage files for the high, low, just-reset,
weekly, stale, missing, and threshold-100 cases.

Last measured result: none scored. One real chain run, before
e27b987, was not scored against the criteria; it surfaced the two
defects that the close-out rules answer.

## Lessons

- Untested, checked by review only: replacing an implementer whose
  worktree was deleted before its first commit (wf-sbia). It shows
  only over several turns of a dispatch (a return, a ruling, a
  resume), so no single prompt reproduces it and no eval run was made.
  Real use checks it.
- Untested, checked by review only: the decision-headed `calls.md`
  layout and recording an answer taken from the goals (wf-cote). They
  show only over several turns (a question, majordomo's answer, a
  landing entry), so no single prompt reproduces them and no eval run
  was made. Real use checks them.
- Untested, checked by review only: replacing an implementer lost on a
  dispatcher's restart (wf-poqt). No single prompt reproduces a stopped
  dispatcher session, so no eval run was made. Whether `claude respawn`
  keeps the dispatcher's subagents resumable is untested; the rule
  holds either way, as it acts only on the error.
- Untested, checked by review only: continuing an epic's branch and
  ledger in a later dispatch, and holding the feature review until
  the epic has no open story, the rebase onto a moved main at
  landing, and a squash conflict at landing going to the implementer
  (wf-2st; it needs a real squash conflict mid-chain, past what an
  eval can resume).
- Feature-branch landing is untested, checked by review only: a
  story's ff onto the feature branch, the feature review's fix
  rounds, the per-commit test and the landing on main all run git past what the eval harness allows (its git list
  pins `-C` to the work dir; majordomo DESIGN.md records it). Only
  the non-last story's review is an eval, majordomo's
  review-non-last-story (no quality or security reviewer is spawned).
  Real use is the check.
- Untested, checked by review only: the implementer waiting for its
  agents' notices, and the single resume of a hand-back with no
  status. The defect shows only over several turns of a real chain
  (wf-5gs, wf-07w.1, wf-u1v), so no single prompt reproduces it. The
  wait rests on the harness's task-notice rule, seen in a session's
  own notices, not probed; the runner's forced hand-backs (wf-ekn)
  were seen before it. If an implementer still returns while a child
  runs, text cannot fix it.
- Untested, checked by review only: forking a fresh implementer from the
  story's branch (wf-r03q.3). It needs a real story past 200,000 tokens
  or a restarted dispatcher, and no single prompt reproduces either;
  the epic's real run checks it when a fix round there needs one. The
  spikes behind it (an isolated fresh agent resetting onto the old
  head and committing inside the sandbox; a clean finished worktree
  removed and one with an untracked file refused) are in wf-r03q.3's
  evidence.
- Fresh agent past 200,000 tokens (wf-egq): one run of a single
  prompt, a session handed round 2's return with a 205,000-token
  notice; on the new text the session wrote `fix-brief.md` and
  spawned a fresh implementer, sending nothing to the old one. The
  uncommitted-work resume, the round four model and the reviewer
  replacement are checked by review only.
- Do not replace a wedged implementer from its last good head
  (wf-zo2's proposal), and do not ask for children "in the
  foreground": the first contradicts wf-yiz, the harness ignores the
  second.
- Untested, checked by review only: the brief's Commits line that
  lets the implementer commit without asking (wf-1mu.1). The defect
  showed only over a multi-turn dispatch (wf-jd3), so no single prompt
  reproduces it and it got review only.
- Untested, checked by review only: raising uncommitted changes
  before a story starts (wf-1mu.2). The overlap showed only over a
  multi-turn dispatch (wf-jd3), so it got review only.
- Untested, checked by review only: the coordinator's claim when a
  story's worktree is made, and the brief's line that the implementer
  claims nothing (wf-qxy). The missing claim showed only across a
  dispatch (wf-cqu, wf-49j), so no single prompt reproduces it.
- Inferred from spikes, untested from a dispatcher that used
  EnterWorktree (wf-r03q.2): the story implementer's isolated worktree,
  its reset onto Base and the fast-forward of its branch into the feature
  worktree.
- Untested, checked by review only: cleanup through the script, with
  one yes a session for a blocked call and its retry through the
  permission prompt (wf-ln1x.2, bs-18ok). The defect shows only across
  a landing and "land the plane" in the real sandbox, so no single
  prompt reproduces it and no eval ran.
- Untested, checked by review only: handing a denied permission-list
  widening up (wf-0hw). The denial needs the real permission
  classifier, which no single eval prompt reproduces.
- Untested, checked by review only: the implementer's ledger in its
  worktree's `.dispatch/`, and the coordinator's read of it there
  before the worktree goes (wf-6op). The
  refusal needs the real harness over a multi-turn dispatch, so no
  single prompt reproduces it; the next real dispatch confirms it.
  That `git worktree remove` deletes the excluded `.dispatch/`
  without refusing is inferred from git, not probed.
- Untested, checked by review only: the report in the implementer's
  hand-back, written to `report.md` by the coordinator (wf-8jpb). The
  refused write shows only over a dispatch, so no single prompt
  reproduces it and no eval run was made. Do not retry a report-file
  write from the implementer: four dispatches saw it refused.
- Untested, checked by review only: closing a feature's stories and
  epic at landing (wf-e4h). The close shows only at the end of a
  multi-turn dispatch, so no single prompt reproduces it.
- A fix round is re-reviewed only by the lenses whose findings were
  selected, and by security when its rule fits the round, so a quality fix that removes a guard as dead code gets
  no spec look. Seen once (wf-47m: the feature quality review called
  guards unreachable; spec caught it only because the fix ran as
  story wf-5gs.18). A rule waits for a second case.
- Eval that last regressed: none; there is no eval suite, so the
  ladder's regression run is skipped for this skill.
- Learnings written as the incident cannot be generalised later; write
  the rule, then the incident as one line of evidence.
- Probing hooks: a `--plugin-dir` plugin that shares its name with the
  installed one registers no hooks, and a nested Claude inside the
  sandbox cannot create `~/.claude/plugins/data/<plugin>`, so the hook
  fails before running. Probe with a renamed copy, outside the
  sandbox.
- Enumerating dispatch's tell-the-user sites in the dispatcher section
  re-specifies its stop rules there: state one general rule; do not
  retry the enumeration.

## Open questions

- Unchecked (wf-ln1x.2): a dispatcher's feature worktree is locked by
  Claude Code, and the script treats a lock as live unless its reason
  names a dead pid. The coordinator runs the line after the dispatcher's
  session ended, so the pid should be dead; if the lock still reads live,
  every dispatcher-run epic ends `in-use`, a retry and one ask. The first
  real run checks it. The same risk applies to story worktrees and lands
  on every story: Land a story step 3 runs while the session that owns
  Claude Code's agent lock may still be alive, and the script treats a
  lock whose pid is alive as `in-use`, so step 3 may leave a cleanup line
  per story. Evidence: in the wf-ln1x dispatch, removing a landed story's
  worktree was refused as locked with the reason "claude agent
  agent-a7aa16765ba9e814d (pid 28423 ...)" after its agent had returned.
- Untested, checked by review only (wf-r03q.4): a dispatcher entering
  its feature worktree, adopting one by path after a stop, a respawned
  session going on in it, and the launch with `--settings`. The first
  real run checks them, among them the new-dispatcher adoption (its
  black-box scenario), whether `EnterWorktree` honours
  `worktree.baseRef`, and whether a restored dispatcher is still pinned
  to its worktree; the spikes covered each step, not the whole flow.
- Untested: the landing round trip with majordomo (land request, reply,
  "main landed", the close-out reply) is likewise checked only by real use.
- Untested: the dispatcher mode is checked only by real use, since the
  sandbox blocks the `claude --bg` start. That includes whether the
  dispatcher can send to the recorded address of the human's session (if not, `failed` with an
  entry, the human is told by the status question) and whether a `--bg` session can schedule a wake-up.

- A worktree that outlives a chain (a parked story's, or the feature's
  after an unlanded fix round) keeps its `.dispatch/`. A later
  dispatch's implementer appends to that old ledger, and its eventual
  append carries lines close-out already raised. Not seen yet.

- No eval suite. Rule changes are validated by one-off runs that are
  discarded, and the ladder has no regression run. The cheap suite is
  fixture-based, for the steps the coordinator performs alone: a fake
  project directory with a decision file and `.dispatch/` ledgers,
  one fixture per step (close-out with agent and user rulings, resume
  after compaction, a packet arriving, a chain stop with parked
  stories), each with a few pass checks on the report and on what was
  written to disk. No implementer is spawned. Build it the next time
  a dispatch rule changes.
- Whether a chain should ever continue past a parked story whose
  dependents are the only ones left, by asking the user then and there
  instead of stopping. Currently it stops.
- Whether the coordinator should triage, or a small triage agent
  should, once findings per round are seen in practice.
- Parallel waves: how to express which stories can run together
  (story-definition already marks what each story waits for), and
  whether the coordinator or a wave agent merges.
- The story-review profile: reviewers read a story as adversarial
  implementers, green is zero open questions, landing is filing. Chosen
  next because a bad story costs a whole implementer run. Open: which
  agent runs it, one reader or several lenses.
- Security lens: needs a source and an eval.
