// Command chan-size runs the chan-size analyzer on its own.
package main

import (
	"golang.org/x/tools/go/analysis/singlechecker"

	"github.com/gaqzi/bjornstack/guards/go/chan-size/analyzer"
)

func main() {
	singlechecker.Main(analyzer.Analyzer)
}
