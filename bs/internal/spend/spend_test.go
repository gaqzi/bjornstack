package spend_test

import (
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/bs/internal/spend"
	"github.com/gaqzi/bjornstack/bs/internal/transcript"
)

// prices are those bs-review-retro is built with.
func prices(t *testing.T) spend.Prices {
	t.Helper()
	data, err := os.ReadFile("../../cmd/bs-review-retro/prices.json")
	require.NoError(t, err)
	got, err := spend.ReadPrices(data)
	require.NoError(t, err)

	return got
}

// at is an hour of the day the tests' messages were written.
func at(hour int) time.Time {
	return time.Date(2026, 3, 1, hour, 0, 0, 0, time.UTC)
}

// message is one of a session in /work/shop, written at 10.
func message(id, model string, usage transcript.Usage) transcript.Message {
	return transcript.Message{ID: id, Model: model, Cwd: "/work/shop", Entrypoint: "cli", Time: at(10), Usage: usage}
}

// sonnet is a message that costs $3.00.
func sonnet(id string) transcript.Message {
	return message(id, "claude-sonnet-5-6", transcript.Usage{Input: 1_000_000, Output: 100_000})
}

// own is the transcript of a session itself.
func own(session string, messages ...transcript.Message) transcript.File {
	return transcript.File{Session: session, Messages: messages}
}

// sub is the transcript of a subagent of a session.
func sub(session, agentType string, messages ...transcript.Message) transcript.File {
	return transcript.File{Session: session, Subagent: true, Type: agentType, Messages: messages}
}

// total is what the files of the shop's sessions cost.
func total(t *testing.T, files ...transcript.File) float64 {
	t.Helper()

	return spend.Summarize(files, []string{"/work/shop"}, nil, prices(t)).USD
}

func TestSummarize_prices_each_models_tokens(t *testing.T) {
	cases := []struct {
		model string
		want  float64
	}{
		{model: "claude-fable-5-2", want: 74.20},
		{model: "claude-opus-5-6", want: 37.20},
		{model: "claude-opus-5-5", want: 37.20},
		{model: "claude-opus-4-8", want: 46.75},
		{model: "claude-sonnet-5-6", want: 18.60},
		{model: "claude-sonnet-5-5", want: 18.60},
		{model: "claude-haiku-5-5", want: 4.675},
	}
	for _, c := range cases {
		t.Run(c.model, func(t *testing.T) {
			million := transcript.Usage{
				Input: 1_000_000, Output: 1_000_000, CacheRead: 1_000_000,
				CacheWrite5m: 1_000_000, CacheWrite1h: 1_000_000,
			}

			got := total(t, own("s1", message("m1", c.model, million)))

			require.InDelta(t, c.want, got, 1e-9, "expected the sum of its row")
		})
	}
}

func TestSummarize_costs_five_times_for_a_long_prompt_of_haiku(t *testing.T) {
	cases := []struct {
		name  string
		usage transcript.Usage
		want  float64
	}{
		{name: "costs the price under the limit", usage: transcript.Usage{Input: 10_000}, want: 0.001},
		{name: "costs the price at 100000 tokens", usage: transcript.Usage{Input: 100_000}, want: 0.01},
		{name: "costs five times at 100001", usage: transcript.Usage{Input: 100_001}, want: 0.0500005},
		{
			name:  "counts cache writes and reads as the prompt",
			usage: transcript.Usage{CacheRead: 1, CacheWrite5m: 1, CacheWrite1h: 100_000},
			want:  0.100000675,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := total(t, own("s1", message("m1", "claude-haiku-5-5", c.usage)))

			require.InDelta(t, c.want, got, 1e-12, "expected the price of its length")
		})
	}
}

func TestSummarize_sums_the_agent_types_of_unnamed_projects_alone_as_other(t *testing.T) {
	away := func(agentType, id string) transcript.File {
		m := sonnet(id)
		m.Cwd = "/work/secret"

		return sub("s2", agentType, m)
	}
	files := []transcript.File{
		sub("s1", "ours-and-theirs", sonnet("m1")), away("ours-and-theirs", "m2"),
		away("acme-deployer", "m3"), away("acme:planner", "m4"), away("", "m5"),
		away("bjornstack:builder", "m6"), away("general-purpose", "m7"), away("Explore", "m8"),
		away("Plan", "m9"), away("claude", "m10"), away("claude-code-guide", "m11"),
		away("statusline-setup", "m12"), away("web-fetch", "m13"), away("fork", "m14"),
	}

	got := spend.Summarize(files, []string{"/work/shop", "/work/secret"}, []string{"/work/shop"}, prices(t))

	require.Equal(t, []spend.Agent{
		{Type: "Explore", USD: 3}, {Type: "Plan", USD: 3}, {Type: "bjornstack:builder", USD: 3},
		{Type: "claude", USD: 3}, {Type: "claude-code-guide", USD: 3}, {Type: "fork", USD: 3},
		{Type: "general-purpose", USD: 3}, {Type: "other", USD: 6}, {Type: "ours-and-theirs", USD: 6},
		{Type: "statusline-setup", USD: 3}, {Type: "unknown", USD: 3}, {Type: "web-fetch", USD: 3},
	}, got.Agents, "expected only the names that may be shown")
}

func TestSummarize_counts_each_message_once(t *testing.T) {
	most := sonnet("m1")
	part := sonnet("m1")
	part.Usage.Output = 1
	synthetic := sonnet("m9")
	synthetic.Model = "<synthetic>"
	cases := []struct {
		name  string
		files []transcript.File
		want  float64
	}{
		{name: "does for an id in two files", files: []transcript.File{own("s1", most), own("s2", most)}, want: 3},
		{name: "takes the line with most output", files: []transcript.File{own("s1", part, most, part)}, want: 3},
		{name: "counts messages with no id each", files: []transcript.File{own("s1", sonnet(""), sonnet(""))}, want: 6},
		{name: "skips a synthetic message", files: []transcript.File{own("s1", most, synthetic)}, want: 3},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := total(t, c.files...)

			require.InDelta(t, c.want, got, 1e-9, "expected it counted once")
		})
	}
}

func TestSummarize_counts_only_sessions_with_someone_there_in_projects_with_a_run(t *testing.T) {
	headless := sonnet("m2")
	headless.Entrypoint = "sdk-cli"
	elsewhere := sonnet("m3")
	elsewhere.Cwd = "/work/other"
	worktree := sonnet("m4")
	worktree.Cwd = "/work/shop/.claude/worktrees/w1"
	unnamed, api := sonnet("m5"), sonnet("m6")
	unnamed.Entrypoint, api.Entrypoint = "", "api"
	cases := []struct {
		name  string
		files []transcript.File
		want  float64
	}{
		{name: "adds nothing for a headless session", files: []transcript.File{own("s1", headless)}},
		{
			name:  "adds nothing for a subagent of one",
			files: []transcript.File{own("s1", headless), sub("s1", "helper", sonnet("m1"))},
		},
		{name: "adds nothing for a project with no run", files: []transcript.File{own("s1", elsewhere)}},
		{name: "counts a worktree as its project", files: []transcript.File{own("s1", worktree)}, want: 3},
		{
			name:  "goes on past the transcripts that do not count, one of them with nothing used",
			files: []transcript.File{own("s0"), own("s2", elsewhere), own("s1", sonnet("m1"))}, want: 3,
		},
		{name: "counts a message that names no entrypoint", files: []transcript.File{own("s1", unnamed)}, want: 3},
		{name: "adds nothing for an entrypoint sorting before cli", files: []transcript.File{own("s1", api)}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := total(t, c.files...)

			require.InDelta(t, c.want, got, 1e-9, "expected what counts")
		})
	}
}

func TestSummarize_splits_the_spend_and_lists_what_has_no_price(t *testing.T) {
	unpriced := message("m4", "claude-x", transcript.Usage{Input: 1, Output: 2, CacheRead: 3, CacheWrite5m: 4, CacheWrite1h: 5})
	dollar := message("m5", "claude-sonnet-5-6", transcript.Usage{Input: 500_000})
	synthetic := message("m8", "<synthetic>", transcript.Usage{Input: 1})
	unpricedSub := message("m9", "claude-x", transcript.Usage{})
	files := []transcript.File{
		own("s1", sonnet("m1"), synthetic, unpriced, sonnet("m7")),
		own("s2", sonnet("m1")),
		sub("s1", "idle", unpricedSub),
		sub("s1", "bjornstack:scout", dollar),
		sub("s1", "bjornstack:scout", sonnet("m1")),
		sub("s2", "bjornstack:scout", sonnet("m1")),
		sub("s1", "helper", sonnet("m2"), sonnet("m3")),
		sub("s1", "", sonnet("m6")),
	}

	got := spend.Summarize(files, []string{"/work/shop"}, nil, prices(t))

	require.Equal(t, spend.Summary{
		PricesDate: "2026-12-31", USD: 16, Main: 6, Subagents: 10,
		Models: []spend.Model{
			{Name: "claude-sonnet-5-6", USD: 16, Tokens: 6_000_000},
			{Name: "claude-x", Tokens: 15, Unpriced: true},
		},
		Agents:    []spend.Agent{{Type: "bjornstack:scout", USD: 1}, {Type: "other", USD: 6}, {Type: "unknown", USD: 3}},
		ScoutRuns: 3, ScoutUSD: 1,
		ScoutLanded: at(10), After: spend.Span{Sessions: 1},
		Runs: map[string]float64{"": 10},
	}, got, "expected the spend of "+strconv.Itoa(len(files))+" transcripts")
}

func TestSummarize_lists_a_model_with_no_price_before_those_it_prices(t *testing.T) {
	unpriced := message("m1", "claude-a", transcript.Usage{Input: 1})

	got := spend.Summarize([]transcript.File{own("s1", unpriced, sonnet("m2"))}, []string{"/work/shop"}, nil, prices(t))

	require.Equal(t, []spend.Model{
		{Name: "claude-a", Tokens: 1, Unpriced: true},
		{Name: "claude-sonnet-5-6", USD: 3, Tokens: 1_100_000},
	}, got.Models, "expected both listed")
}

func TestSummarize_gives_what_each_subagent_used_by_its_id(t *testing.T) {
	run := func(id string, messages ...transcript.Message) transcript.File {
		file := sub("s1", "helper", messages...)
		file.ID = id

		return file
	}
	files := []transcript.File{
		own("s1", sonnet("m1")),
		run("a1", sonnet("m2"), sonnet("m3")),
		run("a2", sonnet("m4"), message("m5", "claude-x", transcript.Usage{Input: 1})),
	}

	got := spend.Summarize(files, []string{"/work/shop"}, nil, prices(t))

	require.Equal(t, map[string]float64{"a1": 6, "a2": 3}, got.Runs, "expected the priced spend of each")
}

func TestReadPrices_fails_for_what_is_not_a_table(t *testing.T) {
	_, err := spend.ReadPrices([]byte("{"))

	require.ErrorContains(t, err, "read the prices", "expected to be told")
}
