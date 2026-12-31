package cli_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/bs/internal/cli"
	"github.com/gaqzi/bjornstack/bs/internal/listing"
	"github.com/gaqzi/bjornstack/bs/internal/testsetup"
)

var errUnexpectedCall = errors.New("unexpected call")

// unused is a gomagi run a test expects no call of.
func unused(t *testing.T) cli.Mutate {
	t.Helper()

	return func(context.Context, string) ([]listing.Mutant, []string, error) {
		t.Errorf("unexpected mutate call")

		return nil, nil, errUnexpectedCall
	}
}

// module makes a committed module with a folder pkg, and returns both.
func module(t *testing.T) (root, pkg string) {
	t.Helper()
	repo := testsetup.NewRepo(t)
	repo.Write("go.mod", "")
	repo.Write("pkg/file", "")
	repo.Commit()

	return repo.Path("."), repo.Path("pkg")
}

func TestCommand_Run_lists_the_mutants_of_the_module_that_holds_the_folder(t *testing.T) {
	root, pkg := module(t)
	mutate := func(_ context.Context, dir string) ([]listing.Mutant, []string, error) {
		if dir != root {
			t.Errorf("mutate %s, want %s", dir, root)
		}

		return []listing.Mutant{{Outcome: listing.Caught}}, nil, nil
	}
	var out, errOut strings.Builder

	err := cli.New(mutate, "abc123", "linux", &out, &errOut).Run(t.Context(), pkg, nil)

	require.NoError(t, err)
	require.Equal(t, "Mutants tried: 1. A test caught every one.\n", out.String(), "expected the list to be printed")
}

func TestCommand_Run_says_beside_the_list_whose_tests_did_not_run(t *testing.T) {
	_, pkg := module(t)
	mutate := func(context.Context, string) ([]listing.Mutant, []string, error) {
		return []listing.Mutant{{Outcome: listing.Caught}}, []string{"m/other", "other packages"}, nil
	}
	var out, errOut strings.Builder

	err := cli.New(mutate, "abc123", "linux", &out, &errOut).Run(t.Context(), pkg, nil)

	require.NoError(t, err)
	require.Equal(t, "Mutants tried: 1. A test caught every one.\n", out.String(), "expected the list to be printed")
	require.Equal(t,
		"bs-mutate: the tests of m/other did not run, so a listed line may be one they would catch.\n"+
			"bs-mutate: the tests of other packages did not run, so a listed line may be one they would catch.\n",
		errOut.String(), "expected to be told of each")
}

func TestCommand_Run_prints_nothing_when_the_mutants_cannot_be_run(t *testing.T) {
	_, pkg := module(t)
	errRun := errors.New("boom")
	mutate := func(context.Context, string) ([]listing.Mutant, []string, error) { return nil, nil, errRun }
	var out, errOut strings.Builder

	err := cli.New(mutate, "abc123", "linux", &out, &errOut).Run(t.Context(), pkg, nil)

	require.ErrorIs(t, err, errRun)
	require.Empty(t, out.String(), "expected no list and no closing line")
}

func TestCommand_Run_fails_outside_a_module(t *testing.T) {
	var out, errOut strings.Builder

	err := cli.New(unused(t), "abc123", "linux", &out, &errOut).Run(t.Context(), t.TempDir(), nil)

	require.Error(t, err)
	require.Empty(t, out.String(), "expected nothing printed")
}

func TestCommand_Run_answers_about_itself_without_running_anything(t *testing.T) {
	cases := []struct {
		name   string
		args   []string
		prints []string
	}{
		{name: "prints the commit for --version", args: []string{"--version"}, prints: []string{"bs-mutate abc123\n"}},
		{
			name: "says what is never mutated for --help",
			args: []string{"--help"},
			prints: []string{
				"usage: bs-mutate", "caught", "build tags", "generated", "cgo", "//line", "//gomagi:ignore",
			},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, pkg := module(t)
			var out, errOut strings.Builder

			err := cli.New(unused(t), "abc123", "linux", &out, &errOut).Run(t.Context(), pkg, c.args)

			require.NoError(t, err)
			assertHolds(t, out.String(), c.prints)
		})
	}
}

func TestCommand_Run_refuses_what_it_does_not_take_with_its_usage(t *testing.T) {
	cases := []struct {
		name string
		args []string
	}{
		{name: "refuses a flag it does not know", args: []string{"--nosuch"}},
		{name: "refuses an argument", args: []string{"./calc"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, pkg := module(t)
			var out, errOut strings.Builder

			err := cli.New(unused(t), "abc123", "linux", &out, &errOut).Run(t.Context(), pkg, c.args)

			require.ErrorIs(t, err, cli.ErrUsage)
			require.Empty(t, out.String(), "expected nothing on stdout")
			require.Contains(t, errOut.String(), "usage: bs-mutate", "expected the usage")
		})
	}
}

func TestCommand_Run_refuses_on_a_Mac_to_run_anything(t *testing.T) {
	_, pkg := module(t)
	var out, errOut strings.Builder

	err := cli.New(unused(t), "abc123", "darwin", &out, &errOut).Run(t.Context(), pkg, nil)

	require.ErrorContains(t, err,
		"cannot run on a Mac yet: mutated code can only be closed off on Linux. Build bs-fsc8 first.")
	require.Empty(t, out.String(), "expected nothing on stdout")
}

func assertHolds(t *testing.T, got string, parts []string) {
	t.Helper()
	for _, part := range parts {
		require.Contains(t, got, part, "expected it to be printed")
	}
}
