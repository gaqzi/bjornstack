// Command err-pointer runs the err-pointer analyzer on its own.
package main

import (
	"golang.org/x/tools/go/analysis/singlechecker"

	"github.com/gaqzi/bjornstack/guards/go/err-pointer/analyzer"
)

func main() {
	singlechecker.Main(analyzer.Analyzer)
}
