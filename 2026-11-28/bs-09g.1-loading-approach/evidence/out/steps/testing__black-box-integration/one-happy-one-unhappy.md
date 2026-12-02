# Black Box Integration Testing, step one-happy-one-unhappy
TENET: Don't Fly Blind

5. Budget one happy path and one unhappy path per feature boundary. The
   happy path proves the full stack works for the core scenario. The
   unhappy path proves the system handles the most important failure mode
   a consumer would hit.
   - When unclear which failure to test: list the failure modes a consumer
     could hit at this boundary, rank by blast radius (data loss > wrong
     result > degraded experience > cosmetic), and test the top one.
   - If ranking is ambiguous, present the top two candidates with their
     blast radius reasoning for review.
