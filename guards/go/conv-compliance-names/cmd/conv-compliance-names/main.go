// Command conv-compliance-names reports interfaces that need a
// compliance suite and have none, and implementations whose package
// tests never call the suite.
//
// Usage: conv-compliance-names [-C dir] [packages]
//
// The packages are the whole module, ./... by default: implementations
// and their tests are judged against everything the run sees. It
// exits 1 when it reports anything and 2 when the packages do not
// load.
package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/gaqzi/bjornstack/guards/go/conv-compliance-names/suites"
)

func main() {
	dir := flag.String("C", ".", "directory to load the packages from")
	flag.Parse()
	patterns := flag.Args()
	if len(patterns) == 0 {
		patterns = []string{"./..."}
	}
	pkgs, err := suites.Load(*dir, patterns...)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	found := suites.Missing(pkgs)
	for _, f := range found {
		fmt.Println(f)
	}
	if len(found) > 0 {
		os.Exit(1)
	}
}
