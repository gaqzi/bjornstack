// Rule: testpackage with skip-regexp '^$'. Catalog a-test-pkg (go.md
// test-pkg:184): export_test.go is no exception.

package bad

// SumForTest exports a detail for tests.
var SumForTest = Sum
