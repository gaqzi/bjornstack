package cli_test

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/bs/internal/cli"
	"github.com/gaqzi/bjornstack/bs/internal/gomagi"
	"github.com/gaqzi/bjornstack/bs/internal/listing"
	"github.com/gaqzi/bjornstack/bs/internal/testsetup"
)

var errUnexpectedCall = errors.New("unexpected call")

// unused is a gomagi run a test expects no call of.
func unused(t *testing.T) cli.Mutate {
	t.Helper()

	return func(context.Context, gomagi.Target) ([]listing.Mutant, []string, error) {
		t.Errorf("unexpected mutate call")

		return nil, nil, errUnexpectedCall
	}
}

// module makes a committed module with a folder pkg, and returns both.
func module(t *testing.T) (root, pkg string) {
	t.Helper()
	repo := moduleRepo(t)

	return repo.Path("."), repo.Path("pkg")
}

// moduleRepo is the repository of such a module.
func moduleRepo(t *testing.T) *testsetup.Repo {
	t.Helper()
	repo := testsetup.NewRepo(t)
	repo.Write("go.mod", "")
	repo.Write("pkg/file", "")
	repo.Commit()

	return repo
}

// headOf returns the hash of HEAD.
func headOf(repo *testsetup.Repo) string {
	return strings.TrimSpace(repo.Git("rev-parse", "HEAD"))
}

func TestCommand_Run_compares_with_the_commit_given_to_since(t *testing.T) {
	repo := moduleRepo(t)
	first := headOf(repo)
	repo.Git("commit", "--quiet", "--allow-empty", "--message", "again")
	root, pkg := repo.Path("."), repo.Path("pkg")
	mutate := func(_ context.Context, target gomagi.Target) ([]listing.Mutant, []string, error) {
		want := gomagi.Target{Root: root, Dir: pkg, Since: first, Packages: []string{"."}}
		if !reflect.DeepEqual(want, target) {
			t.Errorf("mutate %+v, want %+v", target, want)
		}

		return nil, nil, nil
	}
	var out, errOut strings.Builder

	err := cli.New(mutate, "abc123", "linux", &out, &errOut).
		Run(t.Context(), pkg, []string{"--since", "HEAD~1", "."})

	require.NoError(t, err)
}

func TestCommand_Run_fails_for_a_ref_that_is_not_there(t *testing.T) {
	_, pkg := module(t)
	var out, errOut strings.Builder

	err := cli.New(unused(t), "abc123", "linux", &out, &errOut).
		Run(t.Context(), pkg, []string{"--since=nosuchref"})

	require.ErrorContains(t, err, "no commit named nosuchref", "expected to be told of the ref")
	require.Empty(t, out.String(), "expected nothing on stdout")
}

func TestCommand_Run_lists_the_mutants_of_the_module_that_holds_the_folder(t *testing.T) {
	repo := moduleRepo(t)
	root, pkg, head := repo.Path("."), repo.Path("pkg"), headOf(repo)
	mutate := func(_ context.Context, target gomagi.Target) ([]listing.Mutant, []string, error) {
		if want := (gomagi.Target{Root: root, Dir: pkg, Since: head}); !reflect.DeepEqual(want, target) {
			t.Errorf("mutate %+v, want %+v", target, want)
		}

		return []listing.Mutant{{Outcome: listing.Caught}}, nil, nil
	}
	var out, errOut strings.Builder

	err := cli.New(mutate, "abc123", "linux", &out, &errOut).Run(t.Context(), pkg, nil)

	require.NoError(t, err)
	require.Equal(t, "Mutants tried: 1. A test caught every one.\n", out.String(), "expected the list to be printed")
}

func TestCommand_Run_checks_the_packages_it_is_given(t *testing.T) {
	repo := moduleRepo(t)
	root, pkg, head := repo.Path("."), repo.Path("pkg"), headOf(repo)
	mutate := func(_ context.Context, target gomagi.Target) ([]listing.Mutant, []string, error) {
		want := gomagi.Target{Root: root, Dir: pkg, Since: head, Packages: []string{".", "../other/..."}}
		if !reflect.DeepEqual(want, target) {
			t.Errorf("mutate %+v, want %+v", target, want)
		}

		return nil, nil, nil
	}
	var out, errOut strings.Builder

	err := cli.New(mutate, "abc123", "linux", &out, &errOut).Run(t.Context(), pkg, []string{".", "../other/..."})

	require.NoError(t, err)
	require.Equal(t, "No changed line of Go to mutate.\n", out.String(), "expected the packages to be checked")
}

func TestCommand_Run_says_beside_the_list_whose_tests_did_not_run(t *testing.T) {
	_, pkg := module(t)
	mutate := func(context.Context, gomagi.Target) ([]listing.Mutant, []string, error) {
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
	mutate := func(context.Context, gomagi.Target) ([]listing.Mutant, []string, error) { return nil, nil, errRun }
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
		{name: "reads a flag after a package", args: []string{"./calc", "--version"}, prints: []string{"abc123"}},
		{name: "helps for -h after a package", args: []string{"./calc", "-h"}, prints: []string{"usage: bs-mutate"}},
		{
			name: "says what is never mutated for --help",
			args: []string{"--help"},
			prints: []string{
				"usage: bs-mutate", "caught", "build tags", "generated", "cgo", "//line", "//gomagi:ignore",
			},
		},
		{
			name: "says both forms and how they differ for --help",
			args: []string{"--help"},
			prints: []string{
				"[<package>...]", "test takes it", "only their tests", "tests of other packages", "with no package",
				"[--since <ref>]", "committed or not",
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
		{name: "refuses one after a package", args: []string{"./calc", "--nosuch"}},
		{name: "refuses one after --help", args: []string{"--help", "--nosuch"}},
		{name: "refuses one after --", args: []string{"--", "--nosuch"}},
		{name: "refuses a lone dash", args: []string{"./calc", "-"}},
		{name: "refuses --since with no ref", args: []string{"--since"}},
		{name: "refuses an empty ref", args: []string{"--since="}},
		{name: "refuses a flag where the ref is to be", args: []string{"--since", "--version"}},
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
