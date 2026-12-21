// Command test-names runs the test-names analyzer on its own.
package main

import (
	"golang.org/x/tools/go/analysis/singlechecker"

	"github.com/gaqzi/bjornstack/guards/go/test-names/analyzer"
)

func main() {
	singlechecker.Main(analyzer.Analyzer)
}
