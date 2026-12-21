// Command api starts from context.Background() in main, which
// ctx-sources allows.
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/gaqzi/bjornstack/guards/go/ctx-keys/good/auth"
	"github.com/gaqzi/bjornstack/guards/go/ctx-keys/good/store"
)

func main() {
	ctx := auth.WithPrincipal(context.Background(), "ada")
	user, _ := auth.Principal(ctx)
	name, err := store.LoadContext(ctx, user)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if _, err := fmt.Fprintln(os.Stdout, name); err != nil {
		os.Exit(1)
	}
}
