package feedback

import (
	"os"
	"path/filepath"
	"testing"
)

// A field and a parameter that a call feeds back to each other.
type env struct {
	t    *testing.T
	path string
}

func start(t *testing.T, path string) *env {
	_ = os.WriteFile(path, nil, 0o600)
	_ = os.MkdirAll(filepath.Dir(path), 0o700)
	return &env{t: t, path: path}
}

func (e *env) restart() *env {
	_ = os.WriteFile(e.path, nil, 0o600)
	return start(e.t, e.path)
}

func TestRestart(t *testing.T) {
	start(t, filepath.Join(t.TempDir(), "db")).restart()
}

type unscopedEnv struct{ path string }

func open(path string) *unscopedEnv {
	_ = os.WriteFile(path, nil, 0o600) // want `os.WriteFile in a test writes`
	return &unscopedEnv{path: path}
}

func (e *unscopedEnv) reopen() *unscopedEnv {
	_ = os.WriteFile(e.path, nil, 0o600) // want `os.WriteFile in a test writes`
	return open(e.path)
}

func TestReopenWithOneUnscopedSource(t *testing.T) {
	open(filepath.Join(t.TempDir(), "db")).reopen()
	open("testdata/db")
}

func again(path string, n int) {
	_ = os.WriteFile(path, nil, 0o600)
	if n > 0 {
		again(path, n-1)
	}
}

func ping(path string, n int) {
	_ = os.WriteFile(path, nil, 0o600)
	if n > 0 {
		pong(path, n-1)
	}
}

func pong(path string, n int) {
	_ = os.WriteFile(path, nil, 0o600)
	ping(path, n)
}

func deeper(path string, n int) {
	_ = os.MkdirAll(filepath.Dir(path), 0o700)
	if n > 0 {
		deeper(filepath.Join(path, "a"), n-1)
	}
}

func TestParameterFedBack(t *testing.T) {
	again(filepath.Join(t.TempDir(), "a"), 2)
	ping(filepath.Join(t.TempDir(), "a"), 2)
	deeper(filepath.Join(t.TempDir(), "a"), 2)
}

// Feeding back a parent climbs further on every round.
func higher(path string, n int) {
	_ = os.MkdirAll(path, 0o700) // want `os.MkdirAll in a test writes`
	if n > 0 {
		higher(filepath.Dir(path), n-1)
	}
}

func dotDot(path string, n int) {
	_ = os.MkdirAll(path, 0o700) // want `os.MkdirAll in a test writes`
	if n > 0 {
		dotDot(filepath.Join(path, ".."), n-1)
	}
}

func shallow(path string, n int) {
	_ = os.MkdirAll(filepath.Dir(path), 0o700) // want `os.MkdirAll in a test writes`
	if n > 0 {
		shallow(path, n-1)
	}
}

func TestParameterFedBackClimbing(t *testing.T) {
	higher(filepath.Join(t.TempDir(), "a"), 3)
	dotDot(filepath.Join(t.TempDir(), "a"), 3)
	shallow(t.TempDir(), 1)
}

func TestVariableAndFieldFedBack(t *testing.T) {
	e := &env{t: t}
	e.path = filepath.Join(t.TempDir(), "a")
	e.path = e.path
	path := t.TempDir()
	path = path

	_ = os.MkdirAll(e.path, 0o700)
	_ = os.MkdirAll(path, 0o700)
}

// A value with no source but itself.
func alone(path string) {
	_ = os.WriteFile(path, nil, 0o600) // want `os.WriteFile in a test writes`
	alone(path)
}

type lone struct{ path string }

func copyLone(l lone) lone {
	_ = os.WriteFile(l.path, nil, 0o600) // want `os.WriteFile in a test writes`
	return lone{path: l.path}
}

func TestOnlyItself(t *testing.T) {
	var path string
	path = path

	_ = os.WriteFile(path, nil, 0o600) // want `os.WriteFile in a test writes`
}

func TestOnlyItselfBesideAScopedSource(t *testing.T) {
	var itself string
	itself = itself
	path := t.TempDir()
	path = itself

	_ = os.WriteFile(path, nil, 0o600) // want `os.WriteFile in a test writes`
}

func TestUnseenSourceInALoop(t *testing.T) {
	first := t.TempDir()
	second := first
	first = second
	second = os.Getenv("OUT")

	_ = os.WriteFile(first, nil, 0o600) // want `os.WriteFile in a test writes`
}
