# story-definition: design record

## What and why

One settled phase becomes stories that can be built without asking, so
that the owner is asked only what is theirs to decide (bs-au40.2).

It replaced an older skill of the same name by the owner's choice on
2026-12-30, after a build comparison: two builds from its stories had no
wrong behaviour, where two builds from the older skill's single story
had 3 each (bs-au40.5). "The old skill" below is that one; its text and
design record are in git, before the commit that removed it.

## Decisions

- **Written fresh, not cut down.** The owner chose it on 2026-12-28.
  Much of the old text ran the interview, which is feature-design's now.
- **General sentences that hold many cases.** 29 mistakes from open
  beads, listed by kind in the notes of bs-au40.2, are the cases it is
  read against. A sentence is added only when a case or a review shows
  that the text fails without it.
- **The craft of the sentence and of the scenarios is kept,** shortened,
  with the old text's best examples. The first draft had dropped it; the
  owner: "that's a big part of what I loved".
- **The last line of the acceptance is called `Black-box:`** because the
  agents that build and review a story look for it by that name.
- **It asks the owner in three cases:** a change to something they
  approved, or a significant difference from what was settled, something that cannot be settled, something against
  a tenet, rule or decision that they have not allowed. Strategies are
  references: going against one is a call to list. Any change to what
  the owner approved was added on 2026-12-30 (docket c1816): stories
  written again for a landed feature had decided two cases differently,
  without asking, as neither difference was significant.
- **The owner sees the calls, not every story.**
- **It labels the phase, and nothing else keeps a story's label.** The
  owner (docket c1816): "we keep it on the epic and then it just builds
  the stories under it". bd copies the labels to the stories, and they
  are left there: "don't work against the grain with beads". The label
  goes on last and comes off before a change, as docket starts what has
  it by itself. What is not written yet becomes a phase of its own,
  because dispatch closes a phase when its stories have landed.
- **A fresh read before a story is ready.** On another project's
  Trends page it found gaps in every page story.
- **An agent may start it by itself.** The owner's choice on 2026-12-30
  (docket c1818), because the old skill is gone and other skills tell a
  session to load one. It runs unattended: "story-definition was
  intended to have all the info it needed to run unattended". So it has
  no check up front that stops it or sends it to feature-design. One was
  tried the same day and taken out, as "When to ask the owner" already
  covers a real gap and holds back only the stories that wait for it.
- **It says what one change or story gets,** because a review found that
  it would have written a whole phase again for one story sent back.
- **It reads the code, and its stories speak of outcomes.** Asked by the
  owner whether it must (2026-12-29). In the comparison below three of
  the six serious faults of the old skill came from not knowing how the
  code behaves after a restart or what it records. The code can change
  before a story is built, so the story does not lean on places in it.
  Automatic checks are looked at only when a story may run into one.
- **Reshaping comes right before the story that needs it, and each
  concept has one reason to change.**
  The owner calls finding the change that makes the feature easy "the
  highest praise for the skill" (2026-12-29), so that the software does
  not become "a tall house of cards". The one reason stands in each
  story as a constraint, because its builders see little else and
  reviewers check constraints.
- **A phase at a time, unless there is something to learn first.**
  Reading is paid for once a phase, so writing three stories at a time
  would pay it several times. About eight is a sign that the phase is
  several, not a limit.

## The scout

The design skills' lookups are answered by `bjornstack:scout`
(plugin/agents/scout.md), so that finding things costs little and its
raw output stays out of the main session (bs-u68q.1). Its record is
here, as every .md file in plugin/agents/ is loaded as an agent. No
trial was run (owner, docket c1893), so it is not known to be better.

- **The owner's choices:** the name (docket c1892); only lookups leave
  the design skills, and the interview, the drafting and every judgment
  stay in the main session (c1884); model and effort are set in the
  agent file only (c1883). No reason was recorded for these.
- **Haiku,** so that finding things costs little. **Low effort, and only
  Read, Grep, Glob and Bash:** no reason was recorded for leaving other
  tools out.
- **It keeps Bash, and the body does not tell it which tool to search
  with.** On macOS and Linux, Claude Code has no Grep or Glob for an
  agent that has Bash; it searches with grep and find in Bash. There
  `grep` skips binary files, and in a search of a folder the files git
  ignores; `find` skips neither (tried on Claude Code 2.1.358). So the
  body has a "nothing found", a full count and a "these are all" say
  that `grep` may skip them. In the third headless run of bs-u68q.1.1
  the scouts said so, though one worded it so that it contradicted
  itself.
  The owner keeps Bash for looking up beads and the like, so the
  body's line to search with Grep and Glob was dropped. Grep and Glob
  stay in the tools list, as the owner decided.
- **Read-only by instruction alone. No hook enforces it.** It runs only
  commands that change nothing, installs nothing and starts no agent. No
  reason was recorded for having no hook.
- **At most 15 lines, one line quoted from a file, no pasted file,** so
  that the answer is cheap to read. In one run a four-part question was
  answered in 22 lines; the body now says to answer as many parts as fit
  in 15 and name those left out. The third headless run of bs-u68q.1.1,
  on that wording, met all seven scenarios. In a feature-design run
  after it, a four-part question was still answered in more than 15
  lines, with no part named as left out.
- **Who may use it:** a main session, or a session whose skill sends its
  lookups to it, so that a design skill run by a worker may use it, and
  so may a main session with no such skill loaded. The builder and the
  reviewers do not; no reason was recorded.
- **Said once.** When a lookup is sent and what the caller still reads
  itself is in the scout's description, so that the scout has one reason
  to change; a skill only names the scout.
- **Listing and searching the tracker may go to it;** a bead that is
  being judged is read directly. No reason was recorded.
- **Another plugin's scout is left as it is,** as bjornstack's files
  name no plugin outside bjornstack (decision bs-rw3k).
- **It sends nothing over the network** unless the question names that
  command (owner, docket c1961) or asks to list, search or read the
  project's tracker (owner, later the same day). The owner kept Bash to
  look up beads, and bd reaches its database over TCP, as gh is needed
  for a GitHub tracker, so the first rule alone would have stopped that.
  The headless runs were made before "read" was added. One tracker
  lookup was tried: the scout ran `bd show` with the sandbox turned off
  and was not refused, in a session whose sandbox could not start, so a
  sandboxed lookup is untried.
- **It names where a secret is, never its value** (owner, docket c1962).
- **A refused command or read is reported,** with what was refused and
  that the answer is incomplete (owner, docket c1967). In one
  feature-design run a scout said which command was refused, and did not
  call its answer incomplete.
- **The caller does not repeat a search the scout answered in full,**
  says the description (owner, docket c1965). When the scout finds
  nothing, or its answer is cut or incomplete, the caller looks itself or
  asks, so that there is a way on. Before it, the runs of bs-u68q.1.2
  below searched again after the scout; the one run made with it did not.
- **One plain command per Bash call of its own.** In the first headless
  run the scouts chained and piped commands, the session refused them,
  and three of seven questions went unanswered. With this in the body,
  the second and third runs met all seven scenarios of bs-u68q.1.1. Added
  after the second: an asked pipe or chain that changes nothing is exempt
  and runs as written, as the question is what that command prints. No
  run has asked for one.
- **The three design skills each say one sentence,** "Send your lookups
  to the bjornstack:scout agent.", this one included. It was tried with
  feature-design in 4 headless runs (bs-u68q.1.2). In each the scout was
  started on Haiku and named the file asked about. In the first three the
  session then searched by itself too, with grep in Bash. The scout's
  description was then told not to repeat such a search (above), and in
  the fourth run the session ran no grep or find, so it met the story's
  scenario; it still read files with cat and head. That is one run, so
  how often it holds is not known. More text in the skills was not tried.

## Left out on purpose

- How a script is asked without writing (bs-q1fx): rare, and cost one
  fix round.
- What a prompt inside a story may say (bs-zdnm): only for stories that
  hold a prompt or a check's message.

## How it was checked

Three reviewers read it on 2026-12-28, one of them against the 29
mistakes, again after each rewrite.

Then it was compared with the old skill the same day: another
project's feature, already built, given as its owner had settled it, two
runs of each on claude-opus-5-6. A judge read the four results without
knowing which was which.

| | the old skill | this one |
|---|---|---|
| Serious faults, in the two runs | 3 and 3 | 1 and 0 |
| Owner's decisions gone against | 1 and 1 | 1 and 0 |
| Stories | 8 and 6 | 16 and 21 |
| Tokens written | 93k and 102k | 84k and 96k |

The judge ranked this one's runs first and second. It missed two of the
three pass marks set before: one run went against a decision, and it did
not use 25% fewer tokens. Not known: what the stories cost to build, and
whether so many small ones are worth landing one by one.

The compared text is not quite this one: reshaping first, one reason to
change, how many to write and reading automatic checks only when needed
came on 2026-12-29, after it. A reviewer applied them on paper to the
same feature: 8 stories now, three of them reshapings, the rest as one
line each. The earlier text had written 21 stories and no reshaping. It
also showed that "all reshaping first" would hold the owner's first
result back, so each now stands right before the story that needs it.

The example comes from another project's Trends page, so that feature
must not be used to compare it with another version.
