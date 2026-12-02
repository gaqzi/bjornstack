# Compliance Test Suites, step step-1
TENET: No Shared Fate

1. Check the trigger: a boundary interface has two or more
   implementations that must honor the same behavioral contract.
   - Multiple production implementations are the strongest case —
     Redis vs. SQS vs. RabbitMQ as message queues, Postgres vs.
     SQLite as stores. The suite is written once; each
     implementation proves compliance.
   - A stateful test double (per Test Data Builders step 2) also
     counts — without shared verification, coordinator tests have
     shared fate with the double's fidelity. Spies and stubs that
     only record calls or return fixed values don't count.
   - One implementation, no stateful test double → test directly per
     Unit Testing strategy.
   - Two or more → continue at step 2.
