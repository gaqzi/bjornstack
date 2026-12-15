// Package export writes records to files.
package export

import (
	"os"
	"time"
)

// Record is one exported record.
type Record struct {
	ID string
	At time.Time
}

// FileSink writes records to a file.
type FileSink struct {
	f     *os.File
	clock clock
}

// NewFileSink returns the concrete type, so it can gain methods
// without breaking anyone.
func NewFileSink(f *os.File) *FileSink {
	return &FileSink{f: f, clock: systemClock{}}
}

// Write writes one record.
func (s *FileSink) Write(r Record) error {
	_, err := s.f.WriteString(r.ID + " " + s.clock.Now().Format(time.RFC3339) + "\n")
	return err
}

type clock interface {
	Now() time.Time
}

type systemClock struct{}

func (systemClock) Now() time.Time { return time.Now() }
