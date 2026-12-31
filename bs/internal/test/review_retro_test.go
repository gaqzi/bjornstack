// What a run, a report and a round are is tested in internal/review, how
// transcripts are read in internal/transcript, and what collect writes, prints
// and refuses in internal/retro. Here is only that the built command puts
// them together: one review read, and the fault of finding no transcript.

package test_test

import (
	"encoding/json/v2"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/bs/internal/testsetup"
)

// reviewRetro is the built bs-review-retro.
var reviewRetro string

// collect runs collect over projects in the folder dir, with a home of its own,
// and returns what it printed and its exit code.
func collect(t *testing.T, dir, projects string) (stdout, stderr string, code int) {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), reviewRetro, "collect", "--projects", projects)
	cmd.Dir = dir
	// The real home's archive is never written to.
	cmd.Env = append(os.Environ(), "HOME="+t.TempDir(), "XDG_DATA_HOME=")
	var out, errOut strings.Builder
	cmd.Stdout, cmd.Stderr = &out, &errOut
	err := cmd.Run()
	if cmd.ProcessState == nil {
		t.Fatalf("run bs-review-retro: %s", err)
	}

	return out.String(), errOut.String(), cmd.ProcessState.ExitCode()
}

func TestReviewRetroCollect_gathers_a_review_from_the_transcripts(t *testing.T) {
	t.Parallel()
	projects, root := testsetup.NewProjects(t), newScope(t).Path(".")
	agent := testsetup.Subagent{Folder: "-work-shop", Session: "s1", ID: "a1"}
	projects.Meta(agent, "bjornstack:reviewer-spec", "Spec review dk-1")
	projects.Transcript(agent,
		testsetup.Line{
			Type: "user", Timestamp: "2026-03-01T09:00:00Z", Cwd: root, Entrypoint: "cli", Content: "Review it.",
		}.JSON(t),
		testsetup.Line{
			Type: "assistant", Timestamp: "2026-03-01T09:05:00Z", Cwd: root, Entrypoint: "cli",
			Model:   "claude-opus-5-5",
			Content: testsetup.TextBlocks("`a.go:3`: the story says 4, the code says 5. `must`"),
		}.JSON(t),
	)

	stdout, stderr, code := collect(t, root, projects.Dir())

	require.Equal(t, 0, code, "expected it to succeed, stderr: %s", stderr)
	require.Equal(t,
		"reviews: 1\nfix rounds: 0\nleft out, headless: 0\nleft out, no transcript: 0\n"+
			"unreadable: 0\nstill running: 0\n",
		stdout, "expected the counts")
	data, err := os.ReadFile(filepath.Join(root, "tmp", "review-retro", "reviews.json"))
	require.NoError(t, err)
	var got struct {
		Runs []struct {
			ID      string `json:"id"`
			Reports []struct {
				Text string `json:"text"`
			} `json:"reports"`
		} `json:"runs"`
	}
	require.NoError(t, json.Unmarshal(data, &got))
	require.Len(t, got.Runs, 1, "expected the run")
	require.Equal(t, "a1", got.Runs[0].ID, "expected the run's id")
	require.Len(t, got.Runs[0].Reports, 1, "expected its report")
	require.Equal(t, "`a.go:3`: the story says 4, the code says 5. `must`", got.Runs[0].Reports[0].Text,
		"expected the report's text")
}

func TestReviewRetroCollect_fails_when_there_is_no_review_transcript(t *testing.T) {
	t.Parallel()
	projects, root := testsetup.NewProjects(t), newScope(t).Path(".")

	stdout, stderr, code := collect(t, root, projects.Dir())

	require.Equal(t, 1, code, "expected it to fail")
	require.Empty(t, stdout, "expected no counts")
	require.Equal(t, "bs-review-retro: no review transcript found under "+projects.Dir()+"\n", stderr,
		"expected to be told why")
}
