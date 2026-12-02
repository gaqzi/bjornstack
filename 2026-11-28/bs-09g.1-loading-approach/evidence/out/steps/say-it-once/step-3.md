# Say It Once, step step-3
TENET: Be Your Name

3. Implementation reasoning: keep it in the code, where the reader is when
   they need it.
   1. Delete what the code already says. If the code can't be read without
      it, rename until the name says it.
   2. Say the rest in a sentence at the point of use: why this value, why
      this line is written the non-obvious way, which obvious alternative
      was rejected and why that still holds.
      - Good: the why, in one sentence where the reader needs it; such
        as "doubling keeps inserts cheap; 64 stops small files
        regrowing every few keystrokes" on a constant, or a sentence
        naming the rejected rope and why it still loses for edits in
        one place.
   3. When it takes more than a sentence, several places share it, or it
      is about the whole unit (why this data structure), write it once in
      the nearest overview that covers all of them — the function, then
      the type, then the file, then the module. A picture of how the parts
      relate goes there. An algorithm's parts may take short names when an
      overview of a function, type or file defines them and only that
      scope uses them. An overview of internals goes where people changing
      the code read it, not in the documentation callers read.
