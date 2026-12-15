// Command mock-test-t runs the mock-test-t analyzer on its own.
package main

import (
	"golang.org/x/tools/go/analysis/singlechecker"

	"example.com/guards/mock-test-t/analyzer"
)

func main() {
	singlechecker.Main(analyzer.Analyzer)
}
