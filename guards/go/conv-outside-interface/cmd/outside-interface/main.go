// Command outside-interface runs the ifaceconsumer analyzer on its own.
package main

import (
	"golang.org/x/tools/go/analysis/singlechecker"

	"github.com/gaqzi/bjornstack/guards/go/conv-outside-interface/analyzer"
)

func main() {
	singlechecker.Main(analyzer.IfaceConsumer)
}
