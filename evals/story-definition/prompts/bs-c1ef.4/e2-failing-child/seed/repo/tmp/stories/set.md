# Epic: ev-e2, Look after the owner's greetings

ev-e2 is already filed. The story below is a new child of it.

## Story

Title: Owner gets a published copy of the greeting

As an owner, I need the greeting published to a file, so that I can read it
later without running anything.

Acceptance:

```gherkin
Scenario: publishing keeps a copy of the greeting
  Given no file published/greeting.txt
  When the eval runner publishes
  Then published/greeting.txt holds the single line "hello"
```

Black-box: none.

Depends on: ev-s1

Notes: published/greeting.txt is at the repository root and holds "hello" and
a newline. The directory is created when it is missing and an existing file
is overwritten. The file is not committed and nothing else is written.

## Dependencies

- Owner gets a published copy of the greeting: ev-s1
