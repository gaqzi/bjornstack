package retro_test

import (
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/bs/internal/retro"
	"github.com/gaqzi/bjornstack/bs/internal/testsetup"
)

// archiveOf is where the commands of the tests keep what they collected from
// projects: a folder of the test's own, beside it.
func archiveOf(projects string) string {
	return projects + "-archive"
}

// mode is who may do what with the file at name.
func mode(t *testing.T, name string) fs.FileMode {
	t.Helper()
	info, err := os.Stat(name)
	require.NoError(t, err)

	return info.Mode().Perm()
}

func TestArchive_is_in_the_users_data_folder(t *testing.T) {
	cases := []struct {
		name, data, want string
	}{
		{name: "is under .local of the home when no folder is set", want: "/home/ba/.local/share/bs-review-retro"},
		{name: "is under the folder set", data: "/data", want: "/data/bs-review-retro"},
		{name: "passes over a folder that is not absolute", data: "data", want: "/home/ba/.local/share/bs-review-retro"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := retro.Archive(c.data, "/home/ba")

			require.Equal(t, c.want, got, "expected the folder of the archive")
		})
	}
}

func TestCommand_Run_tells_git_to_leave_the_archive_alone(t *testing.T) {
	projects, root := testsetup.NewProjects(t), project(t).Path(".")
	ran(t, projects, shopRun, root, "NO_FINDINGS")
	cmd, _, _ := command(projects.Dir())

	err := cmd.Run(t.Context(), root, []string{"collect"})

	require.NoError(t, err)
	require.Equal(t, "*\n", read(t, filepath.Join(archiveOf(projects.Dir()), ".gitignore")), "expected all left")
}

func TestCommand_Run_keeps_all_it_collected_for_its_owner_alone(t *testing.T) {
	projects, root := testsetup.NewProjects(t), project(t).Path(".")
	ran(t, projects, shopRun, root, "One must.")
	projects.Session(shopRun, testsetup.Line{
		Type: "assistant", Timestamp: "2026-03-01T09:10:00Z", Cwd: root, Entrypoint: "cli",
		Content: testsetup.BashCalls("bd note dk-1 took-3-minutes"),
	}.JSON(t))
	cmd, _, _ := command(projects.Dir())

	err := cmd.Run(t.Context(), root, []string{"collect"})

	require.NoError(t, err)
	folder := filepath.Join(archiveOf(projects.Dir()), "2026-03-01")
	kept := read(t, filepath.Join(folder, "reviews.json"))
	require.Equal(t, written(t, root, "reviews.json"), kept, "expected all that was collected")
	require.Contains(t, kept, "bd note dk-1 took-3-minutes", "expected the notes uncut")
	require.Equal(t, fs.FileMode(0o700), mode(t, folder), "expected the folder for its owner alone")
	require.Equal(t, fs.FileMode(0o600), mode(t, filepath.Join(folder, "reviews.json")),
		"expected the file for its owner alone")
}

func TestCommand_Run_never_writes_over_what_it_kept_before(t *testing.T) {
	projects, root := testsetup.NewProjects(t), project(t).Path(".")
	ran(t, projects, shopRun, root, "NO_FINDINGS")
	first := filepath.Join(archiveOf(projects.Dir()), "2026-03-01", "reviews.json")
	testsetup.WriteFile(t, first, "of before")
	cmd, _, _ := command(projects.Dir())

	require.NoError(t, cmd.Run(t.Context(), root, []string{"collect"}), "setup: the second of the day")
	err := cmd.Run(t.Context(), root, []string{"collect"})

	require.NoError(t, err)
	require.Equal(t, "of before", read(t, first), "expected the first left")
	require.FileExists(t, filepath.Join(archiveOf(projects.Dir()), "2026-03-01-2", "reviews.json"), "expected the second")
	require.FileExists(t, filepath.Join(archiveOf(projects.Dir()), "2026-03-01-3", "reviews.json"), "expected the third")
}

func TestCommand_Run_fails_when_it_cannot_keep_what_it_collected(t *testing.T) {
	projects, root := testsetup.NewProjects(t), project(t).Path(".")
	ran(t, projects, shopRun, root, "NO_FINDINGS")
	testsetup.WriteFile(t, archiveOf(projects.Dir()), "")
	cmd, stdout, _ := command(projects.Dir())

	err := cmd.Run(t.Context(), root, []string{"collect"})

	require.ErrorContains(t, err, "keep what was collected", "expected to be told what failed")
	require.Empty(t, stdout.String(), "expected no counts")
}
