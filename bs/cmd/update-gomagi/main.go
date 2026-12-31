// Command update-gomagi moves the gomagi that bjornstack's flake builds to
// another version, the latest with none given. script/update-gomagi runs it.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/gaqzi/bjornstack/bs/internal/pin"
)

func main() {
	ctx, stop := pin.Stoppable(context.Background())
	repo := flag.String("repo", ".", "the folder of bjornstack's repository")
	flag.Parse()
	err := run(ctx, *repo, flag.Args())
	stop()
	code, says := pin.Exit(err)
	_, _ = fmt.Fprint(os.Stderr, says)
	os.Exit(code)
}

func run(ctx context.Context, repo string, args []string) error {
	version, err := pin.Version(args)
	if err != nil {
		return err
	}
	root, err := filepath.Abs(repo)
	if err != nil {
		return fmt.Errorf("find the repository: %w", err)
	}
	change, err := pin.Update(ctx, pin.Exec, root, version)
	if err != nil {
		return err
	}
	if _, err := fmt.Fprintln(os.Stdout, change); err != nil {
		return fmt.Errorf("print: %w", err)
	}

	return nil
}
