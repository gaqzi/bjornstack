# Say It Once, step step-4
TENET: Be Your Name

4. A rule the code relies on:
   1. Make the code enforce it if you can — a type that can't hold a bad
      value, built where the data enters; a check that fails loudly;
      taking the lock inside instead of asking the caller to. Then delete
      the comment. This changes behaviour: make it its own change, with a
      test that the check fires.
   2. When this code can't enforce it, write it where the person who must
      keep it will read it — the caller's documentation for a rule callers
      follow, the code itself for one it relies on internally — saying what
      must hold and what breaks if it doesn't. When the rule spans
      components, each states it where it relies on it, and the feature's
      design document states the decision they all rely on. Where a test
      can catch the rule breaking, write that test.
      - Good: the rule where its keeper reads it, with what breaks;
        such as "takes no locks; two callers at once corrupt the text"
        in a type's documentation for callers, or "kept for v1 clients,
        which still read it" beside a field the code itself keeps.
