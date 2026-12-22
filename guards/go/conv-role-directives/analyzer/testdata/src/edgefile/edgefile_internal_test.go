package edgefile

import (
	"net/http"
	"testing"
)

var _ = http.StatusOK

type stubReader struct{}

func (stubReader) Read(string) ([]byte, error) { return nil, nil }

func TestStore_reader(t *testing.T) { _, _ = Read(t.TempDir()) }
