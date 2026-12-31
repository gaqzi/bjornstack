package sandbox

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// pathFolders returns the folders of list, separated as PATH is, that a
// command may see, each absolute and without symbolic links. A folder is left
// out when it does not exist, or is /, home or a folder above it, /run or a
// folder under /run, or is or is above one of own, the paths the sandbox makes
// itself, which it would hide.
func pathFolders(list, home string, own []string) []string {
	var folders []string
	for _, folder := range filepath.SplitList(list) {
		resolved, err := resolve(folder)
		if err != nil || within(home, resolved) || within(resolved, "/run") {
			continue
		}
		if slices.ContainsFunc(own, func(path string) bool { return within(path, resolved) }) {
			continue
		}
		folders = append(folders, resolved)
	}

	return folders
}

// outside returns temp, the folder for temporary files, or /tmp when temp lies
// in one of folders, which are absolute and without symbolic links.
func outside(temp string, folders []string) string {
	resolved, err := resolve(temp)
	if err == nil && slices.ContainsFunc(folders, func(folder string) bool { return within(resolved, folder) }) {
		return "/tmp"
	}

	return temp
}

// resolve returns path absolute and without symbolic links.
func resolve(path string) (string, error) {
	absolute, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}

	return filepath.EvalSymlinks(absolute)
}

// within says whether path is folder or lies under it. Both are absolute and
// clean.
func within(path, folder string) bool {
	under := strings.TrimSuffix(folder, string(os.PathSeparator)) + string(os.PathSeparator)

	return path == folder || strings.HasPrefix(path, under)
}

// mounts returns bwrap's arguments for what a command sees of the machine
// without being able to write it, each folder when it exists.
func mounts(folders []string) []string {
	var args []string
	for _, folder := range folders {
		args = append(args, "--ro-bind-try", folder, folder)
	}

	return args
}
