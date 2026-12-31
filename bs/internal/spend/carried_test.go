package spend_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/bs/internal/spend"
	"github.com/gaqzi/bjornstack/bs/internal/transcript"
)

// call is a message of opus at hour of the test's day that used nothing and
// calls tools.
func call(id string, hour int, tools ...transcript.ToolUse) transcript.Message {
	m := message(id, "claude-opus-5-6", transcript.Usage{})
	m.Time, m.Tools = at(hour), tools

	return m
}

// read is a session that reads 4,000 characters and then makes the calls.
func read(tool transcript.ToolUse, calls ...transcript.Message) transcript.File {
	return transcript.File{
		Session:  "s1",
		Messages: append([]transcript.Message{call("m1", 10, tool)}, calls...),
		Results:  []transcript.Result{{ToolUseID: tool.ID, Chars: 4000, After: 1}},
	}
}

var readTool = transcript.ToolUse{ID: "t1", Name: "Read"}

func TestSummarize_costs_a_lookups_result_for_as_long_as_it_is_carried(t *testing.T) {
	two := []transcript.Message{call("m2", 11), call("m3", 12)}
	compacted := read(readTool, two...)
	compacted.Compactions = []int{2}
	atOnce := read(readTool, two...)
	atOnce.Compactions = []int{1}
	parallel := read(readTool, call("m1", 10), call("m2", 11))
	twice := read(readTool, two...)
	twice.Results = append(twice.Results, twice.Results[0])
	resumed := read(readTool, two...)
	resumed.Session = "s2"
	further := read(readTool, call("m2", 11), call("m3", 12), call("m4", 13))
	further.Session = "s2"
	unpriced := call("m2", 11)
	unpriced.Model = "claude-x"
	synthetic := call("m9", 11)
	synthetic.Model = "<synthetic>"
	long := call("m2", 11)
	long.Model, long.Usage = "claude-haiku-5-5", transcript.Usage{Input: 100_001}
	both := read(readTool, call("m2", 11))
	both.Messages[0].Tools = append(both.Messages[0].Tools, transcript.ToolUse{ID: "t2", Name: "Grep"})
	both.Results = append(both.Results, transcript.Result{ToolUseID: "t2", Chars: 4000, After: 1})
	cases := []struct {
		name  string
		files []transcript.File
		want  float64
	}{
		{name: "writes it once and reads it at each later call", files: []transcript.File{read(readTool, two...)}, want: 0.0082},
		{name: "costs no more after a compaction", files: []transcript.File{compacted}, want: 0.008},
		{name: "costs nothing when compacted before a call", files: []transcript.File{atOnce}},
		{name: "costs nothing with no later call", files: []transcript.File{read(readTool)}},
		{name: "takes a later line of the calling message for no new call", files: []transcript.File{parallel}, want: 0.008},
		{name: "takes a result written twice once", files: []transcript.File{twice}, want: 0.0082},
		{name: "charges each of two results before one call", files: []transcript.File{both}, want: 0.016},
		{
			name: "charges no call of a resumed session twice", want: 0.0084,
			files: []transcript.File{read(readTool, two...), further},
		},
		{name: "charges nothing for a session that repeats another", files: []transcript.File{read(readTool, two...), resumed}, want: 0.0082},
		{name: "costs nothing at a call with no price", files: []transcript.File{read(readTool, unpriced, call("m3", 12))}, want: 0.0002},
		{name: "takes a synthetic message for no call", files: []transcript.File{read(readTool, synthetic, call("m2", 12))}, want: 0.008},
		{name: "costs a long prompt of haiku five times", files: []transcript.File{read(readTool, long)}, want: 0.001},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := spend.Summarize(c.files, []string{"/work/shop"}, nil, prices(t))

			require.InDelta(t, c.want, got.Before.CarriedUSD, 1e-12, "expected what carrying it costs")
		})
	}
}

func TestSummarize_counts_reads_searches_commands_and_scouts_as_lookups(t *testing.T) {
	cases := []struct {
		name string
		tool transcript.ToolUse
		want float64
	}{
		{name: "Read", tool: transcript.ToolUse{ID: "t1", Name: "Read"}, want: 0.008},
		{name: "Grep", tool: transcript.ToolUse{ID: "t1", Name: "Grep"}, want: 0.008},
		{name: "Glob", tool: transcript.ToolUse{ID: "t1", Name: "Glob"}, want: 0.008},
		{name: "Bash", tool: transcript.ToolUse{ID: "t1", Name: "Bash"}, want: 0.008},
		{name: "scout", tool: transcript.ToolUse{ID: "t1", Name: "Agent", AgentType: "bjornstack:scout"}, want: 0.008},
		{name: "Explore", tool: transcript.ToolUse{ID: "t1", Name: "Agent", AgentType: "Explore"}, want: 0.008},
		{name: "another agent", tool: transcript.ToolUse{ID: "t1", Name: "Agent", AgentType: "helper"}},
		{name: "Edit", tool: transcript.ToolUse{ID: "t1", Name: "Edit"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			files := []transcript.File{read(c.tool, call("m2", 11))}

			got := spend.Summarize(files, []string{"/work/shop"}, nil, prices(t))

			require.InDelta(t, c.want, got.Before.CarriedUSD, 1e-12, "expected it counted when a lookup")
		})
	}
}

func TestSummarize_splits_what_was_spent_at_the_first_scout_run(t *testing.T) {
	spent := func(id string, hour int) transcript.Message {
		m := sonnet(id)
		m.Time = at(hour)

		return m
	}
	other := spent("m9", 8)
	other.Cwd = "/work/lib"
	early := read(readTool, call("m2", 11))
	early.Messages = append([]transcript.Message{spent("m0", 9)}, early.Messages...)
	early.Results[0].After = 2
	late := transcript.File{Session: "s2", Messages: []transcript.Message{spent("n1", 14), call("n2", 15, readTool)}}
	late.Messages = append(late.Messages, call("n3", 16))
	late.Results = []transcript.Result{{ToolUseID: "t1", Chars: 8000, After: 2}}
	files := []transcript.File{
		early, late, own("s3", other),
		sub("s2", "bjornstack:scout", call("k2", 15)), sub("s1", "bjornstack:scout", call("k1", 13)),
	}

	got := spend.Summarize(files, []string{"/work/shop", "/work/lib"}, []string{"/work/shop", "/work/none"}, prices(t))

	require.Equal(t, at(13), got.ScoutLanded, "expected the earliest scout run")
	require.Equal(t, spend.Span{Since: at(9), USD: 3, CarriedUSD: 0.008, Sessions: 2}, got.Before,
		"expected what came before, from the oldest message of the named")
	require.Equal(t, spend.Span{Since: at(13), USD: 3, CarriedUSD: 0.016, Sessions: 1}, got.After, "expected the rest")
	require.Equal(t, []string{"/work/shop"}, got.NamedProjects, "expected those of the named that are counted")
}

func TestSummarize_takes_all_as_before_when_no_scout_ran(t *testing.T) {
	m := sonnet("m1")
	m.Time = at(9)

	got := spend.Summarize([]transcript.File{own("s1", m)}, []string{"/work/shop"}, []string{"/work/shop"}, prices(t))

	require.Equal(t, []spend.Span{{Since: at(9), USD: 3, Sessions: 1}, {}}, []spend.Span{got.Before, got.After},
		"expected nothing after")
}

func TestSummary_Count_counts_the_landed_issues_of_each_span(t *testing.T) {
	landed := func(at time.Time, reason string) spend.Issue { return spend.Issue{ClosedAt: at, CloseReason: reason} }
	issues := []spend.Issue{
		landed(at(8), "Landed on main at abc"),
		landed(at(9), "Landed on main at abc"), landed(at(10), "ON MAIN as abc"), landed(at(12), "landed on main"),
		landed(at(11), "Ruling recorded"), landed(at(11), "Not landed on main"),
		landed(at(13), "On main"),
	}
	cases := []struct {
		name          string
		before, after time.Time
		want          []int
	}{
		{name: "splits them where the spans meet", before: at(9), after: at(13), want: []int{3, 1}},
		{name: "counts all from the start as before with no span after", before: at(9), want: []int{4, 0}},
		{name: "counts all from the start as after with no span before", after: at(12), want: []int{0, 2}},
		{name: "counts none with no span", want: []int{0, 0}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := spend.Summary{
				ScoutLanded: c.after, Before: spend.Span{Since: c.before}, After: spend.Span{Since: c.after},
			}

			got.Count(issues)

			require.Equal(t, c.want, []int{got.Before.Landed, got.After.Landed}, "expected the landed counted")
		})
	}
}
