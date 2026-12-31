// Which steps update-gomagi takes, what they leave when one fails, how it
// reads its argument and what it exits with are tested in internal/pin, with
// go and nix as doubles. Here is only that the built command puts them
// together, and that stopping it counts as a failed step.

package test_test

import (
	"os"
	"os/exec"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/bs/internal/testsetup"
)

const pinnedFlake = "src = ./bs/gotools;\nvendorHash = \"sha256-old\";\n"

// pinned writes in repo the files that pin gomagi at v0.11.1, and go and nix
// that are these shell scripts, and returns update-gomagi to run there with
// version.
func pinned(t *testing.T, repo *testsetup.Repo, goScript, nixScript, version string) *exec.Cmd {
	t.Helper()
	repo.Write("bs/gotools/go.mod", "v0.11.1")
	repo.Write("bs/gotools/go.sum", "sum of v0.11.1")
	repo.Write("flake.nix", pinnedFlake)
	for name, script := range map[string]string{"doubles/go": goScript, "doubles/nix": nixScript} {
		repo.Write(name, "#!/bin/sh\n"+script)
		require.NoError(t, os.Chmod(repo.Path(name), 0o700), "setup: make %s runnable", name)
	}
	cmd := exec.CommandContext(t.Context(), updateGomagi, "-repo", repo.Path("."), version)
	cmd.Env = append(testsetup.Env(t), "PATH="+repo.Path("doubles")+string(os.PathListSeparator)+os.Getenv("PATH"))

	return cmd
}

// goDouble is a go whose go.mod holds the version of gomagi alone, and whose
// get moves it to v0.12.0 when it is asked for that.
const goDouble = `case "$1 $2 $3" in
"mod edit -json") printf '{"Require":[{"Path":"github.com/nao1215/gomagi","Version":"%s"}]}' "$(cat go.mod)" ;;
"get github.com/nao1215/gomagi@v0.12.0 ") printf v0.12.0 >go.mod ;;
esac
`

// filesOf returns the three files that pin gomagi.
func filesOf(t *testing.T, repo *testsetup.Repo) []string {
	t.Helper()
	var contents []string
	for _, name := range []string{"bs/gotools/go.mod", "bs/gotools/go.sum", "flake.nix"} {
		content, err := os.ReadFile(repo.Path(name))
		require.NoError(t, err, "read %s", name)
		contents = append(contents, string(content))
	}

	return contents
}

func TestUpdateGomagi_says_when_gomagi_is_there_already(t *testing.T) {
	t.Parallel()
	repo := newScope(t)
	cmd := pinned(t, repo, goDouble, "exit 1\n", "v0.11.1")

	out, code := output(t, cmd)

	require.Equal(t, "gomagi is already v0.11.1\n", out, "expected to be told it is there")
	require.Zero(t, code, "expected update-gomagi to exit 0")
	require.Equal(t, []string{"v0.11.1", "sum of v0.11.1", pinnedFlake}, filesOf(t, repo), "expected no file to change")
}

func TestUpdateGomagi_puts_the_files_back_when_it_is_stopped(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name   string
		signal syscall.Signal
	}{
		{name: "by SIGINT", signal: syscall.SIGINT},
		{name: "by SIGTERM", signal: syscall.SIGTERM},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			repo := newScope(t)
			cmd := pinned(t, repo, goDouble, "touch building\nexec sleep 60\n", "v0.12.0")
			var said strings.Builder
			cmd.Stderr = &said
			require.NoError(t, cmd.Start(), "setup: start update-gomagi")
			require.Eventually(t, func() bool {
				_, err := os.Stat(repo.Path("building"))

				return err == nil
			}, 10*time.Second, 10*time.Millisecond, "setup: nix was not run")

			require.NoError(t, cmd.Process.Signal(c.signal), "setup: stop update-gomagi")
			require.Error(t, cmd.Wait(), "expected update-gomagi to fail")

			require.Equal(t, 1, cmd.ProcessState.ExitCode(), "expected exit 1, stderr: %s", said.String())
			require.Contains(t, said.String(), "update-gomagi: find gomagi's new vendorHash:",
				"expected the step to be named")
			require.Equal(t, []string{"v0.11.1", "sum of v0.11.1", pinnedFlake}, filesOf(t, repo),
				"expected the files back")
		})
	}
}
