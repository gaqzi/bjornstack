// Command t-scope runs the t-scope analyzer on its own.
package main

import (
	"golang.org/x/tools/go/analysis/singlechecker"

	"example.com/guards/t-scope/analyzer"
)

func main() {
	singlechecker.Main(analyzer.Analyzer)
}
