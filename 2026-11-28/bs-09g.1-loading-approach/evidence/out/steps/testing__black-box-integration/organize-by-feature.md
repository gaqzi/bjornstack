# Black Box Integration Testing, step organize-by-feature
TENET: Don't Fly Blind

4. Organize tests by feature, not by implementation. Each test file or
   group maps to a user-visible capability ("checkout," "user
   registration"), not to an internal module.
   - When grouping is unclear: list the endpoints or commands involved,
     look for shared nouns (the resource or concept they operate on), and
     name the group after that concept.
   - Present the grouping for review if the concept isn't obvious.
