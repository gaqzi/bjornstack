package sorting

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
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
		faults = append(faults, group.Check(b.Unnamed, b.Committed)...)
	}
	for i, finding := range answer.Findings {
		for _, fault := range b.check(finding, answer.Groups) {
			faults = append(faults, fmt.Errorf("finding %d, of run %s: %w", i+1, Quoted(finding.Run), fault))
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

// CheckLabel says what is wrong with a label of what a finding touches, or is
// nil when nothing is. The label is committed with the report, as a title is.
func CheckLabel(label string, unnamed Names) error {
	switch {
	case label == "":
		return errors.New("a label is empty")
	case strings.ContainsAny(label, "`/"):
		return fmt.Errorf("the label %s holds a backtick or a /", Quoted(label))
	}

	return unnamed.check("the label", label)
}

// CheckReviewer says that a row of the rubric of a committed report is of no
// reviewer there is, or is nil when it is of one.
func CheckReviewer(reviewer string) error {
	if reviewer != "spec" && reviewer != "quality" && reviewer != "security" {
		return fmt.Errorf("a row of the rubric is of no reviewer there is: %s", Quoted(reviewer))
	}

	return nil
}

// CheckReviewerOf says that the reviewer a committed report gives the group id
// is not the one the id starts with, or is nil when it is.
func CheckReviewerOf(id, reviewer string) error {
	if !strings.HasPrefix(id, reviewer+"/") {
		return fmt.Errorf("the reviewer of group %s is not the one its id starts with: %s", Quoted(id), Quoted(reviewer))
	}

	return nil
}

var findingID = regexp.MustCompile(`^[A-Za-z0-9_-]+#[0-9]+$`)

// CheckFindingID says that id, of a finding in a committed report, is not the
// run's id, # and a number, or is nil when it is.
func CheckFindingID(id string) error {
	if !findingID.MatchString(id) {
		return fmt.Errorf("a finding id is not <run>#<number>: %s", Quoted(id))
	}

	return nil
}

// Check says all that is wrong with the group, and nothing when it holds up.
func (g Group) Check(unnamed Names, committed Committed) (faults []error) {
	// An id starts with the reviewer's name, which a folder may have too.
	_, words, _ := strings.Cut(g.ID, "/")
	faults = append(faults, committed.refused(g.ID, unnamed).checkPart("group id", g.ID, words),
		committed.refused(g.Title, unnamed).check("the title of group "+Quoted(g.ID)+",", g.Title))
	if !groupID.MatchString(g.ID) {
		faults = append(faults, fmt.Errorf("group id %s is not <reviewer>/<words-with-dashes>", Quoted(g.ID)))
	}
	switch {
	case g.Title == "":
		faults = append(faults, fmt.Errorf("group %s has no title", Quoted(g.ID)))
	case strings.ContainsAny(g.Title, "`/"):
		faults = append(faults, fmt.Errorf("the title of group %s holds a backtick or a /: %s", Quoted(g.ID), Quoted(g.Title)))
	}
	if g.Sort != Tool && g.Sort != Sonnet && g.Sort != Opus {
		faults = append(faults, fmt.Errorf("the sort of group %s is not tool, sonnet or opus: %s", Quoted(g.ID), Quoted(g.Sort)))
	}

	return slices.DeleteFunc(faults, func(fault error) bool { return fault == nil })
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
		faults = append(faults, fmt.Errorf("the severity is not must or should: %s", Quoted(finding.Severity)))
	}
	if finding.Fate != Fixed && finding.Fate != LetGo && finding.Fate != Unknown {
		faults = append(faults, fmt.Errorf("the fate is not fixed, let go or unknown: %s", Quoted(string(finding.Fate))))
	}
	if finding.Story {
		return faults
	}
	switch {
	case !slices.ContainsFunc(groups, func(group Group) bool { return group.ID == finding.Group }):
		faults = append(faults, fmt.Errorf("it names a group the answer does not list: %s", Quoted(finding.Group)))
	case !strings.HasPrefix(finding.Group, run.Reviewer+"/"):
		faults = append(faults, fmt.Errorf("it is in a group of another reviewer: %s", Quoted(finding.Group)))
	}
	if err := CheckLabel(finding.Touches, b.Committed.refused(finding.Touches, b.Unnamed)); err != nil {
		faults = append(faults, fmt.Errorf("what it touches: %w", err))
	}

	return faults
}

// sorts says whether the answer says anything of the run.
func (a Answer) sorts(run string) bool {
	return slices.Contains(a.NoFindings, run) ||
		slices.ContainsFunc(a.Findings, func(finding Finding) bool { return finding.Run == run })
}

// quotedLength is how many characters of a value an error quotes.
const quotedLength = 60

// Quoted is the value in quotes, only its start when it is long: the error goes
// on to a session, and the value is a sorter's words over reports.
func Quoted(value string) string {
	if runes := []rune(value); len(runes) > quotedLength {
		value = string(runes[:quotedLength]) + "…"
	}

	return strconv.Quote(value)
}
