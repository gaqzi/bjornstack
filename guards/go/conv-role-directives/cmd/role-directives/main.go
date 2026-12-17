// Command role-directives runs the v-role-directives analyzers on
// their own.
package main

import (
	"golang.org/x/tools/go/analysis/multichecker"

	"example.com/guards/conv-role-directives/analyzer"
)

func main() {
	multichecker.Main(analyzer.All...)
}
