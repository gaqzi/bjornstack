package findings

import (
	"cmp"
	"fmt"
	"strings"
	"time"

	"github.com/gaqzi/bjornstack/bs/internal/spend"
)

// Markdown is the report as a document for people.
func (r Report) Markdown() string {
	var text strings.Builder
	fmt.Fprintf(&text, "# Review findings %s\n\nReports read from %s to %s.\n\n", r.Name, r.Oldest, r.Newest)
	c := r.Counts
	fmt.Fprintf(&text, "- reviews: %d\n- fix rounds: %d\n- left out, headless: %d\n- left out, no transcript: %d\n"+
		"- unreadable: %d\n- still running: %d\n\n## Findings\n\n",
		c.Reviews, c.FixRounds, c.Headless, c.NoTranscript, c.Unreadable, c.StillRunning)
	r.table(&text)
	text.WriteString("\nA large unknown is expected: not all of what was let go is written down where this reads.\n")
	fmt.Fprintf(&text, "\nstory findings: %d, not grouped; from fix rounds: %d\n\n## Proposed guards\n\n",
		r.StoryFindings, r.FixRoundStoryFindings)
	r.guards(&text)
	text.WriteString("\n## Draft rubric (nothing uses it yet)\n\n")
	r.rubric(&text)
	text.WriteString("\n## Reviews by model\n\n")
	for _, model := range r.Models {
		fmt.Fprintf(&text, "- %s: %d\n", model.Name, model.Reviews)
	}
	text.WriteString("\nThese findings do not show what a smaller model would have missed.\n")
	r.spend(&text)
	r.scout(&text)

	return text.String()
}

// scout writes what was spent before and after the scout landed.
func (r Report) scout(text *strings.Builder) {
	s := r.Spend
	landed := "No scout run yet."
	if !s.ScoutLanded.IsZero() {
		landed = "The scout landed on " + s.ScoutLanded.Format(time.DateOnly) + "."
	}
	fmt.Fprintf(text, "\n## Before and after the scout\n\n%s\n", landed)
	span(text, "Before", s.Before)
	span(text, "After", s.After)
}

// span writes what was spent in the span got.
func span(text *strings.Builder, name string, got spend.Span) {
	if !got.Since.IsZero() {
		name += ", from " + got.Since.Format(time.DateOnly)
	}
	fmt.Fprintf(text, "\n%s:\n\n", name)
	if got == (spend.Span{}) {
		text.WriteString("nothing yet\n")

		return
	}
	fmt.Fprintf(text, "- cost per landed story: $%.2f", got.USD)
	switch {
	case got.NotKnown != "":
		why := got.NotKnown
		if got.NotKnownIn != "" {
			why += " in " + got.NotKnownIn
		}
		fmt.Fprintf(text, ", not known: %s\n", oneLine(why))
	case got.Landed == 0:
		text.WriteString(", no landed story\n")
	default:
		fmt.Fprintf(text, " over %d landed stories, $%.2f each\n", got.Landed, got.USD/float64(got.Landed))
	}
	fmt.Fprintf(text, "- carried lookups, estimate: $%.2f over %d main sessions", got.CarriedUSD, got.Sessions)
	if got.Sessions > 0 {
		fmt.Fprintf(text, ", $%.2f each", got.CarriedUSD/float64(got.Sessions))
	}
	text.WriteString("\n")
}

// spend writes what was spent.
func (r Report) spend(text *strings.Builder) {
	s := r.Spend
	fmt.Fprintf(text, "\n## Spend, at list prices and not what the plan bills\n\nPrices of %s.\n\n"+
		"- total: $%.2f\n- main sessions: $%.2f\n- subagents: $%.2f\n- bjornstack:scout: %d runs, $%.2f\n\nBy model:\n\n",
		s.PricesDate, s.USD, s.Main, s.Subagents, s.ScoutRuns, s.ScoutUSD)
	for _, model := range s.Models {
		if model.Unpriced {
			fmt.Fprintf(text, "- %s: unpriced, %d tokens\n", oneLine(model.Name), model.Tokens)
			continue
		}
		fmt.Fprintf(text, "- %s: $%.2f\n", oneLine(model.Name), model.USD)
	}
	text.WriteString("\nBy agent type:\n\n")
	for _, agent := range s.Agents {
		fmt.Fprintf(text, "- %s: $%.2f\n", oneLine(agent.Type), agent.USD)
	}
}

// guards writes the proposed guards.
func (r Report) guards(text *strings.Builder) {
	if len(r.Guards) == 0 {
		text.WriteString("None\n")

		return
	}
	text.WriteString("| Guard for | Reviews | Saves, estimate | Filed |\n| --- | --- | --- | --- |\n")
	for _, guard := range r.Guards {
		fmt.Fprintf(text, "| %s | %d of %d | $%.2f | %s |\n",
			cell(guard.Title), guard.Reviews, guard.Of, guard.EstimateUSD, cell(guard.filed()))
	}
}

// rubric writes the rows of the draft rubric.
func (r Report) rubric(text *strings.Builder) {
	if len(r.Rubric) == 0 {
		text.WriteString("No findings\n")

		return
	}
	text.WriteString("| Reviewer | Touches | Tool | Sonnet | Opus | Groups | Verdict |\n" +
		"| --- | --- | --- | --- | --- | --- | --- |\n")
	for _, row := range r.Rubric {
		groups := make([]string, 0, len(row.Groups))
		for _, group := range row.Groups {
			groups = append(groups, fmt.Sprintf("%s (%d)", group.Title, group.Findings))
		}
		fmt.Fprintf(text, "| %s | %s | %d | %d | %d | %s | %s |\n",
			row.Reviewer, cell(row.Touches), row.Tool, row.Sonnet, row.Opus,
			cell(strings.Join(groups, "; ")), row.Verdict)
	}
}

// table writes the rows of the groups.
func (r Report) table(text *strings.Builder) {
	if len(r.Groups) == 0 {
		text.WriteString("No findings\n")

		return
	}
	compared, rule := "", ""
	if r.Previous != "" {
		compared, rule = " Share before | Change |", " --- | --- |"
	}
	fmt.Fprintf(text, "| Finding | Reviewer | Sort | Findings | Reviews |%s Fix-round findings "+
		"| Fixed | Let go | Unknown | File types | Example |\n"+
		"| --- | --- | --- | --- | --- |%s --- | --- | --- | --- | --- | --- |\n", compared, rule)
	for _, row := range r.Groups {
		reviews := fmt.Sprintf("%d of %d, %d%%", row.Reviews, row.Of, row.Percent)
		if row.NoReviews {
			reviews = "no reviews"
		}
		if r.Previous != "" {
			before, change := row.since()
			reviews += " | " + before + " | " + change
		}
		fmt.Fprintf(text, "| %s | %s | %s | %d | %s | %d | %d | %d | %d | %s | %s |\n",
			cell(row.Title), row.Reviewer, row.Sort, row.Findings, reviews,
			row.FixRoundFindings, row.Fixed, row.LetGo, row.Unknown, cell(strings.Join(row.FileTypes, ", ")),
			cell(cmp.Or(row.Example, "none from a named project")))
	}
	if r.BuiltNotKnown != "" {
		fmt.Fprintf(text, "\nGuards built: not known: %s\n", oneLine(r.BuiltNotKnown))
	}
}

// cell is text as one cell of a table holds it.
func cell(text string) string {
	return strings.ReplaceAll(oneLine(text), "|", `\|`)
}
