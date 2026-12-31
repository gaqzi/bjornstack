package retro_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/bs/internal/retro"
)

func TestExit_gives_the_code_and_the_words_for_how_a_run_ended(t *testing.T) {
	cases := []struct {
		name string
		err  error
		code int
		says string
	}{
		{name: "says nothing when it went well"},
		{name: "says no more than the usage already printed", err: retro.ErrUsage, code: 2},
		{name: "names itself before a fault", err: errors.New("boom"), code: 1, says: "bs-review-retro: boom\n"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			code, says := retro.Exit(c.err)

			require.Equal(t, c.code, code, "expected the exit code")
			require.Equal(t, c.says, says, "expected the words")
		})
	}
}
