package sandbox_test

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/bs/internal/sandbox"
	"github.com/gaqzi/bjornstack/bs/internal/testsetup"
)

// shell is a command that runs script in dir with sh, with $1 as the report.
func shell(dir, script string) sandbox.Command {
	return sandbox.Command{
		Dir:  dir,
		Args: func(report string) []string { return []string{"sh", "-c", script, "sh", report} },
	}
}

func TestSandbox_Run_returns_the_report_and_removes_its_folder(t *testing.T) {
	repo := testsetup.NewRepo(t)
	temp := t.TempDir()
	t.Setenv("TMPDIR", temp)

	report, err := sandbox.New("bwrap").Run(t.Context(), shell(repo.Path("."), `echo written >"$1"`))

	require.NoError(t, err)
	require.Equal(t, "written\n", string(report), "expected what the command wrote")
	left, err := filepath.Glob(filepath.Join(temp, "*"))
	require.NoError(t, err)
	require.Empty(t, left, "expected the report's folder to be removed")
}

func TestSandbox_Run_keeps_the_report_outside_a_repository_that_holds_TMPDIR(t *testing.T) {
	repo := testsetup.NewRepo(t)
	repo.Write("tmp/file", "")
	root, err := filepath.EvalSymlinks(repo.Path("."))
	require.NoError(t, err, "setup: resolve the repository")
	// A link to it, as the folder behind the name is what counts.
	t.Setenv("TMPDIR", link(t, repo.Path("tmp")))

	report, err := sandbox.New("bwrap").Run(t.Context(), shell(repo.Path("."), `echo "$1" >"$1"`))

	require.NoError(t, err)
	require.Regexp(t, `^/tmp/bs-mutate[0-9]+/out/report\.json\n$`, string(report),
		"expected the report's folder in /tmp, not in %s", root)
}

// inside runs script closed off, in a repository of its own, and returns
// what it wrote to $1.
func inside(t *testing.T, script string) string {
	t.Helper()
	repo := testsetup.NewRepo(t)
	report, err := sandbox.New("bwrap").Run(t.Context(), shell(repo.Path("."), script))
	require.NoError(t, err, "expected the script to run")

	return string(report)
}

func TestSandbox_Run_starts_the_command_in_a_session_of_its_own(t *testing.T) {
	session := inside(t, `cut -d' ' -f6 /proc/self/stat >"$1"`)

	require.NotEqual(t, "0\n", session, "expected the session's leader to be inside, not outside")
}

func TestSandbox_Run_leaves_no_variable_of_its_caller_in_any_process_inside(t *testing.T) {
	t.Setenv("MARKER_OF_THE_CALLER", "marker-abc")

	// Only these two are kept, so that a failure prints none of the caller's
	// other variables. The command's own shows that they were read.
	found := inside(t, `cat /proc/[0-9]*/environ 2>/dev/null | tr '\0' '\n' |
grep -x -e 'MARKER_OF_THE_CALLER=.*' -e 'USER=bs-mutate' | sort -u >"$1"`)

	require.Equal(t, "USER=bs-mutate\n", found, "expected none of the caller's variables")
}

// namesIn lists what folder holds, a name a line.
func namesIn(t *testing.T, folder string) string {
	t.Helper()
	entries, err := os.ReadDir(folder)
	require.NoError(t, err, "setup: list %s", folder)
	var names strings.Builder
	for _, entry := range entries {
		names.WriteString(entry.Name() + "\n")
	}

	return names.String()
}

func TestSandbox_Run_lets_the_command_see_the_loader_in_lib64(t *testing.T) {
	outside := namesIn(t, "/lib64")

	seen := inside(t, `ls -A /lib64 >"$1"`)

	require.Equal(t, outside, seen, "expected what /lib64 holds outside")
}

// link makes a symbolic link to target in a folder of its own.
func link(t *testing.T, target string) string {
	t.Helper()
	name := filepath.Join(t.TempDir(), "link")
	require.NoError(t, os.Symlink(target, name), "setup: link to %s", target)

	return name
}

// resolved is a new folder under the name it has without symbolic links.
func resolved(t *testing.T) string {
	t.Helper()
	folder, err := filepath.EvalSymlinks(t.TempDir())
	require.NoError(t, err, "setup: resolve a folder")

	return folder
}

func TestSandbox_Run_starts_the_command_with_only_what_it_passes_on_and_sets(t *testing.T) {
	repo := testsetup.NewRepo(t)
	linker, libraries := resolved(t), resolved(t)
	t.Setenv("SECRET_TOKEN", "abc")
	t.Setenv("FLAKE_DEV_SHELL", "shell")
	t.Setenv("IN_NIX_SHELL", "impure")
	t.Setenv("NIX_LD", link(t, linker))
	t.Setenv("NIX_LD_LIBRARY_PATH", link(t, libraries)+":/no/such/folder")
	t.Setenv("PASSED", "on")
	t.Setenv("NOT_SET", "")
	require.NoError(t, os.Unsetenv("NOT_SET"), "setup: unset a variable")
	cmd := sandbox.Command{
		Dir:  repo.Path("."),
		Args: func(report string) []string { return []string{"cp", "/proc/self/environ", report} },
		Pass: []string{"PASSED", "NOT_SET"},
		Env:  []string{"SET=yes"},
	}

	report, err := sandbox.New("bwrap").Run(t.Context(), cmd)

	require.NoError(t, err)
	variables := strings.Split(strings.TrimSuffix(string(report), "\x00"), "\x00")
	variables = slices.DeleteFunc(variables, func(v string) bool {
		return strings.HasPrefix(v, "PATH=") || strings.HasPrefix(v, "PWD=")
	})
	require.ElementsMatch(t, []string{
		"HOME=/tmp/home", "USER=bs-mutate", "TMPDIR=/tmp",
		"FLAKE_DEV_SHELL=shell", "IN_NIX_SHELL=impure",
		"NIX_LD=" + linker, "NIX_LD_LIBRARY_PATH=" + libraries + ":/no/such/folder",
		"PASSED=on", "SET=yes",
	}, variables, "expected these variables and no other")
}

func TestSandbox_Run_gives_the_command_made_up_hosts_and_users_it_cannot_write(t *testing.T) {
	uid, gid := os.Getuid(), os.Getgid()

	files := inside(t, `cat /etc/hosts /etc/passwd /etc/group >"$1"
for f in /etc/hosts /etc/passwd /etc/group; do if (echo >>"$f") 2>/dev/null; then echo "wrote $f" >>"$1"; fi; done`)

	require.Equal(t, fmt.Sprintf("127.0.0.1 localhost\n::1 localhost\n"+
		"bs-mutate:x:%d:%d::/tmp/home:/bin/sh\n"+
		"bs-mutate:x:%d:\n", uid, gid, gid), files, "expected these files, read-only")
}

func TestSandbox_Run_keeps_what_is_written_in_a_kept_folder_and_cannot_write_a_read_one(t *testing.T) {
	repo := testsetup.NewRepo(t)
	kept := filepath.Join(t.TempDir(), "not", "there")
	read := t.TempDir()
	cmd := shell(repo.Path("."), fmt.Sprintf(`echo >>%q/runs; (echo >"%s/written") 2>/dev/null; wc -l <%q/runs >"$1"`,
		kept, read, kept))
	cmd.Keep, cmd.Read = []string{kept}, []string{read, "/no/such/folder"}
	_, err := sandbox.New("bwrap").Run(t.Context(), cmd)
	require.NoError(t, err, "setup: run a first time")

	report, err := sandbox.New("bwrap").Run(t.Context(), cmd)

	require.NoError(t, err)
	require.Equal(t, "2\n", string(report), "expected the second run to find what the first wrote")
	require.NoFileExists(t, filepath.Join(read, "written"), "expected nothing written in the folder to read")
}

func TestSandbox_Run_runs_in_a_folder_reached_through_a_link(t *testing.T) {
	repo := testsetup.NewRepo(t)
	repo.Write("module/file", "found\n")

	report, err := sandbox.New("bwrap").Run(t.Context(), shell(link(t, repo.Path("module")), `cat file >"$1"`))

	require.NoError(t, err)
	require.Equal(t, "found\n", string(report), "expected the command to run in the folder")
}

// folderOf is the folder of the program name, without symbolic links.
func folderOf(t *testing.T, name string) string {
	t.Helper()
	path, err := exec.LookPath(name)
	require.NoError(t, err, "setup: find %s", name)
	folder, err := filepath.EvalSymlinks(filepath.Dir(path))
	require.NoError(t, err, "setup: resolve the folder of %s", name)

	return folder
}

// mkdir makes the folder name in parent.
func mkdir(t *testing.T, parent, name string) string {
	t.Helper()
	folder := filepath.Join(parent, name)
	require.NoError(t, os.Mkdir(folder, 0o750), "setup: make the folder %s", name)

	return folder
}

func TestSandbox_Run_names_on_PATH_only_the_folders_it_lets_the_command_see(t *testing.T) {
	repo := testsetup.NewRepo(t)
	bwrap := filepath.Join(folderOf(t, "bwrap"), "bwrap")
	sh, git := folderOf(t, "sh"), folderOf(t, "git")
	above := resolved(t)
	home := mkdir(t, above, "home")
	underHome := mkdir(t, home, "bin")
	linked, relative := resolved(t), resolved(t)
	t.Setenv("HOME", link(t, home))
	t.Setenv("PATH", strings.Join([]string{
		sh, git,
		link(t, linked), underHome, ".",
		"/no/such/folder", "/", home, link(t, home), above, "/run", "/run/user",
	}, ":"))
	t.Chdir(relative)

	report, err := sandbox.New(bwrap).Run(t.Context(), shell(repo.Path("."), `echo "$PATH" >"$1"`))

	require.NoError(t, err)
	require.Equal(t, strings.Join([]string{sh, git, linked, underHome, relative}, ":")+"\n", string(report),
		"expected the folders under their resolved names and none that would open too much")
}

func TestSandbox_Run_leaves_off_PATH_what_would_hide_what_it_makes_itself(t *testing.T) {
	repo := testsetup.NewRepo(t)
	bwrap := filepath.Join(folderOf(t, "bwrap"), "bwrap")
	sh, git := folderOf(t, "sh"), folderOf(t, "git")
	// Outside /tmp, so that /tmp is not left out for being above it.
	t.Setenv("HOME", "/no/such/home")
	t.Setenv("PATH", strings.Join([]string{sh, git, "/tmp", link(t, "/tmp"), "/etc", "/proc", "/dev"}, ":"))

	report, err := sandbox.New(bwrap).Run(t.Context(), shell(repo.Path("."), `echo "$PATH" >"$1"`))

	require.NoError(t, err)
	require.Equal(t, sh+":"+git+"\n", string(report), "expected only the folders that hide nothing")
}

func TestSandbox_Run_runs_nothing_when_the_repository_would_show_the_home_folder(t *testing.T) {
	cases := []struct {
		name, home string
	}{
		{name: "when it is the home folder", home: "."},
		{name: "when it is above the home folder", home: "users/me"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			repo := testsetup.NewRepo(t)
			repo.Write("users/me/file", "")
			root, err := filepath.EvalSymlinks(repo.Path("."))
			require.NoError(t, err, "setup: resolve the repository")
			t.Setenv("HOME", link(t, repo.Path(c.home)))
			kept := t.TempDir()
			cmd := shell(repo.Path("."), fmt.Sprintf(`echo >%q/ran; echo >"$1"`, kept))
			cmd.Keep = []string{kept}

			_, err = sandbox.New("bwrap").Run(t.Context(), cmd)

			var setup *sandbox.SetupError
			require.ErrorAs(t, err, &setup)
			require.Equal(t, "the repository folder "+root+" is the home folder or above it", setup.Message,
				"expected to be told which folder")
			require.NoFileExists(t, filepath.Join(kept, "ran"), "expected the command not to have run")
		})
	}
}

func TestSandbox_Run_runs_nothing_for_a_worktree_whose_git_folder_is_the_home_folder(t *testing.T) {
	repo := testsetup.NewRepo(t)
	repo.Git("commit", "--quiet", "--allow-empty", "--message", "setup")
	linked := repo.Worktree()
	folder, err := filepath.EvalSymlinks(repo.Path(".git"))
	require.NoError(t, err, "setup: resolve git's folder")
	t.Setenv("HOME", link(t, folder))
	kept := t.TempDir()
	cmd := shell(linked.Path("."), fmt.Sprintf(`echo >%q/ran; echo >"$1"`, kept))
	cmd.Keep = []string{kept}

	_, err = sandbox.New("bwrap").Run(t.Context(), cmd)

	var setup *sandbox.SetupError
	require.ErrorAs(t, err, &setup)
	require.Equal(t, "the repository folder "+folder+" is the home folder or above it", setup.Message,
		"expected to be told which folder")
	require.NoFileExists(t, filepath.Join(kept, "ran"), "expected the command not to have run")
}

func TestSandbox_Run_fails_when_the_command_does_also_with_a_report_written(t *testing.T) {
	repo := testsetup.NewRepo(t)

	report, err := sandbox.New("bwrap").Run(t.Context(), shell(repo.Path("."), `echo written >"$1"; exit 1`))

	require.ErrorContains(t, err, "exit status 1")
	require.NotContains(t, err.Error(), "close off", "expected the failure to be the command's own")
	require.Nil(t, report, "expected no report from a failed run")
}

func TestSandbox_Run_passes_on_what_the_command_writes_on_stderr_when_it_fails(t *testing.T) {
	repo := testsetup.NewRepo(t)
	var stderr strings.Builder
	cmd := shell(repo.Path("."), `echo broken >&2; exit 1`)
	cmd.Stderr = &stderr

	_, err := sandbox.New("bwrap").Run(t.Context(), cmd)

	var failed *sandbox.CommandError
	require.ErrorAs(t, err, &failed, "expected the failure to be the command's")
	require.Equal(t, "broken\n", stderr.String(), "expected the command's stderr")
}

func TestSandbox_Run_says_what_stopped_it_closing_off_the_command(t *testing.T) {
	cases := []struct {
		name, bwrap, program, says string
	}{
		{
			name: "in bubblewrap's words", bwrap: "bwrap", program: "no-such-program",
			says: "bwrap: execvp no-such-program: No such file or directory",
		},
		{
			name: "when there is no bubblewrap", bwrap: "/no/such/bwrap", program: "true",
			says: "fork/exec /no/such/bwrap: no such file or directory",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			repo := testsetup.NewRepo(t)
			cmd := sandbox.Command{Dir: repo.Path("."), Args: func(string) []string { return []string{c.program} }}

			_, err := sandbox.New(c.bwrap).Run(t.Context(), cmd)

			var setup *sandbox.SetupError
			require.ErrorAs(t, err, &setup)
			require.ErrorContains(t, setup, "cannot close off the tests: "+c.says)
		})
	}
}
