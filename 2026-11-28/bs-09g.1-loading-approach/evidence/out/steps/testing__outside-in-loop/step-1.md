# Outside-In Development Loop, step step-1
TENET: Many More Much Smaller Steps

1. Write the happy path integration test. Before any implementation
   exists, write a black box integration test that exercises the
   feature's success path through its public interface. This test
   fails — the feature doesn't exist yet. The failing test defines
   "done."
   - Good: the test enters where a user would, through the feature's
     entry point; such as an HTTP request to the handler, or a message
     published to the consumer's queue.
