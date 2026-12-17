package good

import "os"

// ReadName reads the name file in the working directory.
func ReadName() (string, error) {
	b, err := os.ReadFile("name.txt")
	return string(b), err
}

// EnterWorkDir is a CLI's -C flag. os.Chdir is forbidden in tests only,
// so production code may call it (scope check for a-no-os-chdir).
func EnterWorkDir(dir string) error {
	return os.Chdir(dir)
}
