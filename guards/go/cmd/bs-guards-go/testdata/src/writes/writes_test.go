package writes

import (
	"os"
	"testing"
)

func TestGolden(t *testing.T) {
	_ = os.WriteFile("testdata/out.golden", nil, 0o600) //nolint:testwrites // -update rewrites the golden file
}

func TestScoped(t *testing.T) {
	_ = os.WriteFile(t.TempDir()+"/out", nil, 0o600) //nolint:testwrites // want `//nolint:testwrites silences nothing`
}
