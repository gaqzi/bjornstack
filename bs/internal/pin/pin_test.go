package pin_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/bs/internal/pin"
)

const (
	newHash = "sha256-bmV3bmV3bmV3bmV3bmV3bmV3bmV3bmV3bmV3bmV3bmU="
	flake   = `{
  gomagi = buildGoModule {
    name = "gomagi";
    src = ./bs/gotools;
    vendorHash = "sha256-old";
  };
  bs-mutate = buildGoModule {
    vendorHash = "sha256-bs";
  };
}
`
)

var errTool = errors.New("exit status 1")

// repo makes a folder with the three files of bjornstack that pin gomagi at
// v0.11.1, and returns it.
func repo(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(root, "bs", "gotools"), 0o750), "setup: make bs/gotools")
	write(t, root, "bs/gotools/go.mod", "gomagi v0.11.1")
	write(t, root, "bs/gotools/go.sum", "sum of v0.11.1")
	write(t, root, "flake.nix", flake)

	return root
}

func write(t *testing.T, root, name, content string) {
	t.Helper()
	require.NoError(t, os.WriteFile(filepath.Join(root, name), []byte(content), 0o600), "setup: write %s", name)
}

func read(t *testing.T, root, name string) string {
	t.Helper()
	content, err := os.ReadFile(filepath.Join(root, name))
	require.NoError(t, err, "read %s", name)

	return string(content)
}

// files returns the three files of root.
func files(t *testing.T, root string) []string {
	t.Helper()

	return []string{read(t, root, "bs/gotools/go.mod"), read(t, root, "bs/gotools/go.sum"), read(t, root, "flake.nix")}
}

// tools stands in for go and nix over the files of root. Its go.mod holds
// "gomagi <version>".
type tools struct {
	t    *testing.T
	root string
	// latest is the version a get of latest ends up with.
	latest string
	// fails is the command, such as "go get", that does not work.
	fails string
	// ran lists the commands, each after the folder below root it ran in.
	ran []string
}

func (s *tools) run(_ context.Context, dir, name string, args ...string) (stdout, stderr string, err error) {
	s.t.Helper()
	below, err := filepath.Rel(s.root, dir)
	if err != nil {
		s.t.Errorf("run in %s, expected a folder of the repository: %v", dir, err)
	}
	command := name + " " + strings.Join(args, " ")
	s.ran = append(s.ran, below+": "+command)
	if s.fails != "" && strings.HasPrefix(command, s.fails) {
		return "", "it broke\n", errTool
	}

	switch {
	case command == "go mod edit -json":
		_, version, _ := strings.Cut(read(s.t, s.root, "bs/gotools/go.mod"), " ")

		return fmt.Sprintf(`{"Require":[{"Path":"golang.org/x/mod","Version":"v0.43.0"},`+
			`{"Path":"github.com/nao1215/gomagi","Version":%q}]}`, version), "", nil
	case strings.HasPrefix(command, "go get github.com/nao1215/gomagi@"):
		version := strings.TrimPrefix(command, "go get github.com/nao1215/gomagi@")
		if version == "latest" {
			version = s.latest
		}
		write(s.t, s.root, "bs/gotools/go.mod", "gomagi "+version)
		write(s.t, s.root, "bs/gotools/go.sum", "sum got")

		return "", "", nil
	case command == "go mod tidy":
		return "", "", nil
	case command == "nix build --no-link .#default":
		return s.build()
	}
	s.t.Errorf("unexpected command %s", command)

	return "", "", errTool
}

// build fails as nix does when the hash of gomagi's modules is not theirs.
func (s *tools) build() (stdout, stderr string, err error) {
	s.t.Helper()
	specified := regexp.MustCompile(`vendorHash = "([^"]*)"`).FindStringSubmatch(read(s.t, s.root, "flake.nix"))[1]
	if specified == newHash {
		return "", "", nil
	}

	return "", "error: hash mismatch in fixed-output derivation '/nix/store/x-gomagi-go-modules.drv':\n" +
		"         specified: " + specified + "\n            got:    " + newHash + "\n", errTool
}

func TestUpdate_moves_gomagi_and_its_hash_to_the_version(t *testing.T) {
	cases := []struct {
		name, version, want string
	}{
		{name: "the one given", version: "v0.12.0", want: "v0.12.0"},
		{name: "the latest", version: "latest", want: "v0.13.0"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			root := repo(t)
			stub := &tools{t: t, root: root, latest: "v0.13.0"}

			change, err := pin.Update(t.Context(), stub.run, root, c.version)

			require.NoError(t, err)
			require.Equal(t, "gomagi v0.11.1 -> "+c.want, change.String(), "expected to be told of the move")
			require.Equal(t, []string{
				"gomagi " + c.want, "sum got", strings.Replace(flake, "sha256-old", newHash, 1),
			}, files(t, root), "expected go.mod, go.sum and gomagi's hash alone to move")
			require.Equal(t, []string{
				"bs/gotools: go mod edit -json",
				"bs/gotools: go get github.com/nao1215/gomagi@" + c.version,
				"bs/gotools: go mod tidy",
				"bs/gotools: go mod edit -json",
				".: nix build --no-link .#default",
				".: nix build --no-link .#default",
			}, stub.ran, "expected the hash to be found and then built with")
		})
	}
}

func TestUpdate_takes_the_hash_nix_got_for_gomagi_and_not_for_another(t *testing.T) {
	root := repo(t)
	stub := &tools{t: t, root: root}
	// The bs module's hash is stale too, and nix says so first.
	run := func(ctx context.Context, dir, name string, args ...string) (string, string, error) {
		stdout, stderr, err := stub.run(ctx, dir, name, args...)
		if name == "nix" && err != nil {
			stderr = "error: hash mismatch in fixed-output derivation '/nix/store/x-bs-mutate-go-modules.drv':\n" +
				"         specified: sha256-bs\n            got:    sha256-other\n" + stderr
		}

		return stdout, stderr, err
	}

	_, err := pin.Update(t.Context(), run, root, "v0.12.0")

	require.NoError(t, err)
	require.Equal(t, strings.Replace(flake, "sha256-old", newHash, 1), read(t, root, "flake.nix"),
		"expected the hash of gomagi's modules")
}

func TestUpdate_changes_nothing_when_gomagi_is_there_already(t *testing.T) {
	root := repo(t)
	before := files(t, root)
	stub := &tools{t: t, root: root}

	change, err := pin.Update(t.Context(), stub.run, root, "v0.11.1")

	require.NoError(t, err)
	require.Equal(t, "gomagi is already v0.11.1", change.String(), "expected to be told it is there")
	require.Equal(t, before, files(t, root), "expected no file to change")
	require.False(t, slices.Contains(stub.ran, ".: nix build --no-link .#default"), "expected no build")
}

func TestUpdate_says_which_step_failed_and_leaves_the_files(t *testing.T) {
	cases := []struct {
		name, fails, says string
	}{
		{name: "reading the version", fails: "go mod edit", says: "read gomagi's version:\nit broke\nexit status 1"},
		{name: "getting it", fails: "go get", says: "get gomagi@v0.12.0:\nit broke\nexit status 1"},
		{name: "tidying", fails: "go mod tidy", says: "tidy bs/gotools:\nit broke\nexit status 1"},
		{name: "building", fails: "nix build", says: "find gomagi's new vendorHash:\nit broke\nexit status 1"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			root := repo(t)
			before := files(t, root)
			stub := &tools{t: t, root: root, fails: c.fails}

			_, err := pin.Update(t.Context(), stub.run, root, "v0.12.0")

			require.ErrorContains(t, err, c.says, "expected to be told the step and why")
			require.Equal(t, before, files(t, root), "expected the files as they were")
		})
	}
}

func TestUpdate_leaves_the_files_when_the_new_version_does_not_build(t *testing.T) {
	root := repo(t)
	before := files(t, root)
	stub := &tools{t: t, root: root}
	run := func(ctx context.Context, dir, name string, args ...string) (string, string, error) {
		if name == "nix" && strings.Contains(read(t, root, "flake.nix"), newHash) {
			return "", "vet failed\n", errTool
		}

		return stub.run(ctx, dir, name, args...)
	}

	_, err := pin.Update(t.Context(), run, root, "v0.12.0")

	require.ErrorContains(t, err, "build with gomagi v0.12.0:\nvet failed\nexit status 1")
	require.Equal(t, before, files(t, root), "expected the files as they were")
}

func TestUpdate_fails_when_flake_nix_has_no_hash_of_gomagi(t *testing.T) {
	root := repo(t)
	write(t, root, "flake.nix", "{ bs-mutate = buildGoModule { vendorHash = \"sha256-bs\"; }; }\n")
	before := files(t, root)
	stub := &tools{t: t, root: root}

	_, err := pin.Update(t.Context(), stub.run, root, "v0.12.0")

	require.ErrorContains(t, err, "set gomagi's vendorHash: flake.nix has none after src = ./bs/gotools;")
	require.Equal(t, before, files(t, root), "expected the files as they were")
}

func TestVersion_is_the_one_argument_or_latest(t *testing.T) {
	cases := []struct {
		name string
		args []string
		want string
	}{
		{name: "the argument", args: []string{"v0.12.0"}, want: "v0.12.0"},
		{name: "latest with none", args: nil, want: "latest"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			version, err := pin.Version(c.args)

			require.NoError(t, err)
			require.Equal(t, c.want, version, "expected the version to move to")
		})
	}
}

func TestVersion_refuses_what_is_not_one_version(t *testing.T) {
	cases := []struct {
		name string
		args []string
	}{
		{name: "two", args: []string{"v0.12.0", "v0.13.0"}},
		{name: "a flag", args: []string{"--help"}},
		{name: "an empty one", args: []string{""}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := pin.Version(c.args)

			require.ErrorIs(t, err, pin.ErrUsage)
		})
	}
}
