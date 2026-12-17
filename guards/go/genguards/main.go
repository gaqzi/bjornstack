// Command genguards regenerates the guard READMEs, the index and the
// catalog links of guards/go. Run it through the generate script.
package main

import (
	"os"

	"example.com/guards/genguards/gen"
)

func main() {
	os.Exit(gen.Run(os.Args[1:], os.Stdout, os.Stderr))
}
