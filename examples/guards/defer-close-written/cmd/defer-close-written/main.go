// Command defer-close-written runs the defer-close-written analyzer on its own.
package main

import (
	"golang.org/x/tools/go/analysis/singlechecker"

	"example.com/guards/defer-close-written/analyzer"
)

func main() {
	singlechecker.Main(analyzer.Analyzer)
}
