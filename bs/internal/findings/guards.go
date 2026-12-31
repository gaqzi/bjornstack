package findings

import (
	"cmp"
	"fmt"
	"slices"

	"github.com/gaqzi/bjornstack/bs/internal/review"
	"github.com/gaqzi/bjornstack/bs/internal/sorting"
)

// Guard is a proposed guard: a group a program could catch that enough reviews
// report to be worth building a check for.
type Guard struct {
	Group string `json:"group"`
	Title string `json:"title"`
	// Reviews of the reviewer's Of have one of the Findings.
	Reviews  int `json:"reviews"`
	Of       int `json:"of"`
	Findings int `json:"findings"`
	// EstimateUSD is what the guard would save.
	EstimateUSD float64 `json:"estimate_usd"`
	// Example is from a named project, or empty when none has one.
	Example string `json:"example"`
	// OtherProject says that only one project has it, and not the one the
	// report is made in.
	OtherProject bool `json:"other_project_only"`
	// What came of filing it, one of these once Finish has taken it: the issue
	// that holds it, the guard already in use that catches it, or that there is
	// no tracker to file it in.
	Issue     string `json:"issue,omitempty"`
	InUse     string `json:"in_use,omitempty"`
	NoTracker bool   `json:"no_tracker,omitempty"`
}

// Outcome is what came of filing the guard of a group.
type Outcome struct {
	Group     string `json:"group"`
	Issue     string `json:"issue"`
	InUse     string `json:"in_use"`
	NoTracker bool   `json:"no_tracker"`
}

// says is how many things the outcome says came of the guard.
func (o Outcome) says() int {
	n := 0
	for _, said := range []bool{o.Issue != "", o.InUse != "", o.NoTracker} {
		if said {
			n++
		}
	}

	return n
}

// Finish gives each proposed guard to be filed here what came of it. It fails,
// naming the group, when outcomes do not say exactly one thing of one of them.
func (r *Report) Finish(outcomes []Outcome) error {
	for i, guard := range r.Guards {
		if guard.OtherProject {
			continue
		}
		var of []Outcome
		for _, outcome := range outcomes {
			if outcome.Group == guard.Group {
				of = append(of, outcome)
			}
		}
		if len(of) != 1 || of[0].says() != 1 {
			return fmt.Errorf("the guard of %s does not have one outcome: an issue, a guard in use or no tracker",
				guard.Group)
		}
		r.Guards[i].Issue, r.Guards[i].InUse, r.Guards[i].NoTracker = of[0].Issue, of[0].InUse, of[0].NoTracker
	}

	return nil
}

// Description is what an issue for the guard says. Its first line is how the
// issue is found again.
func (g Guard) Description() string {
	text := fmt.Sprintf("Review findings group: %s\n\n%s\n\n"+
		"- reviews with it: %d of %d\n- findings: %d\n- a guard would save, estimate: $%.2f\n",
		g.Group, g.Title, g.Reviews, g.Of, g.Findings, g.EstimateUSD)
	if g.Example != "" {
		text += "- example: " + g.Example + "\n"
	}

	return text
}

// filed is what the report says came of the guard.
func (g Guard) filed() string {
	switch {
	case g.OtherProject:
		return "another project only"
	case g.Issue != "":
		return g.Issue
	case g.InUse != "":
		return "in use: " + g.InUse
	case g.NoTracker:
		return "not filed: no tracker"
	}

	return "not checked"
}

// proposedAt is how many reviews make a group worth a guard.
const proposedAt = 3

// Propose gives the report its proposed guards, the one that saves most first.
// runs and answers are those the report was built from, and here is the key of
// the project it is made in.
func (r *Report) Propose(runs []review.Run, answers []sorting.Answer, here string) {
	saves := estimates(runs, answers)
	r.Guards = []Guard{}
	for _, row := range r.Groups {
		if row.Sort != sorting.Tool || row.Reviews < proposedAt {
			continue
		}
		r.Guards = append(r.Guards, Guard{
			Group: row.ID, Title: row.Title, Reviews: row.Reviews, Of: row.Of, Findings: row.Findings,
			EstimateUSD: saves[row.ID], Example: row.Example,
			OtherProject: len(row.ProjectKeys) == 1 && row.ProjectKeys[0] != here,
		})
	}
	slices.SortStableFunc(r.Guards, func(a, b Guard) int { return cmp.Compare(b.EstimateUSD, a.EstimateUSD) })
}

// estimates is what a guard for each group would save: of each run with a
// finding in it, the share of the run's spend that the group's findings are of
// all the run's. Story findings are in neither.
func estimates(runs []review.Run, answers []sorting.Answer) map[string]float64 {
	all := map[string]int{}
	in := map[[2]string]int{}
	for _, answer := range answers {
		for _, finding := range answer.Findings {
			if finding.Story {
				continue
			}
			all[finding.Run]++
			in[[2]string{finding.Group, finding.Run}]++
		}
	}
	saves := map[string]float64{}
	// In the order of runs, so that the sums come out the same each time.
	for _, run := range runs {
		for key, findings := range in {
			if key[1] == run.ID {
				saves[key[0]] += run.USD * float64(findings) / float64(all[run.ID])
			}
		}
	}

	return saves
}
