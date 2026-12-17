package a

import (
	"os"
	"sync"
	"testing"
)

func tempFile(t *testing.T) *os.File {
	t.Helper()
	f, err := os.CreateTemp(t.TempDir(), "x")
	if err != nil {
		t.Fatalf("setup: create temp file: %v", err)
	}
	defer f.Close() // want `defer in test helper tempFile runs when the helper returns.*t.Cleanup`
	return f
}

func tempFileTB(tb testing.TB) *os.File {
	tb.Helper()
	f, _ := os.CreateTemp(tb.TempDir(), "x")
	if f != nil {
		defer os.Remove(f.Name()) // want `register teardown with tb.Cleanup`
	}
	return f
}

func cleanedUp(t *testing.T) *os.File {
	t.Helper()
	f, _ := os.CreateTemp(t.TempDir(), "x")
	t.Cleanup(func() {
		defer os.Remove(f.Name())
		f.Close()
	})
	return f
}

var mu sync.Mutex

func locked(t *testing.T) {
	t.Helper()
	mu.Lock()
	defer mu.Unlock()
}

func noHelperCall(t *testing.T) {
	f, _ := os.CreateTemp(t.TempDir(), "x")
	defer f.Close()
}

func TestFile_Write(t *testing.T) {
	t.Helper()
	f := tempFile(t)
	defer f.Close()
}
