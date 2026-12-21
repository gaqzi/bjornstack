// Command bb-suite-require runs the bbsuiterequire analyzer on its own.
package main

import (
	"golang.org/x/tools/go/analysis/singlechecker"

	"github.com/gaqzi/bjornstack/guards/go/bb-suite-require/bbsuiterequire"
)

func main() {
	singlechecker.Main(bbsuiterequire.Analyzer)
}
