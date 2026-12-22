package edgefile_test

import (
	"net/http"
	"testing"

	"edgefile"
)

var _ = http.StatusOK

type memoryReader struct{}

func (memoryReader) Read(string) ([]byte, error) { return nil, nil }

func TestRead(t *testing.T) { _, _ = edgefile.Read(t.TempDir()) }
