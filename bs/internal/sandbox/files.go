package sandbox

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
)

// madeUp is a file of a command that the machine does not give it.
type madeUp struct {
	// flag is how bwrap makes the file: --file for a copy, --ro-bind-data
	// for one that cannot be written.
	flag, path, content string
}

// madeUpFiles are the files every command gets: who it is, for a test that
// asks, where localhost is, and a git configuration, as some tests commit.
func madeUpFiles(uid, gid int) []madeUp {
	return []madeUp{
		{flag: "--file", path: innerHome + "/.gitconfig",
			content: "[user]\n\tname = bs-mutate\n\temail = bs-mutate@localhost\n"},
		{flag: "--ro-bind-data", path: "/etc/hosts", content: "127.0.0.1 localhost\n::1 localhost\n"},
		{flag: "--ro-bind-data", path: "/etc/passwd",
			content: fmt.Sprintf("bs-mutate:x:%d:%d::%s:/bin/sh\n", uid, gid, innerHome)},
		{flag: "--ro-bind-data", path: "/etc/group", content: fmt.Sprintf("bs-mutate:x:%d:\n", gid)},
	}
}

// openFiles writes the content of each file in dir and opens it, and returns
// bwrap's arguments that make them from those descriptors when the open files
// are its ExtraFiles. The caller closes them, also after a failure.
func openFiles(dir string, files []madeUp) (args []string, open []*os.File, err error) {
	for _, file := range files {
		name := filepath.Join(dir, filepath.Base(file.path))
		if err := os.WriteFile(name, []byte(file.content), 0o600); err != nil {
			return nil, open, fmt.Errorf("write the content of %s: %w", file.path, err)
		}
		content, err := os.Open(name)
		if err != nil {
			return nil, open, fmt.Errorf("open the content of %s: %w", file.path, err)
		}
		// The first of ExtraFiles is descriptor 3.
		args = append(args, file.flag, strconv.Itoa(3+len(open)), file.path)
		open = append(open, content)
	}

	return args, open, nil
}
