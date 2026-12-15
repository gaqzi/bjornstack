// Command proto-compare runs the proto-compare analyzer on its own.
package main

import (
	"golang.org/x/tools/go/analysis/singlechecker"

	"example.com/guards/proto-compare/analyzer"
)

func main() {
	singlechecker.Main(analyzer.Analyzer)
}
