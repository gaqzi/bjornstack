# Say It Once, step step-2
TENET: Be Your Name

2. Feature reasoning: keep it once, in the feature's design document, and
   keep the document to that. Code that exists because of a requirement
   states it in a sentence where it matters; point to the document only
   when a reader needs more than that sentence.
   - Good: reasoning that survives a rewrite with the same behaviour;
     such as "typing must not lag on files of a few hundred kilobytes",
     or "one loop owns every open document; nothing else touches one
     directly".
   - Bad: the design document says the gap grows by doubling, at least
     64 slots.
