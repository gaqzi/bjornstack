# Epic: ev-e3, Name the owner in what the commands say

ev-e3 is already filed. The story below is a new child of it.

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

Depends on: ev-s2

Notes: The printed line is exactly: hello, owner. Lower case, one comma, one
space.

## Dependencies

- Owner is named in the greeting: ev-s2
