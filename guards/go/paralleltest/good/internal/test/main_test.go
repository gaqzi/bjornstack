// Black-box tests for the greet command. TestMain builds the binary
// once (go.md bb-infra); each test runs it as a user would.

package test_test

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

var binary string

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "greet")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	binary = filepath.Join(dir, "greet")
	if out, err := exec.Command("go", "build", "-o", binary, "../../cmd/greet").CombinedOutput(); err != nil {
		fmt.Fprintln(os.Stderr, string(out))
		os.Exit(1)
	}
	code := m.Run()
	if err := os.RemoveAll(dir); err != nil {
		fmt.Fprintln(os.Stderr, err)
	}
	os.Exit(code)
}

func greet(t *testing.T, names ...string) string {
	t.Helper()
	out, err := exec.CommandContext(t.Context(), binary, names...).Output()
	if err != nil {
		t.Fatalf("expected greet to succeed: %v", err)
	}
	return string(out)
}
