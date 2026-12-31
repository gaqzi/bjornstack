// Package findings is the report of what reviews keep finding: its numbers,
// computed from the runs and what the sorters made of them, and its text.
package findings

import (
	"cmp"
	"maps"
	"path"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/gaqzi/bjornstack/bs/internal/review"
	"github.com/gaqzi/bjornstack/bs/internal/sorting"
	"github.com/gaqzi/bjornstack/bs/internal/spend"
)

// Row is what the reviews found of one group. All but FixRoundFindings is of
// the reviews alone.
type Row struct {
	ID       string `json:"id"`
	Reviewer string `json:"reviewer"`
	Title    string `json:"title"`
	Sort     string `json:"sort"`
	Findings int    `json:"findings"`
	// Reviews of the reviewer's Of have a finding in the group.
	Reviews          int `json:"reviews"`
	Of               int `json:"of"`
	Percent          int `json:"percent"`
	FixRoundFindings int `json:"fix_round_findings"`
	// Fixed, LetGo and Unknown are what became of all its findings, those of
	// fix rounds included.
	Fixed     int      `json:"fixed"`
	LetGo     int      `json:"let_go"`
	Unknown   int      `json:"unknown"`
	FileTypes []string `json:"file_types"`
	// Example is from a named project, or empty when none has one.
	Example string `json:"example"`
	// ExampleProject is the key of the project the example is from.
	ExampleProject string `json:"example_project,omitempty"`
	// ExampleFixed says that the finding the example is of was fixed.
	ExampleFixed bool `json:"example_fixed,omitempty"`
	// ProjectKeys are the keys of the projects whose reviews have a finding in
	// the group, each once.
	ProjectKeys []string `json:"project_keys"`
	// ReviewsSoFar and FindingsSoFar are Reviews and Findings, EstimateUSD
	// what a guard would save, and ProjectKeys, over all reports once Compare
	// has added those before.
	ReviewsSoFar  int     `json:"reviews_so_far"`
	FindingsSoFar int     `json:"findings_so_far"`
	EstimateUSD   float64 `json:"estimate_usd"`
	// Before and Change are the share of the last report and the points it
	// changed by, New says that the last did not have the group, and
	// NoReviews that there was none now, so that Percent is the last share.
	Before    int  `json:"before_percent,omitzero"`
	Change    int  `json:"change,omitzero"`
	New       bool `json:"new,omitzero"`
	NoReviews bool `json:"no_reviews,omitzero"`
	// NoShare says that Percent is no share: the reviewer has made no review
	// since the group was first listed. The first report where it has one says
	// that the group is new.
	NoShare bool `json:"no_share,omitzero"`
	// Built says that the group's guard was closed as landed since the last
	// report.
	Built bool `json:"guard_built,omitzero"`
}

// Model is how many reviews a model made.
type Model struct {
	Name    string `json:"name"`
	Reviews int    `json:"reviews"`
}

// Report is what a report holds. It holds no text of a project that is not
// named.
type Report struct {
	Name string `json:"name"`
	// Until is when what the report holds was collected: the next one counts
	// what is written after it.
	Until time.Time `json:"until,omitzero"`
	// Previous is the name of the report this one is set against, empty with
	// none.
	Previous string `json:"previous,omitempty"`
	// ReviewsSoFar are the reviews of each reviewer in all reports.
	ReviewsSoFar map[string]int `json:"reviews_so_far"`
	// BuiltNotKnown says why the built guards are not marked, and is empty
	// when they are.
	BuiltNotKnown string `json:"built_not_known,omitempty"`
	// Oldest and Newest are the dates of the reports read.
	Oldest                string        `json:"oldest"`
	Newest                string        `json:"newest"`
	Counts                review.Counts `json:"counts"`
	Groups                []Row         `json:"groups"`
	StoryFindings         int           `json:"story_findings"`
	FixRoundStoryFindings int           `json:"fix_round_story_findings"`
	Models                []Model       `json:"reviews_by_model"`
	Spend                 spend.Summary `json:"spend"`
	Guards                []Guard       `json:"proposed_guards"`
	Rubric                []RubricRow   `json:"rubric"`
}

// group is a row while it is counted.
type group struct {
	row       Row
	runs      map[string]bool
	projects  map[string]bool
	fileTypes map[string]bool
}

// Build counts what answers say of runs. Its dates are those in zone. Name
// and Counts are left for the caller.
func Build(runs []review.Run, answers []sorting.Answer, zone *time.Location) Report {
	var got Report
	runsByID := map[string]review.Run{}
	of := reviewsOf(runs)
	models := map[string]int{}
	var times []time.Time
	for _, run := range runs {
		runsByID[run.ID] = run
		for _, report := range run.Reports {
			times = append(times, report.Time)
			if report.Kind == review.First {
				models[run.Model]++
			}
		}
	}
	if len(times) > 0 {
		got.Oldest = slices.MinFunc(times, time.Time.Compare).In(zone).Format(time.DateOnly)
		got.Newest = slices.MaxFunc(times, time.Time.Compare).In(zone).Format(time.DateOnly)
	}
	for _, name := range slices.Sorted(maps.Keys(models)) {
		got.Models = append(got.Models, Model{Name: name, Reviews: models[name]})
	}
	got.Groups = got.count(runsByID, answers)
	for i, row := range got.Groups {
		got.Groups[i].Of = of[row.Reviewer]
		got.Groups[i].Percent = percent(row.Reviews, of[row.Reviewer])
	}
	slices.SortFunc(got.Groups, order)

	return got
}

// reviewsOf is how many reviews each reviewer made in runs.
func reviewsOf(runs []review.Run) map[string]int {
	of := map[string]int{}
	for _, run := range runs {
		for _, report := range run.Reports {
			if report.Kind == review.First {
				of[run.Reviewer]++
			}
		}
	}

	return of
}

// count counts the story findings into the report, drafts its rubric and
// returns a row for each group with a finding.
func (r *Report) count(runs map[string]review.Run, answers []sorting.Answer) []Row {
	titles := map[string]sorting.Group{}
	groups := map[string]*group{}
	draft := rubric{}
	nth := map[string]int{}
	for _, answer := range answers {
		for _, given := range answer.Groups {
			if _, ok := titles[given.ID]; !ok {
				titles[given.ID] = given
			}
		}
		for _, finding := range answer.Findings {
			run := runs[finding.Run]
			first := run.Reports[finding.Report-1].Kind == review.First
			nth[run.ID]++
			switch id := findingID(run.ID, nth[run.ID]); {
			case finding.Story:
			case first:
				draft.add(run.Reviewer, id, titles[finding.Group], finding)
			case titles[finding.Group].Sort == sorting.Opus:
				row := draft.row(run.Reviewer, finding.Touches)
				row.FixRoundOpus = append(row.FixRoundOpus, id)
			}
			switch {
			case finding.Story && first:
				r.StoryFindings++
			case finding.Story:
				r.FixRoundStoryFindings++
			default:
				add(groups, titles[finding.Group], run, finding, first)
			}
		}
	}
	rows := make([]Row, 0, len(groups))
	for _, g := range groups {
		g.row.Reviews = len(g.runs)
		g.row.FileTypes = slices.Sorted(maps.Keys(g.fileTypes))
		g.row.ProjectKeys = slices.Sorted(maps.Keys(g.projects))
		rows = append(rows, g.row)
	}
	r.Rubric = draft.rows()

	return rows
}

// add counts finding, of the run's review when first, into its group.
func add(groups map[string]*group, given sorting.Group, run review.Run, finding sorting.Finding, first bool) {
	g, ok := groups[given.ID]
	if !ok {
		reviewer, _, _ := strings.Cut(given.ID, "/")
		g = &group{
			row:  Row{ID: given.ID, Reviewer: reviewer, Title: given.Title, Sort: given.Sort},
			runs: map[string]bool{}, projects: map[string]bool{}, fileTypes: map[string]bool{},
		}
		groups[given.ID] = g
	}
	switch finding.Fate {
	case sorting.Fixed:
		g.row.Fixed++
	case sorting.LetGo:
		g.row.LetGo++
	case sorting.Unknown:
		g.row.Unknown++
	}
	if !first {
		g.row.FixRoundFindings++

		return
	}
	g.row.Findings++
	g.runs[run.ID] = true
	g.projects[run.ProjectKey] = true
	ext := fileType(finding.File)
	if !run.Named {
		ext = shownType(ext)
	}
	g.fileTypes[ext] = true
	fixed := finding.Fate == sorting.Fixed
	if g.row.Example == "" && mayShow(given.ID, fixed) {
		if words := example(run, finding); words != "" {
			g.row.Example, g.row.ExampleProject, g.row.ExampleFixed = words, run.ProjectKey, fixed
		}
	}
}

// mayShow says whether an example of the group may be shown, of a finding that
// was fixed or not: a security finding that may still stand is not quoted.
func mayShow(group string, fixed bool) bool {
	return fixed || !strings.HasPrefix(group, "security/")
}

// lineNumber matches what follows a file's name to point into it.
var lineNumber = regexp.MustCompile(`(:[0-9]+([-,:][0-9]+)*)$`)

// extension matches what is taken for the extension of a file.
var extension = regexp.MustCompile(`^\.[A-Za-z0-9]{1,8}$`)

// fileType is the extension of file, which may end in a line number. The file
// is a sorter's words over a report, so anything else is none, as is what a
// name that starts with a dot ends in.
func fileType(file string) string {
	name := path.Base(lineNumber.ReplaceAllString(file, ""))
	if ext := path.Ext(name); extension.MatchString(ext) && !strings.HasPrefix(name, ".") {
		return ext
	}

	return "none"
}

// known are the extensions the report shows of a project that is not named:
// any other says something of that project.
var known = []string{
	".bash", ".c", ".cfg", ".clj", ".conf", ".cpp", ".cs", ".css", ".dart", ".env", ".ex", ".exs", ".fish", ".go",
	".h", ".hpp", ".hs", ".html", ".ini", ".java", ".js", ".json", ".jsx", ".kt", ".lock", ".lua", ".md", ".mod",
	".nix", ".php", ".proto", ".py", ".rb", ".rs", ".scala", ".scss", ".sh", ".sql", ".sum", ".svelte", ".swift",
	".tf", ".toml", ".ts", ".tsx", ".txt", ".vue", ".xml", ".yaml", ".yml", ".zig",
}

// shownType is the file type ext as the report shows that of a project that is
// not named.
func shownType(ext string) string {
	switch lower := strings.ToLower(ext); {
	case ext == "none":
		return ext
	case slices.Contains(known, lower):
		return lower
	}

	return "other"
}

// exampleLength is how many characters of a finding an example holds.
const exampleLength = 200

// example returns the words of finding when the run's project is named and
// its report says them, which keeps out what a sorter took from elsewhere.
func example(run review.Run, finding sorting.Finding) string {
	text := oneLine(finding.Text)
	if !run.Named || !strings.Contains(oneLine(run.Reports[finding.Report-1].Text), text) {
		return ""
	}

	return cut(text)
}

// cut is text as far as the length of an example.
func cut(text string) string {
	if runes := []rune(text); len(runes) > exampleLength {
		return string(runes[:exampleLength])
	}

	return text
}

// oneLine is text with each run of space as one space.
func oneLine(text string) string {
	return strings.Join(strings.Fields(text), " ")
}

// percent is part of whole, as a whole number of percent.
func percent(part, whole int) int {
	if whole == 0 {
		return 0
	}

	return (200*part + whole) / (2 * whole)
}

// order puts the highest share first, then the most findings, then by title.
func order(a, b Row) int {
	return cmp.Or(
		cmp.Compare(b.Reviews*max(a.Of, 1), a.Reviews*max(b.Of, 1)),
		cmp.Compare(b.Findings, a.Findings),
		cmp.Compare(a.Title, b.Title),
		cmp.Compare(a.ID, b.ID),
	)
}
