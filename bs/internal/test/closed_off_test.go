// What a test of mutated code can reach is shown only by the real run, so
// each thing it cannot reach is tried here from inside one. Which folders on
// PATH and which variables are let in are the unit tests of internal/sandbox,
// and the refusal on a Mac is one of internal/cli.

package test_test

import (
	"fmt"
	"io/fs"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/bs/internal/testsetup"
)

// unnoticed is how the entry of the change no test notices starts.
const unnoticed = "calc/calc.go:6\n    if score > 100 {\n"

// outsideProcess starts a process that bs-mutate did not start.
func outsideProcess(t *testing.T) *exec.Cmd {
	t.Helper()
	process := exec.CommandContext(t.Context(), "sleep", "600")
	require.NoError(t, process.Start(), "setup: start the outside process")
	t.Cleanup(func() {
		require.NoError(t, process.Process.Kill(), "stop the outside process")
		require.Error(t, process.Wait(), "expected it to have been killed")
	})

	return process
}

// running says whether the process pid has not ended.
func running(t *testing.T, pid int) bool {
	t.Helper()
	stat, err := os.ReadFile(fmt.Sprintf("/proc/%d/stat", pid))
	if os.IsNotExist(err) {
		return false
	}
	require.NoError(t, err, "read the state of process %d", pid)

	return !strings.Contains(string(stat), ") Z ")
}

// outsideServer listens on 127.0.0.1 and accepts nothing by itself, so a
// connection made to it waits to be accepted.
func outsideServer(t *testing.T) *net.TCPListener {
	t.Helper()
	server, err := net.ListenTCP("tcp4", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)})
	require.NoError(t, err, "setup: listen outside")
	t.Cleanup(func() { _ = server.Close() })

	return server
}

// socketUnderRun returns a socket under /run: one of the test's own where it
// may make one, and else one that is there.
func socketUnderRun(t *testing.T) string {
	t.Helper()
	path := fmt.Sprintf("/run/user/%d/bs-mutate-test-%d.sock", os.Getuid(), os.Getpid())
	// Closing the listener removes the socket.
	if listener, err := net.ListenUnix("unix", &net.UnixAddr{Name: path, Net: "unix"}); err == nil {
		t.Cleanup(func() { _ = listener.Close() })

		return path
	}
	var found string
	err := filepath.WalkDir("/run", func(path string, entry fs.DirEntry, err error) error {
		if err == nil && entry.Type() == fs.ModeSocket {
			found = path

			return fs.SkipAll
		}

		return nil // a folder this user may not read
	})
	require.NoError(t, err, "setup: look for a socket under /run")
	require.NotEmpty(t, found, "setup: expected a socket under /run")

	return found
}

// removeLeft removes, when the test ends, the file a run should not have left.
func removeLeft(t *testing.T, name string) {
	t.Helper()
	t.Cleanup(func() {
		if err := os.Remove(name); !os.IsNotExist(err) {
			require.NoError(t, err, "remove %s", name)
		}
	})
}

func TestClosedOff_a_test_cannot_reach_the_machine(t *testing.T) {
	t.Parallel()
	repo := newScope(t)
	outside := outsideProcess(t)
	server := outsideServer(t)
	home := t.TempDir()
	secret := filepath.Join(home, "secret")
	require.NoError(t, os.WriteFile(secret, []byte("secret"), 0o600), "setup: write a file in the home folder")
	socket := socketUnderRun(t)
	// A /dev that is the machine's would take this file.
	shared := fmt.Sprintf("/dev/shm/bs-mutate-test-%d", os.Getpid())
	removeLeft(t, shared)
	repo.Write("svc/calc/calc.go", testsetup.CalcUnnoticed)
	repo.Write("svc/calc/probe_test.go", testsetup.Probe(fmt.Sprintf(`
	_ = syscall.Kill(%d, syscall.SIGKILL)
	if conn, err := net.Dial("tcp", %q); err == nil {
		_ = conn.Close()
	}
	if token := os.Getenv("SECRET_TOKEN"); token != "" {
		t.Fatal("the secret is here: ", token)
	}
	for _, path := range []string{%q, %q} {
		if _, err := os.Stat(path); err == nil {
			t.Fatal("this is seen: ", path)
		}
	}
	userHome, err := os.UserHomeDir()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(userHome+"/written", nil, 0o600); err != nil {
		t.Fatal(err)
	}
	_ = os.WriteFile(%q, nil, 0o600)
	if err := os.WriteFile(%q, nil, 0o600); err != nil {
		t.Fatal(err)
	}`,
		outside.Process.Pid, server.Addr(), secret, socket, filepath.Join(home, "written"), shared),
		"net", "os", "syscall"))
	cmd := bsCommand(t, repo.Path("svc"))
	// go writes its telemetry in the config folder, which is otherwise under
	// HOME and still written to when the test removes it.
	cmd.Env = append(cmd.Env, "SECRET_TOKEN=abc", "HOME="+home, "XDG_CONFIG_HOME="+cacheHome)

	out, code := output(t, cmd)

	require.Contains(t, out, unnoticed, "expected the unnoticed line to be listed")
	require.Zero(t, code, "expected bs-mutate to exit 0")
	require.True(t, running(t, outside.Process.Pid), "expected the outside process to be running still")
	require.NoError(t, server.SetDeadline(time.Now().Add(100*time.Millisecond)))
	_, err := server.Accept()
	require.ErrorIs(t, err, os.ErrDeadlineExceeded, "expected the outside server to have got no connection")
	require.NoFileExists(t, filepath.Join(home, "written"), "expected no such file in the home folder")
	require.NoFileExists(t, shared, "expected /dev to be the run's own")
}

func TestClosedOff_nothing_runs_when_the_tests_cannot_be_closed_off(t *testing.T) {
	t.Parallel()
	repo := newScope(t)
	ran := filepath.Join(t.TempDir(), "ran")
	repo.Write("svc/calc/calc.go", testsetup.CalcUnnoticed)
	repo.Write("svc/calc/probe_test.go", testsetup.Probe(fmt.Sprintf(`
	if err := os.WriteFile(%q, nil, 0o600); err != nil {
		t.Fatal(err)
	}`, ran), "os"))
	// Inside this bubblewrap no other can make a namespace.
	cmd := bsCommand(t, repo.Path("svc"))
	outer := exec.CommandContext(t.Context(), "bwrap", "--unshare-user", "--disable-userns", "--dev-bind", "/", "/",
		"--", binary)
	outer.Dir, outer.Env = cmd.Dir, cmd.Env
	var stderr strings.Builder
	outer.Stderr = &stderr

	out, err := outer.Output()

	require.Error(t, err, "expected bs-mutate to fail")
	require.Equal(t, 1, outer.ProcessState.ExitCode(), "expected bs-mutate to exit 1, stderr: %s", stderr.String())
	require.True(t, strings.HasPrefix(stderr.String(), "bs-mutate: cannot close off the tests: bwrap: "),
		"expected bubblewrap's message, got: %s", stderr.String())
	require.Empty(t, string(out), "expected nothing on stdout")
	require.NoFileExists(t, ran, "expected no test to have run")
}

func TestClosedOff_nothing_runs_in_a_repository_that_is_the_home_folder(t *testing.T) {
	t.Parallel()
	repo := newScope(t)
	ran := filepath.Join(t.TempDir(), "ran")
	repo.Write("svc/calc/calc.go", testsetup.CalcUnnoticed)
	repo.Write("svc/calc/probe_test.go", testsetup.Probe(fmt.Sprintf(`
	if err := os.WriteFile(%q, nil, 0o600); err != nil {
		t.Fatal(err)
	}`, ran), "os"))
	cmd := bsCommand(t, repo.Path("svc"))
	// go writes its telemetry in the config folder, which is otherwise under
	// HOME and still written to when the test removes it.
	cmd.Env = append(cmd.Env, "HOME="+repo.Path("."), "XDG_CONFIG_HOME="+cacheHome)
	var stderr strings.Builder
	cmd.Stderr = &stderr

	out, err := cmd.Output()

	require.Error(t, err, "expected bs-mutate to fail")
	require.Equal(t, 1, cmd.ProcessState.ExitCode(), "expected bs-mutate to exit 1, stderr: %s", stderr.String())
	require.True(t, strings.HasPrefix(stderr.String(), "bs-mutate: cannot close off the tests: "),
		"expected to be told why, got: %s", stderr.String())
	require.Empty(t, string(out), "expected nothing on stdout")
	require.NoFileExists(t, ran, "expected no test to have run")
}

func TestClosedOff_a_test_finds_what_it_needs(t *testing.T) {
	t.Parallel()
	repo := newScope(t)
	scripts := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(scripts, "probe-script"), []byte("#!/bin/sh\necho ran\n"), 0o700),
		"setup: write a script")
	repo.Write("svc/calc/calc.go", testsetup.CalcUnnoticed)
	repo.Write("svc/calc/probe_test.go", testsetup.Probe(`
	listener, err := net.Listen("tcp", "localhost:0")
	if err != nil {
		t.Fatal(err)
	}
	conn, err := net.Dial("tcp", listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	_ = conn.Close()
	_ = listener.Close()
	if who, err := user.Current(); err != nil || who.Username != "bs-mutate" {
		t.Fatal("who runs this: ", who, err)
	}
	folder := t.TempDir()
	for _, args := range [][]string{{"init"}, {"commit", "--allow-empty", "-m", "probe"}} {
		git := exec.Command("git", args...)
		git.Dir = folder
		git.Env = []string{"PATH=" + os.Getenv("PATH"), "HOME=" + os.Getenv("HOME")}
		if out, err := git.CombinedOutput(); err != nil {
			t.Fatal(err, string(out))
		}
	}
	if out, err := exec.Command("probe-script").Output(); err != nil || string(out) != "ran\n" {
		t.Fatal("the script: ", string(out), err)
	}`, "net", "os", "os/exec", "os/user"))
	cmd := bsCommand(t, repo.Path("svc"))
	cmd.Env = append(cmd.Env, "CGO_ENABLED=0", "PATH="+scripts+string(os.PathListSeparator)+os.Getenv("PATH"))

	out, code := output(t, cmd)

	require.Contains(t, out, unnoticed, "expected the unnoticed line to be listed")
	require.Zero(t, code, "expected bs-mutate to exit 0, which it does not when the probe fails")
}

func TestClosedOff_a_PATH_folder_that_would_hide_what_the_sandbox_makes_is_left_out(t *testing.T) {
	t.Parallel()
	repo := newScope(t)
	repo.Write("svc/calc/calc.go", testsetup.CalcUnnoticed)
	// The made-up /etc/passwd and the home folder's .gitconfig are under the
	// two, and PATH is not to name them.
	repo.Write("svc/calc/probe_test.go", testsetup.Probe(`
	for _, folder := range filepath.SplitList(os.Getenv("PATH")) {
		if folder == "/tmp" || folder == "/etc" {
			t.Fatal("PATH names ", folder)
		}
	}
	if _, err := os.Stat("/tmp/home/.gitconfig"); err != nil {
		t.Fatal(err)
	}`, "os", "path/filepath"))
	cmd := bsCommand(t, repo.Path("svc"))
	cmd.Env = append(cmd.Env, "PATH="+os.Getenv("PATH")+string(os.PathListSeparator)+"/tmp:/etc")

	out, code := output(t, cmd)

	require.Contains(t, out, unnoticed, "expected the unnoticed line to be listed")
	require.Zero(t, code, "expected bs-mutate to exit 0, which it does not when the probe fails")
}

func TestClosedOff_a_linked_worktree_is_checked_as_a_main_checkout_is(t *testing.T) {
	t.Parallel()
	repo := newScope(t).Worktree()
	repo.Write("svc/calc/calc.go", testsetup.CalcUnnoticed)
	repo.Write("svc/calc/probe_test.go", testsetup.Probe(`
	if out, err := exec.Command("git", "commit", "--allow-empty", "-m", "probe").CombinedOutput(); err != nil {
		t.Fatal(err, string(out))
	}`, "os/exec"))
	head := repo.Git("rev-parse", "HEAD")

	out, code := bsMutate(t, repo.Path("svc"))

	require.Contains(t, out, unnoticed, "expected the unnoticed line to be listed")
	require.Zero(t, code, "expected bs-mutate to exit 0")
	require.Equal(t, head, repo.Git("rev-parse", "HEAD"), "expected HEAD to be the commit it was")
}

// filesIn lists the files under folder.
func filesIn(t *testing.T, folder string) []string {
	t.Helper()
	var files []string
	require.NoError(t, filepath.WalkDir(folder, func(path string, entry fs.DirEntry, err error) error {
		if err == nil && !entry.IsDir() {
			files = append(files, path)
		}

		return err
	}), "list the files in %s", folder)

	return files
}

func TestClosedOff_a_test_cannot_change_the_work_folder(t *testing.T) {
	t.Parallel()
	repo := newScope(t)
	repo.Write("svc/notes.txt", "keep me\n")
	repo.Commit()
	repo.Write("svc/calc/calc.go", testsetup.CalcUnnoticed)
	repo.Write("svc/calc/probe_test.go", testsetup.Probe(`
	if err := os.WriteFile("written", nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.RemoveAll("../notes.txt"); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command("git", "commit", "--allow-empty", "-m", "probe").CombinedOutput(); err != nil {
		t.Fatal(err, string(out))
	}`, "os", "os/exec"))
	status := repo.Git("status", "--porcelain")
	head := repo.Git("rev-parse", "HEAD")

	out, code := bsMutate(t, repo.Path("svc"))

	require.Contains(t, out, unnoticed, "expected the unnoticed line to be listed")
	require.Zero(t, code, "expected bs-mutate to exit 0")
	require.Equal(t, status, repo.Git("status", "--porcelain"), "expected git status to show nothing new")
	require.FileExists(t, repo.Path("svc/notes.txt"), "expected the committed file to be there still")
	require.Equal(t, head, repo.Git("rev-parse", "HEAD"), "expected HEAD to be the commit it was")

	built := filesIn(t, filepath.Join(cacheHome, "bs-mutate", "go-build"))
	require.NotEmpty(t, built, "expected the build cache to be kept after the run")

	_, code = bsMutate(t, repo.Path("svc"))

	require.Zero(t, code, "expected the second run to exit 0")
	require.Subset(t, filesIn(t, filepath.Join(cacheHome, "bs-mutate", "go-build")), built,
		"expected the first run's files to be there after the second")
}
