package findings_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/bs/internal/findings"
	"github.com/gaqzi/bjornstack/bs/internal/review"
	"github.com/gaqzi/bjornstack/bs/internal/spend"
)

func TestReport_Markdown_shows_the_counts_and_a_row_per_group(t *testing.T) {
	given := findings.Report{
		Name: "2026-03-02", Oldest: "2026-03-01", Newest: "2026-03-02",
		Counts: review.Counts{
			Reviews: 4, FixRounds: 1, Headless: 2, NoTranscript: 3, Unreadable: 5, StillRunning: 6,
		},
		Groups: []findings.Row{
			{
				Title: "A | in it", Reviewer: "quality", Sort: "tool", Findings: 3, Reviews: 2, Of: 4, Percent: 50,
				FixRoundFindings: 1, Fixed: 9, LetGo: 10, Unknown: 11,
				FileTypes: []string{".go", "none"}, Example: "wrap | it",
			},
			{Title: "Names", Reviewer: "spec", Sort: "opus", Of: 1, FixRoundFindings: 1},
		},
		StoryFindings: 7, FixRoundStoryFindings: 8,
		Models: []findings.Model{{Name: "claude-opus-5-5", Reviews: 4}},
		Spend: spend.Summary{
			PricesDate: "2026-02-01", USD: 1234.5, Main: 1000, Subagents: 234.5,
			Models: []spend.Model{
				{Name: "claude-opus-5-5", USD: 1234.5, Tokens: 9},
				{Name: "claude-x", Tokens: 15, Unpriced: true},
			},
			Agents:    []spend.Agent{{Type: "helper", USD: 234.456}, {Type: "a|b", USD: 0.044}},
			ScoutRuns: 3, ScoutUSD: 0.005001,
			ScoutLanded: time.Date(2026, 2, 20, 9, 0, 0, 0, time.UTC),
			Before: spend.Span{
				Since: time.Date(2026, 2, 1, 9, 0, 0, 0, time.UTC), USD: 30, Landed: 3, CarriedUSD: 4, Sessions: 8,
			},
			After: spend.Span{Since: time.Date(2026, 2, 20, 9, 0, 0, 0, time.UTC), USD: 7},
		},
	}

	got := given.Markdown()

	require.Equal(t, `# Review findings 2026-03-02

Reports read from 2026-03-01 to 2026-03-02.

- reviews: 4
- fix rounds: 1
- left out, headless: 2
- left out, no transcript: 3
- unreadable: 5
- still running: 6

## Findings

| Finding | Reviewer | Sort | Findings | Reviews | Fix-round findings | Fixed | Let go | Unknown | File types | Example |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| A \| in it | quality | tool | 3 | 2 of 4, 50% | 1 | 9 | 10 | 11 | .go, none | wrap \| it |
| Names | spec | opus | 0 | 0 of 1, 0% | 1 | 0 | 0 | 0 |  | none from a named project |

A large unknown is expected: not all of what was let go is written down where this reads.

story findings: 7, not grouped; from fix rounds: 8

## Proposed guards

None

## Draft rubric (nothing uses it yet)

No findings

## Reviews by model

- claude-opus-5-5: 4

These findings do not show what a smaller model would have missed.

## Spend, at list prices and not what the plan bills

Prices of 2026-02-01.

- total: $1234.50
- main sessions: $1000.00
- subagents: $234.50
- bjornstack:scout: 3 runs, $0.01

By model:

- claude-opus-5-5: $1234.50
- claude-x: unpriced, 15 tokens

By agent type:

- helper: $234.46
- a|b: $0.04

## Before and after the scout

The scout landed on 2026-02-20.

Before, from 2026-02-01:

- cost per landed story: $30.00 over 3 landed stories, $10.00 each
- carried lookups, estimate: $4.00 over 8 main sessions, $0.50 each

After, from 2026-02-20:

- cost per landed story: $7.00, no landed story
- carried lookups, estimate: $0.00 over 0 main sessions
`, got, "expected the report")
}

func TestReport_Markdown_says_what_is_not_known_of_the_scout(t *testing.T) {
	given := findings.Report{Spend: spend.Summary{
		Before: spend.Span{USD: 2, Sessions: 1, NotKnown: "bd is missing", NotKnownIn: "shop"},
		After:  spend.Span{Since: time.Date(2026, 2, 20, 9, 0, 0, 0, time.UTC), USD: 7, Landed: 1},
	}}

	got := given.Markdown()

	require.Contains(t, got, `## Before and after the scout

No scout run yet.

Before:

- cost per landed story: $2.00, not known: bd is missing in shop
- carried lookups, estimate: $0.00 over 1 main sessions, $0.00 each

After, from 2026-02-20:

- cost per landed story: $7.00 over 1 landed stories, $7.00 each
- carried lookups, estimate: $0.00 over 0 main sessions
`, "expected it said of before alone")
}

func TestReport_Markdown_says_that_there_are_no_findings(t *testing.T) {
	got := findings.Report{}.Markdown()

	require.Contains(t, got, "## Findings\n\nNo findings\n\n", "expected it said in place of the table")
}
