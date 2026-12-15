// Command double-names runs the double-names analyzer on its own.
package main

import (
	"golang.org/x/tools/go/analysis/singlechecker"

	"example.com/guards/conv-double-names/analyzer"
)

func main() {
	singlechecker.Main(analyzer.Analyzer)
}
