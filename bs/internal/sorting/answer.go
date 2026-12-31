package sorting

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// Tool is the sort of a group that a program could catch.
const Tool = "tool"

// Group is a kind of mistake that one reviewer finds.
type Group struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Sort  string `json:"sort"`
}

// Fate is what became of a finding.
type Fate string

const (
	// Fixed is a finding a later report says is resolved.
	Fixed Fate = "fixed"
	// LetGo is one that is said not to be fixed, or to be deferred.
	LetGo Fate = "let go"
	// Unknown is one nothing says either of.
	Unknown Fate = "unknown"
)

// Finding is one finding of a report.
type Finding struct {
	Run      string `json:"run"`
	Report   int    `json:"report"`
	Group    string `json:"group"`
	File     string `json:"file"`
	Severity string `json:"severity"`
	Rule     string `json:"rule"`
	Story    bool   `json:"story"`
	Fate     Fate   `json:"fate"`
	// Text is the finding as the report words it.
	Text string `json:"text"`
}

// Answer is what a sorter made of a batch.
type Answer struct {
	// Groups are those the findings are in.
	Groups   []Group   `json:"groups"`
	Findings []Finding `json:"findings"`
	// NoFindings are the runs with no finding.
	NoFindings []string `json:"no_findings"`
}

var groupID = regexp.MustCompile(`^(spec|quality|security)/[a-z0-9]+(-[a-z0-9]+)*$`)

// Read reads a sorter's answer to the batch. It fails when data is not an
// answer, and when the answer does not sort the batch: a run it leaves out, a
// finding or a group that does not hold up.
func (b Batch) Read(data []byte) (Answer, error) {
	var answer Answer
	if err := json.Unmarshal(data, &answer, jsontext.AllowDuplicateNames(true)); err != nil {
		return Answer{}, fmt.Errorf("the file is not an answer: %w", err)
	}
	for _, group := range answer.Groups {
		if err := group.check(); err != nil {
			return Answer{}, err
		}
	}
	for _, finding := range answer.Findings {
		if err := b.check(finding, answer.Groups); err != nil {
			return Answer{}, err
		}
	}
	for _, run := range b.Runs {
		if !answer.sorts(run.ID) {
			return Answer{}, fmt.Errorf("the answer leaves out run %s", run.ID)
		}
	}

	return answer, nil
}

func (g Group) check() error {
	switch {
	case !groupID.MatchString(g.ID):
		return fmt.Errorf("group id %q is not <reviewer>/<words-with-dashes>", g.ID)
	case g.Title == "":
		return fmt.Errorf("group %s has no title", g.ID)
	case strings.ContainsAny(g.Title, "`/"):
		return fmt.Errorf("the title of group %s holds a backtick or a /", g.ID)
	case g.Sort != Tool && g.Sort != "sonnet" && g.Sort != "opus":
		return fmt.Errorf("the sort of group %s is not tool, sonnet or opus", g.ID)
	}

	return nil
}

// check says what is wrong with a finding of an answer that lists groups.
func (b Batch) check(finding Finding, groups []Group) error {
	i := slices.IndexFunc(b.Runs, func(run Run) bool { return run.ID == finding.Run })
	if i < 0 {
		return fmt.Errorf("run %q is not in the batch", finding.Run)
	}
	run := b.Runs[i]
	switch {
	case finding.Report < 1 || finding.Report > len(run.Reports):
		return fmt.Errorf("run %s has no report %d", run.ID, finding.Report)
	case finding.Severity != "must" && finding.Severity != "should":
		return fmt.Errorf("a finding of run %s is not must or should", run.ID)
	case finding.Fate != Fixed && finding.Fate != LetGo && finding.Fate != Unknown:
		return fmt.Errorf("a finding of run %s is not fixed, let go or unknown", run.ID)
	case finding.Story:
		return nil
	case !slices.ContainsFunc(groups, func(group Group) bool { return group.ID == finding.Group }):
		return errors.New("a finding of run " + run.ID + " names a group the answer does not list")
	case !strings.HasPrefix(finding.Group, run.Reviewer+"/"):
		return fmt.Errorf("a finding of run %s is in a group of another reviewer", run.ID)
	}

	return nil
}

// sorts says whether the answer says anything of the run.
func (a Answer) sorts(run string) bool {
	return slices.Contains(a.NoFindings, run) ||
		slices.ContainsFunc(a.Findings, func(finding Finding) bool { return finding.Run == run })
}
