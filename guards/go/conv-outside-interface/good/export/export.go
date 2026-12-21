// Package export writes records to files.
package export

import (
	"os"
	"time"

	"github.com/gaqzi/bjornstack/guards/go/conv-outside-interface/good/clock"
)

// Record is one exported record.
type Record struct {
	ID string
	At time.Time
}

// FileSink writes records to a file.
type FileSink struct {
	f     *os.File
	clock nower
}

// NewFileSink returns the concrete type, so it can gain methods
// without breaking anyone.
func NewFileSink(f *os.File) *FileSink {
	return &FileSink{f: f, clock: clock.System{}}
}

// Write writes one record.
func (s *FileSink) Write(r Record) error {
	_, err := s.f.WriteString(r.ID + " " + s.clock.Now().Format(time.RFC3339) + "\n")
	return err
}

type nower interface {
	Now() time.Time
}
