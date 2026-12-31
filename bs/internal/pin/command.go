package pin

import (
	"context"
	"errors"
	"os/signal"
	"syscall"
)

// Stoppable returns a context that SIGINT and SIGTERM end, and not the
// process, so that Update puts the files back. The caller calls stop when
// done.
func Stoppable(parent context.Context) (ctx context.Context, stop context.CancelFunc) {
	return signal.NotifyContext(parent, syscall.SIGINT, syscall.SIGTERM)
}

// Exit returns the code update-gomagi exits with after err, and what it then
// says on stderr: 0 and nothing with no error, 2 and the usage for ErrUsage,
// and else 1 and err.
func Exit(err error) (code int, says string) {
	switch {
	case errors.Is(err, ErrUsage):
		return 2, "usage: script/update-gomagi [<version>]\n"
	case err != nil:
		return 1, "update-gomagi: " + err.Error() + "\n"
	}

	return 0, ""
}
