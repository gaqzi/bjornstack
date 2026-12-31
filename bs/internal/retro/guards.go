package retro

import (
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/gaqzi/bjornstack/bs/internal/findings"
	"github.com/gaqzi/bjornstack/bs/internal/reportbranch"
	"github.com/gaqzi/bjornstack/bs/internal/sorting"
	"github.com/gaqzi/bjornstack/bs/internal/tracker"
)

const (
	// toFileName holds the guards to be filed, and outcomesName what came of
	// each, which whoever files them writes.
	toFileName   = "to-file.json"
	outcomesName = "guards.json"
)

// reportName matches the name of a report: a date, with a suffix from the
// second of its day.
var reportName = regexp.MustCompile(`^[0-9]{4}-[0-9]{2}-[0-9]{2}(-[0-9]+)?$`)

// lastReport returns the last report of the project at root, the zero Report
// when there is none. It is committed, so what it holds is not checked for the
// names of projects.
func lastReport(ctx context.Context, root string) (findings.Report, error) {
	var last findings.Report
	file, data, err := reportbranch.Last(ctx, root)
	if err != nil {
		return last, fmt.Errorf("find the last report: %w", err)
	}
	if file == "" {
		return last, nil
	}
	if err := json.Unmarshal(data, &last); err != nil {
		return last, fmt.Errorf("read the last report, %s: %w", file, err)
	}
	if err := errors.Join(checkName(last.Name, file), check(last)); err != nil {
		return last, fmt.Errorf("read the last report, %s: %w", file, err)
	}

	return last, nil
}

// checkName says that name, of the report in file, is not the one the file is
// called by, or is nil when it is: it is printed, and reports are told apart by
// it.
func checkName(name, file string) error {
	if name != strings.TrimSuffix(path.Base(file), ".json") {
		return fmt.Errorf("its name is not its file's: %s", sorting.Quoted(name))
	}

	return nil
}

// check says all that the report holds that a sorter's answer may not: its
// words go on to a sorter and to whoever files the guards.
func check(report findings.Report) error {
	var faults []error
	for _, group := range held(report) {
		faults = append(faults, group.Check(nil, nil)...)
	}
	for _, row := range report.Groups {
		faults = append(faults, sorting.CheckReviewerOf(row.ID, row.Reviewer))
	}
	for _, row := range report.Rubric {
		faults = append(faults, sorting.CheckLabel(row.Touches, nil), sorting.CheckReviewer(row.Reviewer))
		for _, group := range row.Groups {
			faults = append(faults, sorting.CheckReviewerOf(group.ID, row.Reviewer))
		}
		for _, id := range slices.Concat(row.IDs, row.FixRoundOpus) {
			faults = append(faults, sorting.CheckFindingID(id))
		}
	}
	for _, why := range []string{report.Spend.Before.NotKnown, report.Spend.After.NotKnown} {
		if why != "" && !tracker.OwnWords(why) {
			faults = append(faults, fmt.Errorf("why the landed are not known is not the tracker's: %s", sorting.Quoted(why)))
		}
	}

	return errors.Join(faults...)
}

// held returns every group the report speaks of.
func held(report findings.Report) []sorting.Group {
	groups := groupsOf(report)
	for _, guard := range report.Guards {
		groups = append(groups, sorting.Group{ID: guard.Group, Title: guard.Title, Sort: sorting.Tool})
	}
	for _, row := range report.Rubric {
		for _, group := range row.Groups {
			groups = append(groups, sorting.Group{ID: group.ID, Title: group.Title, Sort: sorting.Tool})
		}
	}

	return groups
}

// committedIn returns the ids, titles and labels the report holds.
func committedIn(report findings.Report) sorting.Committed {
	words := sorting.Committed{}
	for _, group := range held(report) {
		words[group.ID], words[group.Title] = true, true
	}
	for _, row := range report.Rubric {
		words[row.Touches] = true
	}

	return words
}

// groupsOf returns the groups of the report.
func groupsOf(report findings.Report) []sorting.Group {
	groups := make([]sorting.Group, 0, len(report.Groups))
	for _, row := range report.Groups {
		groups = append(groups, sorting.Group{ID: row.ID, Title: row.Title, Sort: row.Sort})
	}

	return groups
}

// built marks in made the guards of last whose issue the project at root
// closed up to until. A tracker that does not answer leaves that not known.
func (c *Command) built(ctx context.Context, root string, made *findings.Report, last findings.Report) {
	if !slices.ContainsFunc(last.Guards, func(guard findings.Guard) bool { return guard.Issue != "" }) {
		return
	}
	issues, err := c.tracker.Closed(ctx, root, last.Until, made.Until)
	if err != nil {
		made.BuiltNotKnown = err.Error()

		return
	}
	closed := make([]string, 0, len(issues))
	for _, issue := range issues {
		if issue.Landed() {
			closed = append(closed, issue.ID)
		}
	}
	made.Built(last, closed)
}

// toFile is a guard to be filed.
type toFile struct {
	Group string `json:"group"`
	Title string `json:"title"`
	// DescriptionFile holds what the issue for it is to say.
	DescriptionFile string `json:"description_file"`
}

// writeToFile writes to folder the guards among guards that are to be filed,
// removes the outcomes of an earlier report, and returns how many there are.
func writeToFile(folder string, guards []findings.Guard) (int, error) {
	list := struct {
		Guards []toFile `json:"guards"`
	}{Guards: []toFile{}}
	for _, guard := range guards {
		if guard.OtherProject {
			continue
		}
		file := filepath.Join(folder, fmt.Sprintf("guard-%03d.md", len(list.Guards)+1))
		if err := writeFile(file, []byte(guard.Description())); err != nil {
			return 0, err
		}
		list.Guards = append(list.Guards, toFile{Group: guard.Group, Title: guard.Title, DescriptionFile: file})
	}
	if err := os.Remove(filepath.Join(folder, outcomesName)); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return 0, fmt.Errorf("remove the outcomes of before: %w", err)
	}

	return len(list.Guards), writeJSON(filepath.Join(folder, toFileName), list)
}

// reportOrFinish runs the report command with args in the project at root.
func (c *Command) reportOrFinish(ctx context.Context, root string, args []string) error {
	switch {
	case len(args) == 0:
		return c.report(ctx, root)
	case len(args) == 2 && args[0] == "--finish" && reportName.MatchString(args[1]):
		return c.finish(ctx, root, args[1])
	}

	return c.refuse()
}

// finish adds what came of the proposed guards to the report called name of
// the project at root, and writes its two files again.
func (c *Command) finish(ctx context.Context, root, name string) error {
	committed, err := reportbranch.Committed(ctx, root, name)
	if err != nil {
		return fmt.Errorf("see whether the report is committed: %w", err)
	}
	if committed {
		return fmt.Errorf("the report %s is committed, and a committed report is not edited", name)
	}
	place := reportbranch.At(root, name)
	folder := filepath.Join(place.Worktree, reportbranch.Folder)
	var made findings.Report
	if err := readJSON(filepath.Join(folder, name+".json"), &made); err != nil {
		return fmt.Errorf("read the report: %w", err)
	}
	var came struct {
		Guards []findings.Outcome `json:"guards"`
	}
	if err := readJSON(filepath.Join(folderOf(root), outcomesName), &came); err != nil {
		return fmt.Errorf("read what came of the guards: %w", err)
	}
	if err := made.Finish(came.Guards); err != nil {
		return err
	}
	if err := writeReport(folder, made); err != nil {
		return err
	}

	return printTo(c.stdout, fmt.Sprintf("report: %s\nworktree: %s\n", place.Name, place.Worktree))
}

// readJSON reads the JSON in the file at name into v.
func readJSON(name string, v any) error {
	data, err := os.ReadFile(name)
	if err != nil {
		return fmt.Errorf("read a file: %w", err)
	}
	if err := json.Unmarshal(data, v); err != nil {
		return fmt.Errorf("decode %s: %w", name, err)
	}

	return nil
}
