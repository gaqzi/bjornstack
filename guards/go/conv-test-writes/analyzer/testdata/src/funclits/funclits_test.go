package funclits

import (
	"os"
	"path/filepath"
	"testing"
)

func run(f func(string)) { f("testdata") }

func TestVariableOnlyCalled(t *testing.T) {
	write := func(path string) {
		_ = os.WriteFile(path, nil, 0o600)
		_ = os.MkdirAll(filepath.Dir(path), 0o700)
	}

	write(filepath.Join(t.TempDir(), "a"))
	write(filepath.Join(t.ArtifactDir(), "b"))
}

func TestDeclaredVariableOnlyCalled(t *testing.T) {
	var write = func(path string) {
		_ = os.WriteFile(path, nil, 0o600)
	}

	write(filepath.Join(t.TempDir(), "a"))
}

func TestVariableOneUnscopedCall(t *testing.T) {
	write := func(path string) {
		_ = os.WriteFile(path, nil, 0o600) // want `os.WriteFile in a test writes`
	}

	write(filepath.Join(t.TempDir(), "a"))
	write("testdata/out")
}

func TestVariableNeverCalled(t *testing.T) {
	write := func(path string) {
		_ = os.WriteFile(path, nil, 0o600) // want `os.WriteFile in a test writes`
	}
	_ = write
}

func TestVariablePassedOn(t *testing.T) {
	write := func(path string) {
		_ = os.WriteFile(path, nil, 0o600) // want `os.WriteFile in a test writes`
	}

	write(filepath.Join(t.TempDir(), "a"))
	run(write)
}

func TestCopiedVariablePassedOn(t *testing.T) {
	write := func(path string) {
		_ = os.WriteFile(path, nil, 0o600) // want `os.WriteFile in a test writes`
	}
	copied := write

	write(filepath.Join(t.TempDir(), "a"))
	run(copied)
}

func TestLiteralPassedOn(t *testing.T) {
	run(func(path string) {
		_ = os.WriteFile(path, nil, 0o600) // want `os.WriteFile in a test writes`
	})
}

func returnedVariable(t *testing.T) func(string) {
	write := func(path string) {
		_ = os.WriteFile(path, nil, 0o600) // want `os.WriteFile in a test writes`
	}
	write(filepath.Join(t.TempDir(), "a"))
	return write
}

func returnedLiteral() func(string) {
	return func(path string) {
		_ = os.WriteFile(path, nil, 0o600) // want `os.WriteFile in a test writes`
	}
}

func TestReturned(t *testing.T) {
	returnedVariable(t)("testdata")
	returnedLiteral()("testdata")
}

func TestTableFieldOnlyCalled(t *testing.T) {
	tests := []struct {
		name string
		put  func(path string)
	}{
		{name: "file", put: func(path string) {
			_ = os.WriteFile(path, nil, 0o600)
		}},
		{name: "dir", put: func(path string) {
			_ = os.MkdirAll(path, 0o700)
		}},
	}

	for _, tc := range tests {
		tc.put(filepath.Join(t.TempDir(), "a"))
	}
}

func TestTableFieldOneUnscopedCall(t *testing.T) {
	tests := []struct {
		put func(path string)
	}{
		{put: func(path string) {
			_ = os.WriteFile(path, nil, 0o600) // want `os.WriteFile in a test writes`
		}},
	}

	for _, tc := range tests {
		tc.put(filepath.Join(t.TempDir(), "a"))
		tc.put("testdata/out")
	}
}

func TestTableFieldPassedOn(t *testing.T) {
	tests := []struct {
		put func(path string)
	}{
		{put: func(path string) {
			_ = os.WriteFile(path, nil, 0o600) // want `os.WriteFile in a test writes`
		}},
	}

	for _, tc := range tests {
		tc.put(filepath.Join(t.TempDir(), "a"))
		run(tc.put)
	}
}

type hooks struct{ put func(path string) }

func returnedField(t *testing.T) func(string) {
	h := hooks{put: func(path string) {
		_ = os.WriteFile(path, nil, 0o600) // want `os.WriteFile in a test writes`
	}}
	h.put(filepath.Join(t.TempDir(), "a"))
	return h.put
}

func TestTableFieldReturned(t *testing.T) {
	returnedField(t)("testdata")
}

func writeFile(t *testing.T, path string) {
	t.Helper()
	_ = os.WriteFile(path, nil, 0o600)
}

func TestRangedMapOnlyCalled(t *testing.T) {
	for name, setup := range map[string]func(t *testing.T, sessions, cwd string){
		"sessions": func(t *testing.T, sessions, cwd string) {
			writeFile(t, filepath.Join(sessions, "1.json"))
		},
		"cwd": func(t *testing.T, sessions, cwd string) {
			writeFile(t, filepath.Join(cwd, "1.json"))
		},
	} {
		t.Run(name, func(t *testing.T) {
			sessions, cwd := t.TempDir(), t.TempDir()
			setup(t, sessions, cwd)
		})
	}
}

func TestRangedSliceOnlyCalled(t *testing.T) {
	for _, setup := range []func(path string){
		func(path string) {
			_ = os.WriteFile(path, nil, 0o600)
		},
		func(path string) {
			_ = os.MkdirAll(path, 0o700)
		},
	} {
		setup(filepath.Join(t.TempDir(), "a"))
		setup(filepath.Join(t.ArtifactDir(), "b"))
	}
}

func TestRangedOneUnscopedCall(t *testing.T) {
	for _, setup := range map[string]func(path string){
		"file": func(path string) {
			_ = os.WriteFile(path, nil, 0o600) // want `os.WriteFile in a test writes`
		},
	} {
		setup(filepath.Join(t.TempDir(), "a"))
		setup("testdata")
	}
}

func TestRangedPassedOn(t *testing.T) {
	for _, setup := range []func(path string){
		func(path string) {
			_ = os.WriteFile(path, nil, 0o600) // want `os.WriteFile in a test writes`
		},
	} {
		setup(filepath.Join(t.TempDir(), "a"))
		run(setup)
	}
}

func returnedRangeValue(t *testing.T) func(string) {
	for _, setup := range map[string]func(path string){
		"file": func(path string) {
			_ = os.WriteFile(path, nil, 0o600) // want `os.WriteFile in a test writes`
		},
	} {
		setup(filepath.Join(t.TempDir(), "a"))
		return setup
	}
	return nil
}

func TestRangedReturned(t *testing.T) {
	returnedRangeValue(t)("testdata")
}

func TestRangedNeverCalled(t *testing.T) {
	for _, setup := range []func(path string){
		func(path string) {
			_ = os.WriteFile(path, nil, 0o600) // want `os.WriteFile in a test writes`
		},
	} {
		t.Log(setup != nil)
	}
}

func TestVariableDeclaredOutsideTheTests(t *testing.T) {
	hook = func(path string) {
		_ = os.WriteFile(path, nil, 0o600) // want `os.WriteFile in a test writes`
	}

	hook(filepath.Join(t.TempDir(), "a"))
	callHook()
}

func namedResult(t *testing.T) (write func(string)) {
	write = func(path string) {
		_ = os.WriteFile(path, nil, 0o600) // want `os.WriteFile in a test writes`
	}
	write(filepath.Join(t.TempDir(), "a"))
	return
}

func TestNamedResult(t *testing.T) {
	namedResult(t)("testdata")
}

type optionalHooks struct{ put func(path string) }

func TestTableFieldComparedWithNil(t *testing.T) {
	o := optionalHooks{put: func(path string) {
		_ = os.WriteFile(path, nil, 0o600)
	}}

	if o.put != nil {
		o.put(filepath.Join(t.TempDir(), "a"))
	}
}

func TestTableFieldComparedWithNilOnTheLeft(t *testing.T) {
	tests := []struct {
		write func(path string)
	}{
		{write: func(path string) {
			_ = os.WriteFile(path, nil, 0o600)
		}},
	}

	for _, tt := range tests {
		if nil != tt.write {
			tt.write(filepath.Join(t.TempDir(), "a"))
		}
	}
}
