package cli_test

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/bs/internal/cli"
	"github.com/gaqzi/bjornstack/bs/internal/gomagi"
	"github.com/gaqzi/bjornstack/bs/internal/listing"
	"github.com/gaqzi/bjornstack/bs/internal/sandbox"
)

func TestCommand_Run_says_of_a_status_it_does_not_know_only_that(t *testing.T) {
	t.Setenv("GOMODCACHE", t.TempDir())
	_, pkg := module(t)
	run := func(context.Context, sandbox.Command) ([]byte, error) {
		return []byte(`{"files": {"a.go": {"source": "x := 1\n", "mutants": [
			{"mutatorName": "CHANGE_NUMBERS", "location": {"start": {"line": 1}}, "status": "Ignored"}
		]}}}`), nil
	}
	mutate := func(ctx context.Context, target gomagi.Target) ([]listing.Mutant, []string, error) {
		return gomagi.Mutate(ctx, run, "gomagi", target)
	}
	var out, errOut strings.Builder
	err := cli.New(mutate, "abc123", "linux", &out, &errOut).Run(t.Context(), pkg, nil)

	code, says := cli.Exit(err)

	require.Equal(t, 1, code, "expected the exit code of a run that failed")
	require.Equal(t, "bs-mutate: gomagi's report has a status this version does not know: Ignored\n",
		says, "expected these words alone")
	require.Empty(t, out.String(), "expected no list")
}
