package gomagi_test

import (
	"context"
	"errors"
	"io"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/bs/internal/gomagi"
	"github.com/gaqzi/bjornstack/bs/internal/listing"
	"github.com/gaqzi/bjornstack/bs/internal/sandbox"
)

// reporting stands in for a run of gomagi that writes report and says stderr.
func reporting(t *testing.T, report, stderr string) gomagi.Run {
	t.Helper()

	return func(_ context.Context, cmd sandbox.Command) ([]byte, error) {
		if _, err := io.WriteString(cmd.Stderr, stderr); err != nil {
			t.Errorf("write stderr: %v", err)
		}

		return []byte(report), nil
	}
}

func TestMutate_returns_the_mutants_of_the_report_and_whose_tests_did_not_run(t *testing.T) {
	t.Setenv("GOMODCACHE", t.TempDir())
	root := t.TempDir()
	run := reporting(t, `{"files": {"a.go": {"source": "x := 1\n", "mutants": [
		{"mutatorName": "CHANGE_NUMBERS", "replacement": "2", "location": {"start": {"line": 1, "column": 6}},
			"status": "Survived"}
	]}}}`, "the survivors did not run with the tests of m/other: exit status 1\n")

	mutants, notRun, err := gomagi.Mutate(t.Context(), run, "/pinned/gomagi", gomagi.Target{Root: root, Dir: root})

	require.NoError(t, err)
	require.Equal(t, []listing.Mutant{{
		File: "a.go", Line: 1, Column: 6, Code: "x := 1", Kind: "change-numbers", Replacement: "2",
		Outcome: listing.NotCaught,
	}}, mutants, "expected the report's mutants")
	require.Equal(t, []string{"m/other"}, notRun, "expected the package left out")
}

func TestMutate_fails_when_the_report_cannot_be_read(t *testing.T) {
	t.Setenv("GOMODCACHE", t.TempDir())
	root := t.TempDir()

	mutants, _, err := gomagi.Mutate(t.Context(), reporting(t, "", ""), "/pinned/gomagi",
		gomagi.Target{Root: root, Dir: root})

	require.ErrorContains(t, err, "read gomagi's report")
	require.Nil(t, mutants, "expected no mutants")
}

func TestMutate_fails_when_gomagi_does_not_run(t *testing.T) {
	t.Setenv("GOMODCACHE", t.TempDir())
	root := t.TempDir()
	errRun := errors.New("boom")
	run := func(context.Context, sandbox.Command) ([]byte, error) { return nil, errRun }

	_, _, err := gomagi.Mutate(t.Context(), run, "/pinned/gomagi", gomagi.Target{Root: root, Dir: root})

	require.ErrorIs(t, err, errRun)
}
