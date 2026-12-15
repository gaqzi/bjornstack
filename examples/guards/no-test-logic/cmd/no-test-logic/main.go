// Command no-test-logic runs the no-test-logic analyzer on its own.
package main

import (
	"golang.org/x/tools/go/analysis/singlechecker"

	"example.com/guards/no-test-logic/analyzer"
)

func main() {
	singlechecker.Main(analyzer.Analyzer)
}
