---
name: work-status
description: Keeps the status of work a coordinator runs in a fixed record that scripts can read, and lists those records. Loaded only by name, from a coordinator skill that records a unit of work; never loads on its own and is not for a question the user asks directly.
---

# Work status

A coordinator keeps one record for each unit of work it runs, so that
the owner can see where the work stands without asking a session. The
skill that loaded this one by name is the coordinator. It is the only
writer of its records, through the writer script below.

## The record

A record is the file `<ledger dir>/work-status/<unit id>`, the ledger
dir being the coordinator's own `.dispatch/<name>/`. It holds one
`<field>: <value>` line per field, split at the first `:`, in the order
below. `version: 1` is the first line. A reader ignores a field it does
not know and a line without `:`.

Common group, in every record:

- `version`: `1`
- `unit`: the unit's id, `[A-Za-z0-9][A-Za-z0-9._-]*`
- `title`: the unit's title, one line
- `mode`: `dispatcher` or `in-session`
- `project`: the absolute path of the main checkout; the writer works
  it out from git
- `session`: the writing coordinator's session id, 8 hex characters or
  a UUID; the writer fills it
- `session pid`: the writing coordinator's pid, a positive integer; the
  writer fills it
- `standing`: `working`, `blocked`, `done` or `landed`
- `state`: the coordinator's own state word, one line
- `asked`: how many questions were ever put to the owner for this unit;
  the writer sets it to the previous record's count (`0` when there is
  no previous record) plus `--asked-add <n>` (`n` is `0` when the option
  is not given)

Progress group, which a working, blocked or done record of a feature
may hold. Its lines stand after `asked`, in this order, before the fields
of the record's standing:

- `stories`: how many stories the feature holds before its feature
  review, a whole number of 1 or more
- `stories done`: how many of them have landed on the feature branch, a
  whole number from 0 to `stories`
- `last step`: the `step` of the latest working record that had the
  group; no line until there was one
- `started`: when the first record with the group was written, in UTC to
  the second, such as `2026-12-26T08:10:00Z`
- `timed to`: when this record was written, in the same form
- `worked`: the whole seconds the feature stood `working` from `started`
  to `timed to`
- `waited`: the whole seconds it stood `blocked` with `waiting on: human`
  from `started` to `timed to`
- `story times`: the whole seconds of `worked` that each finished story
  took, in the order they finished, one space between two; no line until
  one is timed

A record has the group whole or not at all; only `last step` and `story
times` may be missing from it. A record without the group is valid, and a
landed record never has one. A reader that finds another line of the
group missing, or a value it cannot read, treats the record as one
without the group.

The coordinator passes `stories` and `stories done`; the writer works out
the rest from its clock and the record it replaces, and a caller cannot
pass them. The reader adds the time since `timed to`, and works out any
estimate. No record holds an estimate.

- A write with one count keeps the other from the record it replaces, and
  a write with neither keeps both.
- A record with no group, or one that cannot be read, starts it afresh
  from a write that passes both counts: `worked` and `waited` 0 and no
  story times. A write with neither count then gets no group.
- Refused with exit 2: one count alone when there is no group to keep the
  other from; `stories` below 1 or `stories done` above `stories`; either
  count passed above 9999; either count on a landed record. One count
  alone with no group to keep the other from is refused naming the
  missing count. A pair with `stories done` above `stories` names the
  count the caller passed, and `stories done` when it passed both.
- A first record with the group that is not working has no `last step`.
- A landed record drops the group, so the next working record of that
  unit starts afresh.
- Stories that finish in one write share the work time not yet in `story
  times` equally, each share rounded down; the seconds left over go to the
  next story that finishes. A count that goes down keeps the story times.
- The time since `timed to` counts as worked when the record replaced was
  working and written by the same `session pid`, and as waited when it was
  blocked waiting on `human`, whichever session writes next. All other
  time, pauses and waits on other work included, counts as neither. When
  the writer's clock is earlier than `timed to`, `worked` and `waited`
  stay as they were and `timed to` becomes the earlier time.

Working group:

- `step`: what the unit is doing, one line

Blocked group, waiting on the owner:

- `waiting on`: `human`
- `why`: one line
- `answer in`: where the owner's answer goes (accepted forms below); the
  writer fills it for an `in-session` record, and the caller passes it
  for a `dispatcher` record

Blocked group, waiting on a time:

- `waiting on`: an ISO 8601 date and time with its offset, such as
  `2026-12-18T14:45:00+01:00` or `2026-12-18T13:45:00Z`; it is kept as
  given, never converted. A time without an offset is refused.
- `why`: one line

A time wait has no `answer in`; the writer refuses one.

Blocked group, waiting on other work:

- `waiting on`: `work`
- `work`: the bead id of the work waited for, or its unit id when it has
  no bead, in the form `unit` has
- `work project`: the main checkout of that work's project; the writer
  sets it to the record's own project when the caller passes none, and
  otherwise to the main checkout of the git repository at the absolute
  path the caller passes. A path that is not absolute, with no git
  repository there, with no main checkout to name (a bare repository, a
  submodule, any git directory not named `.git`), or whose main
  checkout's path is not one line as below, is refused.
- `why`: one line naming the work in words

A wait on other work has no `answer in`; the writer refuses one.

Done group, a unit ready to land:

- `land`: what to land, one line, such as `feature bs-x`
- `branch`: the branch to land, one line
- `at`: the branch head, 40 or 64 lowercase hex characters

Landed group, a unit whose work reached main:

- `main at`: main's commit after landing, 40 or 64 lowercase hex
  characters; it must be a commit in the project
- `leftover`: one line for each worktree or branch still there, `<path
  or branch> on main` or `<path or branch> not on main`; none when
  nothing is left. You pass `leftover=<it>` once for each, in the order
  to keep; a value starting with `/` is a worktree path, any other is a
  branch name. The writer works out whether it is on main: a worktree's
  checked-out commit, or a branch's tip, is an ancestor of or equal to
  `main at`. A leftover git cannot resolve is refused, naming
  `leftover`.

A value is one non-empty line with no control character (a tab, a
carriage return and the other control characters are refused) and no
leading or trailing space. The writer refuses a record that lacks a
field of its group or carries a field of another group.

## Writing

Every write replaces the whole record. Write it only after the change it
shows is stored, such as the ledger line or the question entry.

The writer fills `session` and `session pid` from the calling session,
and `answer in` for an `in-session` record waiting on the human, so the
caller passes none of them. Passing `session` and `session pid` is
allowed only together (exit 2 otherwise). A `dispatcher` record waiting
on the human still needs the caller's `answer in`, which takes one of:

- a session id, 8 hex characters or a UUID;
- `uds:` followed by an absolute socket path, such as `uds:/tmp/s`.

Command line of the writer:

```
<this skill's dir>/script/write-record [--asked-add <n>] [--sessions <dir>] <ledger dir> <unit id> <field>=<value>...
```

`--sessions` names the sessions directory (default `~/.claude/sessions`).

Single-quote every `<field>=<value>` argument, writing an embedded `'`
as `'\''`: a bead title or heading can hold `$(...)`, backticks or
`$var`, which a double-quoted argument would expand in the caller's
shell. A field name with a space stays inside the quotes, such as
`'waiting on=human'`. The writer works out `version`, `unit`, `project`
and `asked` (the previous record's count plus `--asked-add n`, a whole
number of 0 or more, default 0; a caller cannot pass `asked`), the
progress group's lines other than `stories` and `stories done`, and the
`leftover` lines; pass the rest. Exit 0: written. Exit 2: refused, one stderr
line names the field; it also covers no session file for any parent
process, or a session file with no `sessionId`. Exit 1: could not write. A refusal or failure
leaves the previous record as it was.

Before its first write the writer makes sure `.dispatch/` is
git-ignored, through the project's `.git/info/exclude`, never
`.gitignore`.

To ask, before changing anything, whether a wait on other work's values
would be accepted:

```
<this skill's dir>/script/write-record --check 'work=<id>' ['work project=<path>'] ['why=<line>']
```

It takes these three fields, `work` required, needs no ledger dir and
writes nothing. Exit 0: the writer would accept them. Exit 2: refused,
one stderr line names the field.

To remove a record, when the unit leaves the coordinator's hands:

```
<this skill's dir>/script/write-record --clear <ledger dir> <unit id>
```

Exit 0: removed, or there was no record. Exit 2: refused. Exit 1: could
not remove.

## Listing

```
<this skill's dir>/script/list-records <project dir>...
```

For each project it reads `<project>/.dispatch/*/work-status/*` and
`<project>/.claude/worktrees/*/.dispatch/*/work-status/*`, and prints
one tab-separated line per record: standing, project, unit, title, then
the detail, which for a working record is its `step`, for a blocked
record waiting on the owner is `waiting on human: <why>; answer in
<answer in>`, for a blocked record waiting on a time is `waiting until
<time>: <why>`, for a
blocked record waiting on other work is `waiting on work <work> in <work
project>: <why>`, for a
done record is `land <land>: <branch> at <at>`, and for a landed record
is `<n> not on main: <leftover>, <leftover>` naming each leftover not on
main in the order given, or `nothing left` when none is. A control
character in a value shows as a visible `\xNN` escape. Lines run done, blocked, working, landed, then
by project and unit. A file it cannot read gets `skipped <path>:
<reason>` on stderr and exit 1; the rest are listed. So does a record
waiting on work that lacks `work` or `work project`, with the reason
`missing field <field>`.

With no project, `list-records [--sessions <dir>]` reads the session
files `<dir>/*.json` (default `~/.claude/sessions`; the file's name is
its pid) and, under the `cwd` of each whose pid runs, `.dispatch/*/work-status/*`,
listing each record file once. A working or blocked record ends with
` [stopped]` unless its session is live: `<dir>/<session pid>.json`
exists, that pid runs, and the file's `sessionId` or a `formerNames`
`sessionId` equals the record's `session`. No other record is marked,
and a listing of named projects reads no session file and marks
nothing. A missing sessions directory, a session file that is not a
JSON object, or a record lacking `session` or a numeric `session pid`
gets `skipped <path>: <reason>` on stderr and exit 1; the rest are
listed. `--sessions` beside a project is a usage error (exit 2).

The reasoning is in DESIGN.md.
