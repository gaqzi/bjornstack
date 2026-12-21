// Command t-scope runs the t-scope analyzer on its own.
package main

import (
	"golang.org/x/tools/go/analysis/singlechecker"

	"github.com/gaqzi/bjornstack/guards/go/t-scope/analyzer"
)

func main() {
	singlechecker.Main(analyzer.Analyzer)
}
