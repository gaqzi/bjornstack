// Command defer-close-written runs the defer-close-written analyzer on its own.
package main

import (
	"golang.org/x/tools/go/analysis/singlechecker"

	"github.com/gaqzi/bjornstack/guards/go/defer-close-written/analyzer"
)

func main() {
	singlechecker.Main(analyzer.Analyzer)
}
