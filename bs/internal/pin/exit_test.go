package pin_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/bs/internal/pin"
)

func TestExit_chooses_the_code_and_says_why_update_gomagi_failed(t *testing.T) {
	cases := []struct {
		name string
		err  error
		code int
		says string
	}{
		{name: "exits 0 when it did not fail", err: nil, code: 0, says: ""},
		{name: "exits 2 with the usage", err: pin.ErrUsage, code: 2,
			says: "usage: script/update-gomagi [<version>]\n"},
		{name: "exits 1 with the failed step", err: errors.New("tidy bs/gotools: boom"), code: 1,
			says: "update-gomagi: tidy bs/gotools: boom\n"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			code, says := pin.Exit(c.err)

			require.Equal(t, c.code, code, "expected this exit code")
			require.Equal(t, c.says, says, "expected this to be said")
		})
	}
}
