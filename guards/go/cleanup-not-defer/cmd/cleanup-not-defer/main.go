// Command cleanup-not-defer runs the cleanup-not-defer analyzer on its own.
package main

import (
	"golang.org/x/tools/go/analysis/singlechecker"

	"github.com/gaqzi/bjornstack/guards/go/cleanup-not-defer/analyzer"
)

func main() {
	singlechecker.Main(analyzer.Analyzer)
}
