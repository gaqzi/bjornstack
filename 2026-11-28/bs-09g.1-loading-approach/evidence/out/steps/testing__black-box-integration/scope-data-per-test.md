# Black Box Integration Testing, step scope-data-per-test
TENET: Don't Fly Blind

3. Scope each test's data for parallel execution. Each test creates its
   own isolated slice and operates entirely within it. Tests must not
   assume an empty database or depend on data from other tests. The
   Isolated Test Execution strategy provides the full technique.
   - The natural scope is usually a user, tenant, or document — whatever
     the system already partitions by.
   - When no natural scoping identity exists (global configuration,
     system-level settings), use a unique namespace or key prefix per test.
