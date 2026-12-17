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

// Sink receives records.
//
// Rule: languages/go.md iface-consumer; catalog row c-iface-consumer.
// An exported interface its own package implements, with no
// //bs:implemented-outside marker: the implementer should return the
// concrete type.
type Sink interface {
	Write(r Record) error
}

type fileSink struct {
	f     *os.File
	clock clock
}

func (s fileSink) Write(r Record) error {
	_, err := s.f.WriteString(r.ID + " " + s.clock.Now().Format(time.RFC3339) + "\n")
	return err
}

// NewFileSink returns the interface (same rule and row): callers cannot
// reach methods the concrete type adds later.
func NewFileSink(f *os.File) Sink {
	return fileSink{f: f, clock: systemClock{}}
}

// clock is a consumer interface with a method this package never calls
// through it (same rule and row): its doubles grow for nothing.
type clock interface {
	Now() time.Time
	Sleep(d time.Duration)
}

type systemClock struct{}

func (systemClock) Now() time.Time        { return time.Now() }
func (systemClock) Sleep(d time.Duration) { time.Sleep(d) }
