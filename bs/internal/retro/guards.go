package retro

import (
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"

	"github.com/gaqzi/bjornstack/bs/internal/findings"
	"github.com/gaqzi/bjornstack/bs/internal/reportbranch"
	"github.com/gaqzi/bjornstack/bs/internal/sorting"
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

// lastGroups returns the groups of the last report of the project at root,
// none when there is no report.
func lastGroups(ctx context.Context, root string) ([]sorting.Group, error) {
	file, data, err := reportbranch.Last(ctx, root)
	if err != nil {
		return nil, fmt.Errorf("find the last report: %w", err)
	}
	if file == "" {
		return nil, nil
	}
	var last findings.Report
	if err := json.Unmarshal(data, &last); err != nil {
		return nil, fmt.Errorf("read the last report, %s: %w", file, err)
	}
	groups := make([]sorting.Group, 0, len(last.Groups))
	for _, row := range last.Groups {
		groups = append(groups, sorting.Group{ID: row.ID, Title: row.Title, Sort: row.Sort})
	}

	return groups, nil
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
		return c.finish(root, args[1])
	}

	return c.refuse()
}

// finish adds what came of the proposed guards to the report called name of
// the project at root, and writes its two files again.
func (c *Command) finish(root, name string) error {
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
