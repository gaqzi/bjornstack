# Tidy or Change, step step-2
TENET: Many More Much Smaller Steps

2. Read the code that will change. Identify structural obstacles to this
   specific goal — places where the current shape makes the behavioral
   change hard to write, review, or understand in a diff.
   - Good: each obstacle stands in the way of this goal; such as a
     rename that makes the pagination diff clearer, or a function
     extracted so the new behavior has one place to go.
   - Bad: "while I'm here, this other module could use cleanup."
