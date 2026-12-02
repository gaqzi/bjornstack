# Parameterized Test Structure, step step-3
TENET: Highlight the Difference

3. When assertion logic varies between cases, encode the difference
   as an assertion function — each case carries its own assertion
   and the test body calls it uniformly.
   - When it's unclear whether assertion differences warrant a
     function: if the assertion can be parameterized as expected
     values (step 2), prefer that. If the assertion needs different
     logic (error check vs value comparison vs side-effect
     verification), use an assertion function. When still unclear,
     ask: would removing the assertion difference make two cases
     identical? If yes, the difference belongs in an assertion
     function.
   - Success and error cases can share a table when they share the
     same input structure. The assertion function is what varies,
     not the shape of the case.
