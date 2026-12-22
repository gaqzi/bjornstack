# Brief: Parking permits, feature fix round 1

## Findings

Finding 1

```
parking/permit.py:6 [must] quality
  Says: A household that holds 2 permits is refused another.
  Does: is_permitted refuses at 2 permits as the story asks, but no test
    checks 2: the suite passes when it refuses only at more than 2.
  Do: Add the test for 2 permits.
```

## Epic context

As a parking officer, I need a household held to two permits, so that
there is room on the street for every household.

## Codebase

Entry point: `is_permitted` in `parking/permit.py`
Existing patterns to follow: `tests/test_permit.py`
Test command: `python3 -m unittest`
Worktree: the directory this brief is in; work and commit only there, by
absolute path
Commits: commit to this worktree's branch freely, without asking. Merging
the branch is the coordinator's.

## Output

Report: in your hand-back
