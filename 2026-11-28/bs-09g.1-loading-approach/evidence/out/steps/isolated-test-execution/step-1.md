# Isolated Test Execution, step step-1
TENET: No Shared Fate

1. Scope each test's state under a unique identity. Create a fresh user,
   tenant, or document — whatever the system naturally partitions by — and
   run all test operations within that scope. When no natural scoping
   identity exists (global configuration, system-level settings), use a
   unique namespace or key prefix.
   - Good: everything the test reads or writes sits under its own
     identity; such as a fresh tenant whose documents only that test
     queries, or a unique key prefix on a global setting.
   - When the natural scope isn't obvious: list the entities the test
     creates or modifies, identify which entity other operations are
     queried through, and scope under that entity.
