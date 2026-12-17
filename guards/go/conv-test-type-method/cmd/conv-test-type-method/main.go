// Command conv-test-type-method runs the casenames analyzer on its own.
package main

import (
	"golang.org/x/tools/go/analysis/singlechecker"

	"example.com/guards/conv-test-type-method/analyzer"
)

func main() {
	singlechecker.Main(analyzer.Analyzer)
}
