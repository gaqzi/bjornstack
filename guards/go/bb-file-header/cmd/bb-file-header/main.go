// Command bb-file-header runs the bb-file-header analyzer on its own.
package main

import (
	"golang.org/x/tools/go/analysis/singlechecker"

	"example.com/guards/bb-file-header/analyzer"
)

func main() {
	singlechecker.Main(analyzer.Analyzer)
}
