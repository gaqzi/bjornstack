package transcript_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/bs/internal/testsetup"
	"github.com/gaqzi/bjornstack/bs/internal/transcript"
)

// all wants the transcript of every subagent.
func all(string) bool { return true }

func TestSubagents_reads_each_subagent_with_the_lines_of_its_transcript(t *testing.T) {
	projects := testsetup.NewProjects(t)
	agent := testsetup.Subagent{Folder: "-work-shop", Session: "s1", ID: "a1"}
	projects.Meta(agent, "helper", "Look at it")
	projects.Transcript(agent,
		testsetup.Line{
			Type: "user", Timestamp: "2026-03-01T10:00:00.000Z", Cwd: "/work/shop", Entrypoint: "cli",
			Content: "Read it.",
		}.JSON(t),
		`{"type":"assistant","timestamp":"2026-03-01T10:00:30Z","message":{"content":[{"type":"te`,
		testsetup.Line{
			Type: "assistant", Timestamp: "2026-03-01T10:01:00.500Z", Cwd: "/work/shop", Entrypoint: "cli",
			Model: "claude-opus-5-5",
			Content: []map[string]any{
				{"type": "thinking", "thinking": "Hm."},
				{"type": "text", "text": "Done."},
				{"type": "tool_use", "name": "Read"},
			},
		}.JSON(t),
	)

	got, err := transcript.Subagents(projects.Dir(), all)

	require.NoError(t, err)
	require.Equal(t, []transcript.Agent{{
		ID: "a1", Session: "s1", Type: "helper", Description: "Look at it", Path: projects.Path(agent),
		Lines: []transcript.Line{
			{
				Type: "user", Time: time.Date(2026, 3, 1, 10, 0, 0, 0, time.UTC), Cwd: "/work/shop",
				Entrypoint: "cli", Texts: []string{"Read it."},
			},
			{
				Type: "assistant", Time: time.Date(2026, 3, 1, 10, 1, 0, 500_000_000, time.UTC), Cwd: "/work/shop",
				Entrypoint: "cli", Model: "claude-opus-5-5", Texts: []string{"Done."},
			},
		},
	}}, got, "expected the subagent, with the cut-off line skipped")
}

func TestSubagents_leaves_out_what_is_not_wanted_or_cannot_be_told_apart(t *testing.T) {
	projects := testsetup.NewProjects(t)
	projects.Meta(testsetup.Subagent{Folder: "-work-shop", Session: "s1", ID: "a1"}, "builder", "Build it")
	projects.BrokenMeta(testsetup.Subagent{Folder: "-work-shop", Session: "s1", ID: "a2"})

	got, err := transcript.Subagents(projects.Dir(), func(agentType string) bool { return agentType != "builder" })

	require.NoError(t, err)
	require.Empty(t, got, "expected neither")
}

func TestSubagents_fails_for_a_transcript_it_cannot_read(t *testing.T) {
	projects := testsetup.NewProjects(t)
	agent := testsetup.Subagent{Folder: "-work-shop", Session: "s1", ID: "a1"}
	projects.Meta(agent, "helper", "Look at it")
	projects.Unreadable(agent)

	got, err := transcript.Subagents(projects.Dir(), all)

	require.ErrorContains(t, err, "agent-a1.jsonl", "expected the transcript to be named")
	require.Empty(t, got, "expected no subagent")
}

func TestSubagents_says_which_subagent_has_no_transcript(t *testing.T) {
	projects := testsetup.NewProjects(t)
	agent := testsetup.Subagent{Folder: "-work-shop", Session: "s1", ID: "a1"}
	projects.Meta(agent, "helper", "Look at it")

	got, err := transcript.Subagents(projects.Dir(), all)

	require.NoError(t, err)
	require.Equal(t, []transcript.Agent{{
		ID: "a1", Session: "s1", Type: "helper", Description: "Look at it", Path: projects.Path(agent), Missing: true,
	}}, got, "expected the subagent, marked as with no transcript")
}
