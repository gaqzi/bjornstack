package drift

import (
	"slices"

	"github.com/gaqzi/bjornstack/script/source-drift/internal/gomd"
)

// Plan reads every rule's Source line against the table. It returns the
// citations to check, in rule order, and each row cited but not fetched once.
// It fails on the first Source line that cannot be read.
func Plan(rules []gomd.Rule, table gomd.Table) ([]Citation, []gomd.Row, error) {
	var citations []Citation
	var listed []gomd.Row
	for _, rule := range rules {
		cites, rows, err := table.Cites(rule.Source)
		if err != nil {
			return nil, nil, err // names the key or the Source line; the command prints it as is
		}
		for _, cite := range cites {
			citations = append(citations, Citation{Rule: rule, Row: table[cite.Key], Cite: cite})
		}
		for _, row := range rows {
			if !slices.Contains(listed, row) {
				listed = append(listed, row)
			}
		}
	}
	return citations, listed, nil
}
