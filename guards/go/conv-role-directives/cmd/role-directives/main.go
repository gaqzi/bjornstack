// Command role-directives runs the v-role-directives analyzers on
// their own.
package main

import (
	"golang.org/x/tools/go/analysis/multichecker"

	"github.com/gaqzi/bjornstack/guards/go/conv-role-directives/analyzer"
)

func main() {
	multichecker.Main(analyzer.All...)
}
