package drift

import (
	"context"
	"fmt"

	"github.com/gaqzi/bjornstack/script/source-drift/internal/gomd"
)

// Citation is one cite of a rule, with the row that pins its source.
type Citation struct {
	Rule gomd.Rule
	Row  gomd.Row
	Cite gomd.Cite
}

// Change is what happened to a file between a pin and HEAD.
type Change struct {
	// Gone reports that the file was removed or renamed.
	Gone bool
	// Patch is the unified diff of the file, empty when none was given.
	Patch string
}

// Comparison is a repository's difference between a pinned commit and HEAD.
type Comparison interface {
	// Change returns what happened to path; changed is false for a file left
	// as it was.
	Change(ctx context.Context, path string) (change Change, changed bool, err error)
	// File returns path as it was at the pin.
	File(ctx context.Context, path string) (string, error)
}

// Compare opens the comparison of repo's pin with HEAD.
type Compare func(ctx context.Context, repo, pin string) (Comparison, error)

// Checker checks citations against their sources.
type Checker struct {
	compare Compare
}

// NewChecker returns a Checker that reads sources through compare.
func NewChecker(compare Compare) *Checker {
	return &Checker{compare: compare}
}

type pinned struct{ repo, pin string }

type group struct{ repo, pin, path string }

type compared struct {
	comparison Comparison
	err        error
}

// Check returns a report line for each citation whose section changed, in the
// order given, and one error for each repository, pin and path that could not
// be checked. Each repository and pin is compared once.
func (c *Checker) Check(ctx context.Context, citations []Citation) (flagged []string, failures []error) {
	comparisons := map[pinned]compared{}
	failed := map[group]bool{}
	for _, citation := range citations {
		at := pinned{repo: citation.Row.Repo, pin: citation.Row.Pin}
		found, ok := comparisons[at]
		if !ok {
			found.comparison, found.err = c.compare(ctx, at.repo, at.pin)
			comparisons[at] = found
		}
		changed, err := false, found.err
		if err == nil {
			changed, err = citeChanged(ctx, found.comparison, citation.Cite)
		}
		of := group{repo: at.repo, pin: at.pin, path: citation.Cite.Path}
		switch {
		case err != nil && !failed[of]:
			failed[of] = true
			failures = append(failures, fmt.Errorf("%s %s %s (%s): %w",
				of.repo, of.path, of.pin, citation.Cite.Key, err))
		case err == nil && changed:
			flagged = append(flagged, report(citation))
		}
	}
	return flagged, failures
}

// citeChanged reads from comparison what SectionChanged needs to decide whether
// the cited part changed.
func citeChanged(ctx context.Context, comparison Comparison, cite gomd.Cite) (bool, error) {
	change, changed, err := comparison.Change(ctx, cite.Path)
	if err != nil {
		return false, fmt.Errorf("read the change: %w", err)
	}
	if !changed {
		return false, nil
	}
	var doc string
	if cite.Heading != "" && !change.Gone {
		if doc, err = comparison.File(ctx, cite.Path); err != nil {
			return false, fmt.Errorf("read the file at the pin: %w", err)
		}
	}
	return SectionChanged(change, doc, cite)
}

// SectionChanged reports whether change, made to the file cite names, changed
// the cited part. doc is that file at the pin, read only for a heading cite of a
// file that is not gone.
func SectionChanged(change Change, doc string, cite gomd.Cite) (bool, error) {
	switch {
	case change.Gone:
		return true, nil
	case cite.Heading != "":
		return headingChanged(change, doc, cite.Heading)
	case cite.Start == 0:
		return true, nil
	default:
		return linesChanged(change, cite.Start, cite.End)
	}
}

func linesChanged(change Change, start, end int) (bool, error) {
	if change.Patch == "" {
		return false, fmt.Errorf("no patch to find lines %d-%d in", start, end)
	}
	return ParsePatch(change.Patch).Touches(start, end), nil
}

func headingChanged(change Change, doc, heading string) (bool, error) {
	start, end, ok := Section(doc, heading)
	if !ok {
		return false, fmt.Errorf("heading %q not found at the pin", heading)
	}
	if change.Patch == "" {
		return false, fmt.Errorf("no patch to find heading %q in", heading)
	}
	return ParsePatch(change.Patch).TouchesSection(start, end), nil
}

func report(c Citation) string {
	line := fmt.Sprintf("%s: %s %s %s %s", c.Rule.ID, c.Row.Repo, c.Cite.Path, c.Row.Pin, section(c.Cite))
	if c.Rule.Differs {
		line += " - Differs: check the stance still differs"
	}
	return line
}

func section(cite gomd.Cite) string {
	switch {
	case cite.Heading != "":
		return `"` + cite.Heading + `"`
	case cite.Start == 0:
		return "whole file"
	case cite.Start == cite.End:
		return fmt.Sprintf("line %d", cite.Start)
	default:
		return fmt.Sprintf("lines %d-%d", cite.Start, cite.End)
	}
}
