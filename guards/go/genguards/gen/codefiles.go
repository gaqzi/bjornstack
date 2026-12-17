package gen

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
)

// codeFile is one git-tracked file of a guard's bad/ or good/ tree.
type codeFile struct {
	path, text string
}

// trackedFiles reads the git-tracked files under sub in guardDir,
// sorted by path.
func trackedFiles(guardDir, sub string) ([]codeFile, error) {
	cmd := exec.Command("git", "ls-files", "-z", "--", sub)
	cmd.Dir = guardDir
	for _, kv := range os.Environ() {
		if !isGitLocation(kv) {
			cmd.Env = append(cmd.Env, kv)
		}
	}
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("listing the tracked files of %s/%s: %w: %s", guardDir, sub, err, strings.TrimSpace(stderr.String()))
	}
	var paths []string
	for _, p := range strings.Split(string(out), "\x00") {
		if p != "" {
			paths = append(paths, p)
		}
	}
	sort.Strings(paths)
	files := make([]codeFile, len(paths))
	for i, p := range paths {
		text, err := readText(filepath.Join(guardDir, p))
		if err != nil {
			return nil, err
		}
		files[i] = codeFile{path: p, text: text}
	}
	return files, nil
}

// isGitLocation reports whether an environment entry points git at a
// repository, which would make it ignore the guard's own directory.
func isGitLocation(kv string) bool {
	for _, name := range []string{"GIT_DIR=", "GIT_WORK_TREE=", "GIT_INDEX_FILE=", "GIT_PREFIX="} {
		if strings.HasPrefix(kv, name) {
			return true
		}
	}
	return false
}

// codeBody renders each file as a ### heading and a fenced block whose
// language tag is the file's extension.
func codeBody(files []codeFile) string {
	parts := make([]string, len(files))
	for i, f := range files {
		lang := strings.TrimPrefix(filepath.Ext(f.path), ".")
		parts[i] = "### " + f.path + "\n\n" + fenced(lang, withNewline(f.text))
	}
	return strings.Join(parts, "\n")
}
