# Readiness checks

A story is ready to dispatch when an agent can finish it with only the
story, its epic, and the codebase. dispatch runs these checks on each
story before it dispatches it; story-definition has a reviewer run
them on each story before the stories are shown to the user or filed,
except stories the user approved, and again, in its review mode, after
it files them. Both skills read this one file.

- It names the entry point to drive and what to observe.
- Every decision the implementer would otherwise have to make is in
  the story's constraints or notes, or the epic.
- It is one rule, structural or behavioural, not both.
- Its dependencies have landed on main or on its epic's open feature
  branch, are earlier in this chain, or, except when dispatch runs this
  check, are stories of an earlier phase: a sub-epic that blocks its
  own, directly or through another.

How to read them:

- The first three checks pass only when the text of the story or its
  epic plainly makes them true. If you have to guess whether one
  holds, it fails, and the guess is what the implementer would have to
  make. The dependency check reads the branches, or before filing the
  set (the last note).
- An entry point is a thing an agent can run or call as the story or
  its epic writes it: a command, an endpoint, a function, a file the
  system reads. An event with no command behind it does not count:
  "When the eval runner publishes" fails when neither the story nor
  its epic says which command publishes. What to observe is a value
  or state the agent can read after driving it, not a description of
  success.
- Before the stories are filed, "this chain" is the set of stories
  being defined together: a dependency passes when it is a story
  earlier in that set or a story already filed, and fails when it is a
  story not yet written.
