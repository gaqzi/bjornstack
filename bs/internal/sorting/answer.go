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

// The sorts of a group: a program could catch it, Sonnet could judge it, or it
// needs Opus.
const (
	Tool   = "tool"
	Sonnet = "sonnet"
	Opus   = "opus"
)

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
	// Touches says in a few words what kind of change the finding is about.
	Touches string `json:"touches"`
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
// finding or a group that does not hold up. Its error then says every fault,
// one a line.
func (b Batch) Read(data []byte) (Answer, error) {
	var answer Answer
	if err := json.Unmarshal(data, &answer, jsontext.AllowDuplicateNames(true)); err != nil {
		return Answer{}, fmt.Errorf("the file is not an answer: %w", err)
	}
	var faults []error
	for _, group := range answer.Groups {
		faults = append(faults, group.check()...)
	}
	for i, finding := range answer.Findings {
		for _, fault := range b.check(finding, answer.Groups) {
			faults = append(faults, fmt.Errorf("finding %d, of run %q: %w", i+1, finding.Run, fault))
		}
	}
	for _, run := range b.Runs {
		if !answer.sorts(run.ID) {
			faults = append(faults, fmt.Errorf("the answer leaves out run %s", run.ID))
		}
	}
	if err := errors.Join(faults...); err != nil {
		return Answer{}, err
	}

	return answer, nil
}

// check says all that is wrong with the group.
func (g Group) check() (faults []error) {
	if !groupID.MatchString(g.ID) {
		faults = append(faults, fmt.Errorf("group id %q is not <reviewer>/<words-with-dashes>", g.ID))
	}
	switch {
	case g.Title == "":
		faults = append(faults, fmt.Errorf("group %q has no title", g.ID))
	case strings.ContainsAny(g.Title, "`/"):
		faults = append(faults, fmt.Errorf("the title of group %q holds a backtick or a /: %q", g.ID, g.Title))
	}
	if g.Sort != Tool && g.Sort != Sonnet && g.Sort != Opus {
		faults = append(faults, fmt.Errorf("the sort of group %q is not tool, sonnet or opus: %q", g.ID, g.Sort))
	}

	return faults
}

// check says all that is wrong with a finding of an answer that lists groups.
func (b Batch) check(finding Finding, groups []Group) (faults []error) {
	i := slices.IndexFunc(b.Runs, func(run Run) bool { return run.ID == finding.Run })
	if i < 0 {
		return []error{errors.New("the run is not in the batch")}
	}
	run := b.Runs[i]
	if finding.Report < 1 || finding.Report > len(run.Reports) {
		faults = append(faults, fmt.Errorf("the run has no report %d", finding.Report))
	}
	if finding.Severity != "must" && finding.Severity != "should" {
		faults = append(faults, fmt.Errorf("the severity is not must or should: %q", finding.Severity))
	}
	if finding.Fate != Fixed && finding.Fate != LetGo && finding.Fate != Unknown {
		faults = append(faults, fmt.Errorf("the fate is not fixed, let go or unknown: %q", finding.Fate))
	}
	if finding.Story {
		return faults
	}
	switch {
	case !slices.ContainsFunc(groups, func(group Group) bool { return group.ID == finding.Group }):
		faults = append(faults, fmt.Errorf("it names a group the answer does not list: %q", finding.Group))
	case !strings.HasPrefix(finding.Group, run.Reviewer+"/"):
		faults = append(faults, fmt.Errorf("it is in a group of another reviewer: %q", finding.Group))
	}
	switch {
	case finding.Touches == "":
		faults = append(faults, errors.New("it says nothing it touches"))
	// The label is committed with the report, as a title is.
	case strings.ContainsAny(finding.Touches, "`/"):
		faults = append(faults, fmt.Errorf("what it touches holds a backtick or a /: %q", finding.Touches))
	}

	return faults
}

// sorts says whether the answer says anything of the run.
func (a Answer) sorts(run string) bool {
	return slices.Contains(a.NoFindings, run) ||
		slices.ContainsFunc(a.Findings, func(finding Finding) bool { return finding.Run == run })
}
