# Outside-In Development Loop, step step-3
TENET: Many More Much Smaller Steps

3. Implement the computation that collaborators demand. Write unit tests
   for each computation node, then implement it. Computation only
   exists because a coordinator wants to collaborate with it. Errors
   propagate mechanically — every error is returned, never ignored, but
   no effort goes into user-facing messages or graceful degradation.
   - Bad: a node that catches a collaborator's error and
     turns it into a friendly message during the happy path.
