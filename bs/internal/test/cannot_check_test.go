// What bs-mutate says for each thing that is missing, and in which order, is
// tested in internal/module, and what gomagi says when it fails or leaves
// tests out in internal/gomagi. Here is only that the built command says it.

package test_test

import (
	"os/exec"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/bs/internal/testsetup"
)

// failing runs a bs-mutate that is to fail, and returns what it printed on
// stderr.
func failing(t *testing.T, cmd *exec.Cmd) string {
	t.Helper()
	var stderr strings.Builder
	cmd.Stderr = &stderr

	out, err := cmd.Output()

	require.Error(t, err, "expected bs-mutate to fail")
	require.Equal(t, 1, cmd.ProcessState.ExitCode(), "expected bs-mutate to exit 1, stderr: %s", stderr.String())
	require.Empty(t, string(out), "expected nothing on stdout")

	return stderr.String()
}

func TestCannotCheck_a_folder_in_no_module_names_the_modules_below(t *testing.T) {
	t.Parallel()
	repo := newScope(t)
	repo.Git("rm", "--quiet", "-r", "svc")
	repo.Write("guards/go/go.mod", "module example.com/guards\n\ngo 1.27\n")
	repo.Write("tools/drift/go.mod", "module example.com/drift\n\ngo 1.27\n")
	repo.Commit()

	said := failing(t, bsCommand(t, repo.Path(".")))

	require.Equal(t, "bs-mutate: no Go module holds this folder. Modules below it: guards/go, tools/drift\n", said,
		"expected to be told where the modules are")
}

func TestCannotCheck_a_ref_that_is_not_there_is_named(t *testing.T) {
	t.Parallel()
	repo := newScope(t)
	cmd := bsCommand(t, repo.Path("svc"))
	cmd.Args = append(cmd.Args, "--since", "nosuchref")

	said := failing(t, cmd)

	require.Equal(t, "bs-mutate: no commit named nosuchref\n", said, "expected to be told of the ref")
}

func TestCannotCheck_a_test_that_fails_before_any_mutant_is_named(t *testing.T) {
	t.Parallel()
	repo := newScope(t)
	repo.Write("svc/calc/calc.go", strings.Replace(testsetup.Calc, `"pass"`, `"passed"`, 1))

	said := failing(t, bsCommand(t, repo.Path("svc")))

	require.True(t, strings.HasPrefix(said, "bs-mutate: gomagi could not run:\n"),
		"expected gomagi's words on lines of their own, got: %s", said)
	require.Contains(t, said, "TestGrade", "expected the failing test to be named")
}
