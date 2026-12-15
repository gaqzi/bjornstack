// Command api starts from context.Background() in main, which
// ctx-sources allows.
package main

import (
	"context"
	"fmt"

	"example.com/guards/ctx-keys/good/auth"
	"example.com/guards/ctx-keys/good/store"
)

func main() {
	ctx := auth.WithPrincipal(context.Background(), "ada")
	user, _ := auth.Principal(ctx)
	fmt.Println(store.LoadContext(ctx, user))
}
