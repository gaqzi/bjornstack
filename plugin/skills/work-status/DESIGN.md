# Work status: design

The owner runs agent work across projects and wants to see where it
stands without asking a session. A fixed record per unit of work, which
scripts read, answers that. Records are plain `<field>: <value>` lines
because readers are shell scripts and the owner ruled out JSON.

- One shared skill holds the format, the writer and the listing, so
  every coordinator writes the same record. It is loaded only by name,
  as take-or-ask is.
- A record is one unit of work, not one per dispatch: two stories of a
  chain can stand differently.
- Records sit in the coordinator's own `.dispatch/<name>/work-status/`,
  so one glob finds every coordinator's records.
- Fields are grouped by standing and the writer refuses a missing field
  or one of another group, so a record never accrues unclear fields.
- The writer works out the project from git, never from its caller. The
  caller passes the session id and pid, because a coordinator may not
  yet hold its id from a message.
- The writer clears git's location variables first, or git would answer
  for the repository they name instead of the one at the path it is run
  in.
- The writer replaces the file whole through a temporary file in the
  same directory, so a reader never sees half a record.
- A refusal (exit 2) is the caller's to fix; a failure (exit 1) is the
  machine's. Neither touches the previous record.
- A coordinator clears a record when the unit leaves its hands because
  another record carries the work, so the listing never shows the same
  work twice, under two unit ids.
- The listing orders done first (it likely unblocks other work), then
  blocked, working and landed, which is out of mind.
- The writer works out whether each leftover of a landed record is on
  main from git, so a coordinator never states it, and refuses a
  leftover git cannot resolve rather than recording a guess. The
  listing names only leftovers not on main: those are what the owner
  has to look at.
- Process facts (alive, address, last activity) are not written;
  readers take them from Claude Code's session files.
- A chain that cannot go on waits on the owner, on a time or on other
  work, and the record says which: `waiting on` holds `human`, the
  wake-up time, or `work`. The time keeps the offset it was given, as the
  owner ruled, so the owner reads the time they were told; the writer
  only checks, by its form alone, that it is ISO 8601 with an offset. Only
  a wait on the owner has an `answer in`: no session takes an answer to a
  wait on a time or on other work.
- A wait on other work asks the owner nothing, so it does not read as
  one that does. The work's id has a field of its own, `work`, because
  `waiting on` already holds the fixed word `human`, which an id can
  read as. `work project` is in every such record and the writer fills
  it, since a group has no optional field; a path the caller passes is
  resolved to its main checkout by git, as the record's own project is.
  A path in a repository with no main checkout to name, a bare one or a
  submodule, is refused.
- `--check` lets a coordinator learn that a wait's work id, project path
  or why would be refused before it stores the wait, without a second
  copy of the rules.
- Whether a session is live is read from its session file and its pid
  when listing; with no project the listing finds records through the
  working directories of sessions whose pid runs and marks a working or
  blocked record `[stopped]` unless a running session owns it.
- The writer makes sure `.dispatch/` is git-ignored before its first
  write, by appending it to `.git/info/exclude` and never to
  `.gitignore`: records must never be left for a commit to pick up, and
  `.gitignore` is a tracked file, so editing it would put a change in
  the project's next commit.
- A feature's record can hold a progress group, so the owner sees how far
  a dispatch has come. The writer owns it, because it alone decides what
  is valid and writes it; a reader only reads, and works out any
  estimate. The writer stamps the times, not the coordinator, because a
  coordinator is an agent and estimates times.
- The group is whole or absent, as a record is refused when it lacks a
  field of its group; eight optional fields were turned down.
- A passed count is at most 9999: `story times` gets one entry per
  finished story, and a wrong count such as a date would grow the record
  past what a reader takes.
- `timed to` is in the record although a written time is otherwise kept
  out as a process fact: it is what `worked` and `waited` count up to,
  and no session file can tell it.
- The time after a working record is not counted when another session pid
  writes the next one, or a dispatch that died at night would show the
  night as work. The work done since its last record is lost, which is
  the smaller error.
- A wait on the owner is counted whoever writes next: a waiting
  dispatcher is stopped when idle, and the wait is real. Pauses for usage
  and waits on other work count as neither: they are not work, and not
  the owner's to shorten.
- A story's time runs from the landing of the story before it, rather
  than being timed by the story's id: a parked story is left and taken up
  again, and this way the times still add up to the work done, but for
  seconds lost to rounding until the next story finishes.
- A stop between two writes loses nothing, as the next write counts from
  the record on disk.
