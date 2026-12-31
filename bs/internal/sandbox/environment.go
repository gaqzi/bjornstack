package sandbox

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// innerHome is the home folder of a command, in its /tmp.
const innerHome = "/tmp/home"

// environment returns bwrap's arguments for the variables of a command,
// which starts with none: those every command gets and the ones pass names,
// when set, and then set, each NAME=value.
func environment(pass, set []string) []string {
	args := []string{
		"--clearenv",
		"--setenv", "HOME", innerHome,
		"--setenv", "USER", "bs-mutate",
		"--setenv", "TMPDIR", "/tmp",
	}
	// Their values name files of the machine, which may be seen only
	// under the names without symbolic links.
	linked := []string{"NIX_LD", "NIX_LD_LIBRARY_PATH"}
	for _, name := range slices.Concat([]string{"FLAKE_DEV_SHELL", "IN_NIX_SHELL"}, linked, pass) {
		value, ok := os.LookupEnv(name)
		if !ok {
			continue
		}
		if slices.Contains(linked, name) {
			value = resolveList(value)
		}
		args = append(args, "--setenv", name, value)
	}
	for _, entry := range set {
		name, value, _ := strings.Cut(entry, "=")
		args = append(args, "--setenv", name, value)
	}

	return args
}

// resolveList resolves the symbolic links of each path in a list separated
// as PATH is. A path that cannot be resolved stays as it is.
func resolveList(list string) string {
	paths := filepath.SplitList(list)
	for i, path := range paths {
		if resolved, err := filepath.EvalSymlinks(path); err == nil {
			paths[i] = resolved
		}
	}

	return strings.Join(paths, string(os.PathListSeparator))
}
