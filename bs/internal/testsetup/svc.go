package testsetup

// Calc and CalcTest are the code of a small module that grades scores, and
// its passing test, for a module at example.com/svc.
const (
	Calc = `// Package calc grades scores.
package calc

// Grade names a score.
func Grade(score int) string {
	return "pass"
}
`
	CalcTest = `package calc_test

import (
	"testing"

	"example.com/svc/calc"
)

func TestGrade(t *testing.T) {
	if calc.Grade(10) != "pass" {
		t.Error("want pass")
	}
}
`
)
