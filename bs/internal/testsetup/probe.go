package testsetup

import (
	"fmt"
	"strings"
)

// CalcUnnoticed is Calc with a change that CalcTest does not notice.
const CalcUnnoticed = `// Package calc grades scores.
package calc

// Grade names a score.
func Grade(score int) string {
	if score > 100 {
		return "over"
	}
	return "pass"
}
`

// Probe is a test file for the calc package of a module at example.com/svc:
// one test, with body, that imports imports besides testing. The test looks
// at what it can reach from where it runs.
func Probe(body string, imports ...string) string {
	quoted := make([]string, 0, len(imports))
	for _, name := range imports {
		quoted = append(quoted, fmt.Sprintf("\t%q\n", name))
	}

	return "package calc_test\n\nimport (\n\t\"testing\"\n" + strings.Join(quoted, "") + ")\n\n" +
		"func " + "TestProbe(t *testing.T) {\n" + body + "\n}\n"
}
