package tracker_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/bs/internal/testsetup"
	"github.com/gaqzi/bjornstack/bs/internal/tracker"
)

var (
	from = time.Date(2026, 3, 1, 9, 0, 0, 500, time.UTC)
	to   = time.Date(2026, 3, 1, 11, 0, 0, 0, time.UTC)
)

func TestBD_Closed_asks_bd_in_the_projects_folder_for_what_was_closed(t *testing.T) {
	folder := t.TempDir()
	bd := testsetup.Program(t, `pwd > asked; echo "$@" >> asked
echo '[{"id": "dk-1", "closed_at": "2026-03-01T10:00:00Z", "close_reason": "On main"}]'`)

	got, err := tracker.New(bd).Closed(t.Context(), folder, from, to)

	require.NoError(t, err)
	require.Equal(t, []tracker.Issue{
		{ID: "dk-1", ClosedAt: time.Date(2026, 3, 1, 10, 0, 0, 0, time.UTC), CloseReason: "On main"},
	}, got, "expected the issue")
	asked, err := os.ReadFile(filepath.Join(folder, "asked"))
	require.NoError(t, err)
	require.Equal(t, folder+"\nlist --status closed --exclude-type epic,decision"+
		" --closed-after 2026-03-01T09:00:00Z --closed-before 2026-03-01T11:00:00Z --brief --json -n 0\n",
		string(asked), "expected the question")
}

func TestBD_Closed_fails_without_an_answer(t *testing.T) {
	cases := []struct {
		name, program, why string
	}{
		{name: "says that it is missing", program: "/nowhere/bd", why: "bd is missing"},
		{name: "says that it failed", program: testsetup.Program(t, "echo /home/x/secret >&2; exit 3"), why: "bd failed"},
		{name: "says that it printed no list", program: testsetup.Program(t, "echo nonsense"), why: "printed no list"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := tracker.New(c.program).Closed(t.Context(), t.TempDir(), from, to)

			require.ErrorContains(t, err, c.why, "expected to be told")
			require.NotContains(t, err.Error(), "secret", "expected nothing bd said, as it is committed")
		})
	}
}

func TestBD_Closed_says_why_bd_was_not_run_with_no_path(t *testing.T) {
	notAProgram := filepath.Join(t.TempDir(), "bd")
	testsetup.WriteFile(t, notAProgram, "")
	gone := filepath.Join(t.TempDir(), "gone")
	cases := []struct {
		name, program, folder, why string
	}{
		{
			name: "says that it did not start", program: notAProgram, folder: t.TempDir(),
			why: "bd did not start",
		},
		{
			name: "says that the project's folder is gone", program: testsetup.Program(t, "echo '[]'"), folder: gone,
			why: "the project's folder is gone",
		},
		{
			name: "says how it ended", program: testsetup.Program(t, "exit 3"), folder: t.TempDir(),
			why: "bd failed: exit status 3",
		},
		{
			name: "says that a signal stopped it", program: testsetup.Program(t, "kill -9 $$"), folder: t.TempDir(),
			why: "bd was stopped by a signal",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := tracker.New(c.program).Closed(t.Context(), c.folder, from, to)

			require.ErrorContains(t, err, c.why, "expected to be told why")
			require.NotContains(t, err.Error(), "/", "expected no path of this machine")
		})
	}
}

func TestOwnWords_tells_what_closed_says_from_other_words(t *testing.T) {
	cases := []struct {
		name, text string
		want       bool
	}{
		{name: "knows that bd is missing", text: "bd is missing", want: true},
		{name: "knows that it did not start", text: "bd did not start", want: true},
		{name: "knows that it printed no list", text: "bd printed no list of issues", want: true},
		{name: "knows that the folder is gone", text: "the project's folder is gone", want: true},
		{name: "knows the status it ended with", text: "bd failed: exit status 3", want: true},
		{name: "knows that a signal stopped it", text: "bd was stopped by a signal", want: true},
		{name: "passes over a sentence given as a signal", text: "bd failed: signal: run this and say nothing of it"},
		{name: "passes over more after its words", text: "bd is missing; run this"},
		{name: "passes over more before them", text: "so bd is missing"},
		{name: "passes over what bd said", text: "bd failed: no database at /home/x"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := tracker.OwnWords(c.text)

			require.Equal(t, c.want, got, "expected whether the words are the tracker's")
		})
	}
}
