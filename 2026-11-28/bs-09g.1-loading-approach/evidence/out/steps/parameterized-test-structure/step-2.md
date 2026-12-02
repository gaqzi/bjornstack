# Parameterized Test Structure, step step-2
TENET: Highlight the Difference

2. Define every field in every case — inputs, expected values, and a
   case name that describes the situation and expected outcome. No
   implicit defaults, no omitted fields. The cases form a scannable
   grid where differences between cases jump out.
   - Case names describe the situation and expected outcome — they
     read as sentences and serve as specifications. "expired token
     returns authentication error" not "test3" or "error case."
   - Bad: a case that leaves out `expectedError` because it is empty;
     it looks like a case that set it empty on purpose.
