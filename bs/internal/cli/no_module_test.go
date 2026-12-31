package cli_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/bs/internal/cli"
	"github.com/gaqzi/bjornstack/bs/internal/testsetup"
)

func TestCommand_Run_says_in_full_that_no_module_holds_the_folder(t *testing.T) {
	cases := []struct {
		name, file, says string
	}{
		{name: "with none below", file: "side/xgo.mod", says: "bs-mutate: no Go module holds this folder.\n"},
		{
			name: "with one below", file: "svc/go.mod",
			says: "bs-mutate: no Go module holds this folder. Modules below it: svc\n",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			repo := testsetup.NewRepo(t)
			repo.Write(c.file, "")
			repo.Commit()
			var out, errOut strings.Builder
			err := cli.New(unused(t), "abc123", "linux", &out, &errOut).Run(t.Context(), repo.Path("."), nil)

			_, says := cli.Exit(err)

			require.Equal(t, c.says, says, "expected to be told this and no more")
		})
	}
}
