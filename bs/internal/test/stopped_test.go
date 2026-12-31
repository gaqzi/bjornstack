// What is left when bs-mutate is stopped is shown only by stopping the real
// one while a test of the run is running.

package test_test

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/bs/internal/testsetup"
)

// processes lists the processes of the machine whose command line holds text.
func processes(t *testing.T, text string) []int {
	t.Helper()
	names, err := filepath.Glob("/proc/[0-9]*/cmdline")
	require.NoError(t, err, "list the processes")
	var found []int
	for _, name := range names {
		line, err := os.ReadFile(name)
		if err != nil || !bytes.Contains(bytes.ReplaceAll(line, []byte{0}, []byte(" ")), []byte(text)) {
			continue // it may have ended since it was listed
		}
		pid, err := strconv.Atoi(filepath.Base(filepath.Dir(name)))
		require.NoError(t, err, "read the number of %s", name)
		found = append(found, pid)
	}

	return found
}

// killLeft stops, when the test ends, what a run that should have ended left.
func killLeft(t *testing.T, texts ...string) {
	t.Helper()
	t.Cleanup(func() {
		for _, text := range texts {
			for _, pid := range processes(t, text) {
				if err := syscall.Kill(pid, syscall.SIGKILL); !errors.Is(err, syscall.ESRCH) {
					require.NoError(t, err, "stop process %d, which was left", pid)
				}
			}
		}
	})
}

func TestStopped_no_process_of_the_run_is_left(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name    string
		signal  syscall.Signal
		exit    int
		removes bool
	}{
		{name: "after SIGINT", signal: syscall.SIGINT, exit: 130, removes: true},
		{name: "after SIGTERM", signal: syscall.SIGTERM, exit: 143, removes: true},
		// Nothing of bs-mutate runs after SIGKILL, so its folder stays.
		{name: "after SIGKILL", signal: syscall.SIGKILL, exit: -1, removes: false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			repo := newScope(t)
			// No other process sleeps for this long.
			sleeper := fmt.Sprintf("sleep 600.%d%d", os.Getpid(), int(c.signal))
			repo.Write("svc/calc/calc.go", testsetup.CalcUnnoticed)
			repo.Write("svc/calc/probe_test.go", testsetup.Probe(fmt.Sprintf(`
	if err := exec.Command("sleep", %q).Run(); err != nil {
		t.Fatal(err)
	}`, strings.TrimPrefix(sleeper, "sleep ")), "os/exec"))
			killLeft(t, sleeper, repo.Path("."))
			temp := t.TempDir()
			cmd := bsCommand(t, repo.Path("svc"))
			cmd.Env = append(cmd.Env, "TMPDIR="+temp)
			var stdout strings.Builder
			cmd.Stdout = &stdout
			require.NoError(t, cmd.Start(), "setup: start bs-mutate")
			require.Eventually(t, func() bool { return len(processes(t, sleeper)) > 0 }, time.Minute,
				50*time.Millisecond, "setup: expected the test of the run to sleep")

			require.NoError(t, cmd.Process.Signal(c.signal), "send the signal")
			require.Error(t, cmd.Wait(), "expected bs-mutate not to end well")

			require.Eventually(t, func() bool {
				return len(processes(t, sleeper))+len(processes(t, repo.Path("."))) == 0
			}, 10*time.Second, 50*time.Millisecond, "expected no process of the run to be left")
			require.Equal(t, c.exit, cmd.ProcessState.ExitCode(), "expected this exit code")
			require.Empty(t, stdout.String(), "expected no list")
			left, err := filepath.Glob(filepath.Join(temp, "bs-mutate*"))
			require.NoError(t, err)
			require.Equal(t, c.removes, len(left) == 0, "expected the report's folder to be removed: %t", c.removes)
		})
	}
}
