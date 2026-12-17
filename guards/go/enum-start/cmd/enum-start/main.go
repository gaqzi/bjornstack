// Command enum-start runs the enum-start analyzer on its own.
package main

import (
	"golang.org/x/tools/go/analysis/singlechecker"

	"example.com/guards/enum-start/analyzer"
)

func main() {
	singlechecker.Main(analyzer.Analyzer)
}
