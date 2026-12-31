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

func TestSubagents_reads_the_commands_of_the_session_that_started_each(t *testing.T) {
	projects := testsetup.NewProjects(t)
	first := testsetup.Subagent{Folder: "-work-shop", Session: "s1", ID: "a1"}
	second := testsetup.Subagent{Folder: "-work-shop", Session: "s1", ID: "a2"}
	projects.Meta(first, "helper", "Look at it")
	projects.Meta(second, "helper", "Look again")
	line := func(kind string, content any) string {
		return testsetup.Line{Type: kind, Timestamp: "2026-03-01T10:00:00Z", Content: content}.JSON(t)
	}
	projects.Session(first,
		line("user", "Run `bd note dk-1 by hand`."),
		line("assistant", testsetup.BashCalls("bd note dk-1 first", "go test ./...")),
		`{"type":"assistant","message":{"content":[{"ty`,
		line("assistant", []map[string]any{
			{"type": "tool_use", "name": "Read", "input": map[string]any{"command": "not a shell"}},
			{"type": "tool_use", "name": "Bash", "input": map[string]any{"command": "bd note dk-1 second"}},
		}),
	)

	got, err := transcript.Subagents(projects.Dir(), all)

	require.NoError(t, err)
	want := []string{"bd note dk-1 first", "go test ./...", "bd note dk-1 second"}
	require.Len(t, got, 2, "expected both")
	require.Equal(t, want, got[0].SessionCommands, "expected the commands of the session")
	require.Equal(t, want, got[1].SessionCommands, "expected them for each of its subagents")
}

func TestSubagents_fails_for_a_session_transcript_it_cannot_read(t *testing.T) {
	projects := testsetup.NewProjects(t)
	agent := testsetup.Subagent{Folder: "-work-shop", Session: "s1", ID: "a1"}
	projects.Meta(agent, "helper", "Look at it")
	projects.UnreadableSession(agent)

	got, err := transcript.Subagents(projects.Dir(), all)

	require.ErrorContains(t, err, "s1.jsonl", "expected the transcript to be named")
	require.Empty(t, got, "expected no subagent")
}

// used is a line of an assistant message of a session in /work/shop, with what
// it used.
func used(t *testing.T, id string, usage map[string]any) string {
	t.Helper()

	return testsetup.Line{
		Type: "assistant", Timestamp: "2026-03-01T10:00:00Z", Cwd: "/work/shop", Entrypoint: "cli",
		ID: id, Model: "claude-opus-5-5", Content: "Done.", Usage: usage,
	}.JSON(t)
}

func TestFiles_reads_what_each_message_of_every_transcript_used(t *testing.T) {
	projects := testsetup.NewProjects(t)
	agent := testsetup.Subagent{Folder: "-work-shop", Session: "s1", ID: "a1"}
	projects.Session(agent,
		testsetup.Line{Type: "user", Cwd: "/work/shop", Entrypoint: "cli", Content: `Say "usage".`}.JSON(t),
		used(t, "m1", map[string]any{
			"input_tokens": 1, "output_tokens": 2, "cache_read_input_tokens": 3,
			"cache_creation_input_tokens": 9, "cache_creation": map[string]any{"ephemeral_1h_input_tokens": 4},
		}),
		`{"type":"assistant","message":{"usage":{"input_to`,
	)
	projects.Meta(agent, "helper", "Look at it")
	projects.Transcript(agent, used(t, "m2", map[string]any{"input_tokens": 7}))
	unsaid := testsetup.Subagent{Folder: "-work-shop", Session: "s1", ID: "a2"}
	projects.Transcript(unsaid, used(t, "m3", map[string]any{"output_tokens": 8}))

	got, err := transcript.Files(projects.Dir())

	require.NoError(t, err)
	message := func(id string, usage transcript.Usage) []transcript.Message {
		return []transcript.Message{{
			ID: id, Model: "claude-opus-5-5", Cwd: "/work/shop", Entrypoint: "cli", Usage: usage,
			Time: time.Date(2026, 3, 1, 10, 0, 0, 0, time.UTC),
		}}
	}
	require.Equal(t, []transcript.File{
		{Session: "s1", Messages: message("m1", transcript.Usage{
			Input: 1, Output: 2, CacheRead: 3, CacheWrite5m: 5, CacheWrite1h: 4,
		})},
		{Session: "s1", Subagent: true, ID: "a1", Type: "helper", Messages: message("m2", transcript.Usage{Input: 7})},
		{Session: "s1", Subagent: true, ID: "a2", Messages: message("m3", transcript.Usage{Output: 8})},
	}, got, "expected the sessions first, then their subagents")
}

func TestFiles_reads_the_calls_of_tools_what_answered_them_and_where_it_was_compacted(t *testing.T) {
	projects := testsetup.NewProjects(t)
	agent := testsetup.Subagent{Folder: "-work-shop", Session: "s1"}
	line := func(kind string, content any) string {
		return testsetup.Line{Type: kind, Timestamp: "2026-03-01T10:00:00Z", Content: content}.JSON(t)
	}
	notification := "<task-notification>\n<tool-use-id>t2</tool-use-id>\n<result>é</result>"
	projects.Session(agent,
		testsetup.Line{Type: "assistant", Timestamp: "2026-03-01T10:00:00Z", ID: "m1", Usage: map[string]any{}, Content: []map[string]any{
			{"type": "tool_use", "id": "t1", "name": "Read", "input": map[string]any{}},
			{"type": "tool_use", "id": "t2", "name": "Agent", "input": map[string]any{"subagent_type": "Explore"}},
		}}.JSON(t),
		line("user", []map[string]any{{"type": "tool_result", "tool_use_id": "t1", "content": "héllo"}}),
		line("user", []map[string]any{{
			"type": "tool_result", "tool_use_id": "t2", "content": testsetup.TextBlocks("ab", "c"),
		}}),
		line("user", notification),
		`{"type":"attachment","attachment":{"type":"queued_command","prompt":"<task-notification><tool-use-id>t3`+
			`</tool-use-id>"}}`,
		`{"type":"queue-operation","content":"<task-notification><tool-use-id>t4</tool-use-id>"}`,
		`{"type":"user","isCompactSummary":true,"message":{"content":"All that."}}`,
	)

	got, err := transcript.Files(projects.Dir())

	require.NoError(t, err)
	require.Equal(t, []transcript.File{{
		Session: "s1",
		Messages: []transcript.Message{{
			ID: "m1", Time: time.Date(2026, 3, 1, 10, 0, 0, 0, time.UTC),
			Tools: []transcript.ToolUse{{ID: "t1", Name: "Read"}, {ID: "t2", Name: "Agent", AgentType: "Explore"}},
		}},
		Results: []transcript.Result{
			{ToolUseID: "t1", Chars: 5, After: 1}, {ToolUseID: "t2", Chars: 3, After: 1},
			{ToolUseID: "t2", Chars: 68, After: 1}, {ToolUseID: "t3", Chars: 48, After: 1},
		},
		Compactions: []int{1},
	}}, got, "expected them, each with how many messages came before it")
}

func TestFiles_fails_for_a_transcript_it_cannot_read(t *testing.T) {
	projects := testsetup.NewProjects(t)
	agent := testsetup.Subagent{Folder: "-work-shop", Session: "s1", ID: "a1"}
	projects.UnreadableSession(agent)

	got, err := transcript.Files(projects.Dir())

	require.ErrorContains(t, err, "s1.jsonl", "expected the transcript to be named")
	require.Empty(t, got, "expected none")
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
