// Package gomagi makes and runs the mutants of Go code with gomagi, and
// reads its report.
package gomagi

import (
	"encoding/json/v2"
	"fmt"
	"strings"

	"github.com/gaqzi/bjornstack/bs/internal/listing"
)

// report is the part of the Stryker report, version 2, that bs-mutate
// reads.
type report struct {
	Files map[string]struct {
		Source  string `json:"source"`
		Mutants []struct {
			MutatorName string `json:"mutatorName"`
			Replacement string `json:"replacement"`
			Location    struct {
				Start struct {
					Line   int `json:"line"`
					Column int `json:"column"`
				} `json:"start"`
			} `json:"location"`
			Status string `json:"status"`
		} `json:"mutants"`
	} `json:"files"`
}

// Read returns the mutants a report of gomagi's holds that were tried, in
// the order it has those of each file. It fails when data is not a report,
// and on a status it cannot tell caught or not.
func Read(data []byte) ([]listing.Mutant, error) {
	var r report
	if err := json.Unmarshal(data, &r); err != nil {
		return nil, fmt.Errorf("read gomagi's report: %w", err)
	}
	var mutants []listing.Mutant
	for name, f := range r.Files {
		lines := strings.Split(strings.TrimSuffix(f.Source, "\n"), "\n")
		for _, m := range f.Mutants {
			var outcome listing.Outcome
			switch m.Status {
			case "Survived":
				outcome = listing.NotCaught
			case "NoCoverage":
				outcome = listing.Unrun
			case "Killed", "Timeout":
				outcome = listing.Caught
			case "CompileError":
				continue
			default:
				return nil, fmt.Errorf("gomagi's report has a status this version does not know: %s", m.Status)
			}
			if line := m.Location.Start.Line; line < 1 || line > len(lines) {
				return nil, fmt.Errorf("gomagi's report names line %d of %s, which its source does not have", line, name)
			}
			mutants = append(mutants, listing.Mutant{
				Outcome:     outcome,
				File:        name,
				Line:        m.Location.Start.Line,
				Column:      m.Location.Start.Column,
				Code:        lines[m.Location.Start.Line-1],
				Kind:        strings.ReplaceAll(strings.ToLower(m.MutatorName), "_", "-"),
				Replacement: m.Replacement,
			})
		}
	}

	return mutants, nil
}
