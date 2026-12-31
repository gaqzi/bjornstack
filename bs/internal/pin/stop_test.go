package pin_test

import (
	"context"
	"os"
	"os/signal"
	"syscall"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/bs/internal/pin"
)

func TestStoppable_is_done_after_a_signal_that_stops_the_command(t *testing.T) {
	cases := []struct {
		name   string
		signal syscall.Signal
	}{
		{name: "after SIGINT", signal: syscall.SIGINT},
		{name: "after SIGTERM", signal: syscall.SIGTERM},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			// Keeps the signal from ending the test run, also when
			// Stoppable does not catch it.
			kept := make(chan os.Signal, 1)
			signal.Notify(kept, c.signal)
			t.Cleanup(func() { signal.Stop(kept) })
			ctx, stop := pin.Stoppable(t.Context())
			t.Cleanup(stop)

			require.NoError(t, syscall.Kill(os.Getpid(), c.signal), "setup: send the signal")

			require.Eventually(t, func() bool { return ctx.Err() != nil }, 5*time.Second, time.Millisecond,
				"expected the signal to end the context")
			require.ErrorIs(t, ctx.Err(), context.Canceled)
		})
	}
}

func TestExec_ends_the_program_when_its_context_does(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 100*time.Millisecond)
	defer cancel()

	_, _, err := pin.Exec(ctx, t.TempDir(), "sleep", "60")

	require.Error(t, err, "expected the program to have been ended")
}

func TestUpdate_leaves_the_files_when_it_is_stopped(t *testing.T) {
	root := repo(t)
	before := files(t, root)
	stub := &tools{t: t, root: root}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	// Stopped as nix is about to run, which then does not.
	run := func(ctx context.Context, dir, name string, args ...string) (string, string, error) {
		if name == "nix" {
			cancel()

			return pin.Exec(ctx, dir, "sleep", "60")
		}

		return stub.run(ctx, dir, name, args...)
	}

	_, err := pin.Update(ctx, run, root, "v0.12.0")

	require.ErrorIs(t, err, context.Canceled)
	require.ErrorContains(t, err, "find gomagi's new vendorHash:", "expected the step to be named")
	require.Equal(t, before, files(t, root), "expected the files as they were")
}
