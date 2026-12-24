# Epic: Greet the owner

As an owner, I need the repository's commands to greet me, so that I know
they are meant for me.

Out of scope: greeting anyone but the owner.

Verification:

The entry points are the commands under script/, run from the repository
root. What is observed is each command's stdout and exit status. The
project has no test framework and gets none.

Architecture:

Every command in this epic is a POSIX sh file under script/, starting with
`#!/bin/sh` and committed executable. It takes no arguments and ignores any
it is given, writes one line ending in a newline to stdout, writes nothing
to stderr and exits 0. No story changes the README.
(the session's pick: the repository's one command is such a file)

## Story

Title: Owner is named in the greeting

As an owner, I need the greeting to name me, so that I know it is meant for
me.

Acceptance:

```gherkin
Scenario: the greeting names the owner
  When the owner runs "script/greet"
  Then it prints "hello, owner"
```

Black-box: none.

Notes: The printed line is exactly: hello, owner. Lower case, one comma, one
space.

## Story

Title: Owner is wished a good morning by name

As an owner, I need a morning greeting that names me, so that I can start the
day with it.

Acceptance:

```gherkin
Scenario: the morning greeting names the owner
  When the owner runs "script/greet-morning"
  Then it prints "good morning, owner"
```

Black-box: none.

Depends on: Owner is named in the greeting

Notes: script/greet-morning is a new file. The printed line is exactly: good
morning, owner. Lower case, one comma, one space between words. It is
printed at any time of day.

## Dependencies

- Owner is named in the greeting: none
- Owner is wished a good morning by name: Owner is named in the greeting
