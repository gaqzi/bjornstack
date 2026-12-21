// Command conv-errors-is-as reports exported error identities that no
// errors.Is, errors.As or errors.AsType call outside tests names.
//
// Usage: conv-errors-is-as [-C dir] [packages]
//
// The packages are the whole application module, ./... by default:
// an identity is judged against every caller the run sees. It exits 1
// when it reports anything and 2 when the packages do not load.
package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/gaqzi/bjornstack/guards/go/conv-errors-is-as/identities"
)

func main() {
	dir := flag.String("C", ".", "directory to load the packages from")
	flag.Parse()
	patterns := flag.Args()
	if len(patterns) == 0 {
		patterns = []string{"./..."}
	}
	pkgs, err := identities.Load(*dir, patterns...)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	found := identities.Unhandled(pkgs)
	for _, f := range found {
		fmt.Println(f)
	}
	if len(found) > 0 {
		os.Exit(1)
	}
}
