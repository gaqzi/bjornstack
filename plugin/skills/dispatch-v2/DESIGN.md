# dispatch-v2: design record

For humans developing this skill. Agents never load it. The skill itself
is not written yet; this records `plugin/agents/builder.md`.

## The builder

One agent builds a phase's stories in order, so that what it read for one
story is there for the next. In the build trial (bs-au40.5) reading in
took most of the first story's context and each later story added
little.

Rules in force, and why:

- **One story per hand-back, then it waits.** Whoever started it decides
  when it goes on. It chooses nothing about when it is replaced.
- **It reads all the stories before the first test**, so a contradiction
  or a missing access comes up before work rests on it.
- **The story's words win.** It builds what they say and asks. Stories
  that contradict themselves or each other stop it.
- **The way of working is the trial's** (`6-words-win.md`): the plan
  questions, one rule at a time, a failing test first, the least code,
  tidy. With clear stories both trial builds passed all 531 hidden tests,
  with 0 of 41 and 1 of 43 conditions untested. A change to it is a
  change to what was tried.
- **What differs from the trial's text:** it takes several stories and
  hands back after each; one plan file per story; the search is the
  plugin's `script/guidance-search`; in Go it also loads go-red and
  go-green; the project's own checks and commit rules replace the trial's
  command; the hand-back has five fixed headings.
- **It knows nothing of who starts it**, or of what happens to its
  commits. How a phase is run is the coordinator's concern.
- **Sonnet, as in the trial.** `effort: medium` is what the other
  building agents use; the trial set none.
- **go-red and go-green are loaded with the Skill tool**, not preloaded,
  so a project in another language does not pay for them. Other
  languages get no list: the trial's builders had none.

Not proven by any run: that the agent hands back between stories, stops
on a contradiction, and loads the Go lists unprompted. The epic's trial
is what shows it.
