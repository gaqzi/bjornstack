// Package pin moves the gomagi that bjornstack's flake builds to another
// version.
package pin

import (
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

const module = "github.com/nao1215/gomagi"

// noHash is a hash no modules have, so that nix says which theirs have. With
// the old one it would reuse what it built before.
const noHash = "sha256-AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA="

var (
	// ofGomagi finds the hash of the modules of gomagi's build in flake.nix.
	ofGomagi = regexp.MustCompile(`(src = \./bs/gotools;\s*vendorHash = ")[^"]*`)
	// theirs finds in nix's words the hash it got where it expected noHash.
	theirs = regexp.MustCompile(`specified:\s+` + regexp.QuoteMeta(noHash) + `\s+got:\s+(\S+)`)
)

// ErrUsage says that the arguments are not at most one version.
var ErrUsage = errors.New("usage")

// Run runs the program name in the folder dir and returns what it printed.
type Run func(ctx context.Context, dir, name string, args ...string) (stdout, stderr string, err error)

// Exec is the Run that runs the program, with go kept to the one on PATH.
func Exec(ctx context.Context, dir, name string, args ...string) (stdout, stderr string, err error) {
	var out, said strings.Builder
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Dir, cmd.Stdout, cmd.Stderr = dir, &out, &said
	cmd.Env = append(os.Environ(), "GOTOOLCHAIN=local")
	err = cmd.Run()

	return out.String(), said.String(), err
}

// Change is the version gomagi was at and the one it is at.
type Change struct {
	Old, New string
}

func (c Change) String() string {
	if c.Old == c.New {
		return "gomagi is already " + c.New
	}

	return "gomagi " + c.Old + " -> " + c.New
}

// Version returns the version that args ask for, "latest" with none. It fails
// with ErrUsage for anything but at most one.
func Version(args []string) (string, error) {
	switch {
	case len(args) == 0:
		return "latest", nil
	case len(args) > 1 || args[0] == "" || strings.HasPrefix(args[0], "-"):
		return "", ErrUsage
	}

	return args[0], nil
}

// Update moves gomagi in the repository in root, which is absolute, to
// version: its go.mod and go.sum in bs/gotools and the hash of its modules in
// flake.nix, and builds the flake. When it fails, saying at which step, and
// when gomagi is at version already, the three files are as they were.
func Update(ctx context.Context, run Run, root, version string) (change Change, err error) {
	u := update{run: run, root: root, gotools: filepath.Join(root, "bs", "gotools")}
	restore, err := snapshot(
		filepath.Join(u.gotools, "go.mod"), filepath.Join(u.gotools, "go.sum"), filepath.Join(root, "flake.nix"))
	if err != nil {
		return Change{}, err
	}
	defer func() {
		if err != nil || change.Old == change.New {
			err = errors.Join(err, restore())
		}
	}()

	if change.Old, err = u.version(ctx); err != nil {
		return change, err
	}
	if _, err = u.step(ctx, "get gomagi@"+version, u.gotools, "go", "get", module+"@"+version); err != nil {
		return change, err
	}
	if _, err = u.step(ctx, "tidy bs/gotools", u.gotools, "go", "mod", "tidy"); err != nil {
		return change, err
	}
	if change.New, err = u.version(ctx); err != nil || change.Old == change.New {
		return change, err
	}

	return change, u.hash(ctx, change.New)
}

type update struct {
	run           Run
	root, gotools string
}

// step runs a program, and fails saying what was being done and what the
// program said.
func (u update) step(ctx context.Context, doing, dir, name string, args ...string) (string, error) {
	stdout, stderr, err := u.run(ctx, dir, name, args...)
	if err != nil {
		return "", failed(doing, err, stderr)
	}

	return stdout, nil
}

func failed(doing string, err error, stderr string) error {
	return fmt.Errorf("%s:\n%s\n%w", doing, strings.TrimSuffix(stderr, "\n"), err)
}

// version returns the version of gomagi that go.mod requires.
func (u update) version(ctx context.Context) (string, error) {
	const doing = "read gomagi's version"
	out, err := u.step(ctx, doing, u.gotools, "go", "mod", "edit", "-json")
	if err != nil {
		return "", err
	}
	var mod struct {
		Require []struct {
			Path    string `json:"Path"`
			Version string `json:"Version"`
		} `json:"Require"`
	}
	if err := json.Unmarshal([]byte(out), &mod); err != nil {
		return "", fmt.Errorf("%s: %w", doing, err)
	}
	for _, r := range mod.Require {
		if r.Path == module {
			return r.Version, nil
		}
	}

	return "", fmt.Errorf("%s: go.mod does not require %s", doing, module)
}

// hash sets the hash of gomagi's modules in flake.nix, as nix reads it from
// them, and builds the flake with it.
func (u update) hash(ctx context.Context, version string) error {
	if err := u.setHash(noHash); err != nil {
		return err
	}
	build := []string{"build", "--no-link", ".#default"}
	_, stderr, err := u.run(ctx, u.root, "nix", build...)
	got := theirs.FindStringSubmatch(stderr)
	if got == nil {
		return failed("find gomagi's new vendorHash", err, stderr)
	}
	if err := u.setHash(got[1]); err != nil {
		return err
	}
	_, err = u.step(ctx, "build with gomagi "+version, u.root, "nix", build...)

	return err
}

func (u update) setHash(hash string) error {
	const doing = "set gomagi's vendorHash"
	name := filepath.Join(u.root, "flake.nix")
	flake, err := os.ReadFile(name)
	if err != nil {
		return fmt.Errorf("%s: %w", doing, err)
	}
	if !ofGomagi.Match(flake) {
		return fmt.Errorf("%s: flake.nix has none after src = ./bs/gotools;", doing)
	}
	if err := os.WriteFile(name, ofGomagi.ReplaceAll(flake, []byte("${1}"+hash)), 0o600); err != nil {
		return fmt.Errorf("%s: %w", doing, err)
	}

	return nil
}

// snapshot returns a function that writes the files as they are now.
func snapshot(names ...string) (restore func() error, err error) {
	contents := make([][]byte, len(names))
	for i, name := range names {
		if contents[i], err = os.ReadFile(name); err != nil {
			return nil, fmt.Errorf("read the files to change: %w", err)
		}
	}

	return func() error {
		var errs []error
		for i, name := range names {
			if err := os.WriteFile(name, contents[i], 0o600); err != nil {
				errs = append(errs, fmt.Errorf("put %s back: %w", name, err))
			}
		}

		return errors.Join(errs...)
	}, nil
}
