package cli_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/bs/internal/cli"
)

func TestExit_chooses_the_code_and_says_why_bs_mutate_could_not_run(t *testing.T) {
	cases := []struct {
		name string
		err  error
		code int
		says string
	}{
		{name: "exits 0 when it ran", err: nil, code: 0, says: ""},
		{name: "exits 2 for arguments it does not take, with no more to say", err: cli.ErrUsage, code: 2, says: ""},
		{name: "exits 1 with the reason when it could not run", err: errors.New("boom"), code: 1,
			says: "bs-mutate: boom\n"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			code, says := cli.Exit(c.err)

			require.Equal(t, c.code, code, "expected this exit code")
			require.Equal(t, c.says, says, "expected this to be said")
		})
	}
}

func TestExit_is_2_for_what_Run_does_not_take(t *testing.T) {
	cases := []struct {
		name string
		args []string
	}{
		{name: "for a flag it does not know", args: []string{"--nosuch"}},
		{name: "for --since with no ref", args: []string{"--since"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, pkg := module(t)
			var out, errOut strings.Builder
			err := cli.New(unused(t), "abc123", "linux", &out, &errOut).Run(t.Context(), pkg, c.args)

			code, _ := cli.Exit(err)

			require.Equal(t, 2, code, "expected the exit code of a usage error")
		})
	}
}
