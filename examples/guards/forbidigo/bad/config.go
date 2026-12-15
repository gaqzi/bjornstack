package bad

import "os"

// ReadName reads the name file in the working directory.
func ReadName() (string, error) {
	b, err := os.ReadFile("name.txt")
	return string(b), err
}
