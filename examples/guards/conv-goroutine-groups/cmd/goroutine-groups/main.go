// Command goroutine-groups runs the goroutine-groups analyzer on its
// own.
package main

import (
	"golang.org/x/tools/go/analysis/singlechecker"

	"example.com/guards/conv-goroutine-groups/analyzer"
)

func main() {
	singlechecker.Main(analyzer.Analyzer)
}
