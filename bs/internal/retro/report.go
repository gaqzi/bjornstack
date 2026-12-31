package retro

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/gaqzi/bjornstack/bs/internal/findings"
	"github.com/gaqzi/bjornstack/bs/internal/reportbranch"
	"github.com/gaqzi/bjornstack/bs/internal/review"
	"github.com/gaqzi/bjornstack/bs/internal/sorting"
	"github.com/gaqzi/bjornstack/bs/internal/spend"
)

// answerForm is the form of a sorter's answer. Raise it when the answer gets
// a field, or a batch holds other than before, so that the batches answered
// before are sorted again.
const answerForm = 5

// sorted is the batches of a project and what their answers say.
type sorted struct {
	batches []sorting.Batch
	// answers are those that sort their batch.
	answers []sorting.Answer
	open    []open
}

// open is a batch with no answer that sorts it.
type open struct {
	batch         sorting.Batch
	name, answers string
	// why says what is wrong with the answer there is, or is nil when there
	// is none.
	why error
}

// load reads what collect wrote in the project at root, the last report there
// is, and the answers to the batches.
func load(ctx context.Context, root string) (collected, findings.Report, sorted, error) {
	var (
		got  collected
		last findings.Report
	)
	folder := folderOf(root)
	data, err := os.ReadFile(filepath.Join(folder, "reviews.json"))
	if errors.Is(err, fs.ErrNotExist) {
		return got, last, sorted{}, errors.New("no runs to read: run bs-review-retro collect first")
	}
	if err != nil {
		return got, last, sorted{}, fmt.Errorf("read the runs: %w", err)
	}
	if err := json.Unmarshal(data, &got); err != nil {
		return got, last, sorted{}, fmt.Errorf("read the runs: %w", err)
	}
	if last, err = lastReport(ctx, root); err != nil {
		return got, last, sorted{}, err
	}
	all := sorted{batches: sorting.Batches(got.Runs)}
	committed := committedIn(last)
	for i, batch := range all.batches {
		batch.Unnamed, batch.Committed = got.Unnamed, committed
		all.batches[i] = batch
		if err := all.answer(folder, batchName(i), batch); err != nil {
			return got, last, sorted{}, err
		}
	}

	return got, last, all, nil
}

// answer reads the answer to the batch in the file name of folder.
func (s *sorted) answer(folder, name string, batch sorting.Batch) error {
	data, err := encode(batch)
	if err != nil {
		return err
	}
	hash := sha256.Sum256(append(fmt.Appendf(nil, "%d\n", answerForm), data...))
	left := open{
		batch: batch, name: name,
		answers: filepath.Join(folder, "answers", hex.EncodeToString(hash[:])+".json"),
	}
	given, err := os.ReadFile(left.answers)
	switch {
	case errors.Is(err, fs.ErrNotExist):
	case err != nil:
		return fmt.Errorf("read the answer to %s: %w", name, err)
	default:
		answer, refused := batch.Read(given)
		if refused == nil {
			s.answers = append(s.answers, answer)

			return nil
		}
		left.why = refused
	}
	s.open = append(s.open, left)

	return nil
}

// next runs the next command in the project at root.
func (c *Command) next(ctx context.Context, root string) error {
	folder := folderOf(root)
	_, last, all, err := load(ctx, root)
	if err != nil {
		return err
	}
	if len(all.open) == 0 {
		return printTo(c.stdout, "nothing left to sort\n")
	}
	groups := filepath.Join(folder, "groups.json")
	made := struct {
		Groups []sorting.Group `json:"groups"`
		// Touches are the labels given to what the findings are about.
		Touches []string `json:"touches,omitempty"`
	}{}
	for _, row := range last.Rubric {
		if !slices.Contains(made.Touches, row.Touches) {
			made.Touches = append(made.Touches, row.Touches)
		}
	}
	for _, answer := range slices.Concat([]sorting.Answer{{Groups: groupsOf(last)}}, all.answers) {
		for _, group := range answer.Groups {
			if !slices.ContainsFunc(made.Groups, func(g sorting.Group) bool { return g.ID == group.ID }) {
				made.Groups = append(made.Groups, group)
			}
		}
		for _, finding := range answer.Findings {
			if finding.Touches != "" && !slices.Contains(made.Touches, finding.Touches) {
				made.Touches = append(made.Touches, finding.Touches)
			}
		}
	}
	if err := writeJSON(groups, made); err != nil {
		return err
	}
	first := all.open[0]
	said := fmt.Sprintf("batches to sort: %d of %d\nbatch: %s\nanswer: %s\ngroups: %s\n",
		len(all.open), len(all.batches), filepath.Join(folder, first.name), first.answers, groups)
	if first.why != nil {
		said += fmt.Sprintf("not taken: %s\n", onOneLine(first.why))
	}

	return printTo(c.stdout, said)
}

// report runs the report command in the project at root.
func (c *Command) report(ctx context.Context, root string) error {
	folder := folderOf(root)
	got, last, all, err := load(ctx, root)
	if err != nil {
		return err
	}
	if len(all.open) > 0 {
		return unsorted(all.open)
	}
	place, err := reportbranch.Open(ctx, root, c.clock.Now().In(c.zone).Format(time.DateOnly))
	if err != nil {
		return fmt.Errorf("make the place of the report: %w", err)
	}
	// The groups of the last report come first: a group keeps what it was first
	// given.
	made := findings.Build(got.Runs, slices.Concat([]sorting.Answer{{Groups: groupsOf(last)}}, all.answers), c.zone)
	made.Name, made.Counts, made.Spend = place.Name, got.Counts, inZone(got.Spend, c.zone)
	made.Until = got.Until.In(c.zone)
	made.Compare(last, got.Named, got.Runs, all.answers)
	c.built(ctx, root, &made, last)
	made.Propose(review.KeyOf(root))
	if err := writeReport(filepath.Join(place.Worktree, reportbranch.Folder), made); err != nil {
		return err
	}
	toFile, err := writeToFile(folder, made.Guards)
	if err != nil {
		return err
	}

	return printTo(c.stdout, fmt.Sprintf(
		"report: %s\nbranch: %s\nworktree: %s\nguards to file: %d\nto file: %s\noutcomes: %s\n",
		place.Name, place.Branch, place.Worktree, toFile,
		filepath.Join(folder, toFileName), filepath.Join(folder, outcomesName))+made.Changes())
}

// inZone is spent with its times as they are in zone, so that the report gives
// its dates there.
func inZone(spent spend.Summary, zone *time.Location) spend.Summary {
	for _, when := range []*time.Time{&spent.ScoutLanded, &spent.Before.Since, &spent.After.Since} {
		if !when.IsZero() {
			*when = when.In(zone)
		}
	}

	return spent
}

// unsorted is the error for the batches left open.
func unsorted(left []open) error {
	runs := 0
	said := make([]string, 0, len(left))
	for _, batch := range left {
		runs += len(batch.batch.Runs)
		why := "has no answer"
		if batch.why != nil {
			why = onOneLine(batch.why)
		}
		said = append(said, batch.name+": "+why)
	}

	return fmt.Errorf("%d runs were not sorted\n%s", runs, strings.Join(said, "\n"))
}

// onOneLine is what is wrong with an answer, every fault of it on the one line.
func onOneLine(why error) string {
	return strings.ReplaceAll(why.Error(), "\n", "; ")
}

// writeReport writes the two files of the report to folder, for all to read:
// they are committed.
func writeReport(folder string, made findings.Report) error {
	data, err := encode(made)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(folder, 0o755); err != nil {
		return fmt.Errorf("make the folder of the report: %w", err)
	}
	files := map[string][]byte{".json": data, ".md": []byte(made.Markdown())}
	for extension, text := range files {
		if err := os.WriteFile(filepath.Join(folder, made.Name+extension), text, 0o644); err != nil {
			return fmt.Errorf("write the report: %w", err)
		}
	}

	return nil
}
