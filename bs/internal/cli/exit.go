package cli

import "errors"

// Exit returns the code bs-mutate exits with after Run returned err, and what
// it then says on stderr: 0 with no error, 2 for ErrUsage, both with nothing
// more to say, and else 1 with err.
func Exit(err error) (code int, says string) {
	switch {
	case errors.Is(err, ErrUsage):
		return 2, ""
	case err != nil:
		return 1, "bs-mutate: " + err.Error() + "\n"
	}

	return 0, ""
}
