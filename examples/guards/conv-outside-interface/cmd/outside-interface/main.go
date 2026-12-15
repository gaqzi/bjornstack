// Command outside-interface runs the ifaceconsumer analyzer on its own.
package main

import (
	"golang.org/x/tools/go/analysis/singlechecker"

	"example.com/guards/conv-outside-interface/analyzer"
)

func main() {
	singlechecker.Main(analyzer.IfaceConsumer)
}
