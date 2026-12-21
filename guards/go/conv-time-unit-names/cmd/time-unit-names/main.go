// Command time-unit-names runs the timeunitnames analyzer on its own.
package main

import (
	"golang.org/x/tools/go/analysis/singlechecker"

	"github.com/gaqzi/bjornstack/guards/go/conv-time-unit-names/analyzer"
)

func main() {
	singlechecker.Main(analyzer.Analyzer)
}
