# Outside-In Development Loop, step step-2
TENET: Many More Much Smaller Steps

2. Write coordinator tests. The integration test implies a top-level
   coordinator. Write unit tests for it first, mocking every
   collaborator. Each mocked collaborator is a contract: "I need
   something that does this." Interfaces emerge from the coordinator's
   needs, not from speculation about what computation will be required.
