// Package sink exports records.
package sink

import (
	"context"
	"io"
	"strings"
)

// Record is one exported record.
type Record struct{ ID string }

// Sink receives exported records. Exporters in other modules implement
// it.
//
//bs:implemented-outside
type Sink interface { // want Sink:"implemented-outside"
	Write(ctx context.Context, r Record) error
}

// Store is exported and implemented right here.
type Store interface { // want `exported interface Store is implemented by memStore in its own package`
	Get(id string) (Record, error)
}

// Picker is a run-time choice between implementations.
//
//bs:implemented-outside
type Picker interface { // want Picker:"implemented-outside"
	Pick() string
}

// Namer is exported, and nothing here implements it.
type Namer interface {
	Name() string
}

type memStore struct{}

func (memStore) Get(string) (Record, error) { return Record{}, nil }

func (memStore) Pick() string { return "mem" }

// NewStore returns the interface instead of the concrete type.
func NewStore() Store { return memStore{} } // want `NewStore returns interface Store, which is not marked //bs:implemented-outside`

// NewPicker returns a marked interface.
func NewPicker() Picker { return memStore{} }

// Open returns another module's interface, which cannot carry the marker.
func Open() io.Reader { return strings.NewReader("") }

// Check returns an error.
func Check() error { return nil }

func newNamer() Namer { return nil }

type saver interface {
	Save(r Record) error
	Delete(id string) error // want `method Delete of consumer interface saver is never called through it in this package`
}

type closer interface {
	io.Closer
	Flush() error
}

// Export saves through the consumer interface.
func Export(s saver, c closer, r Record) error {
	if err := c.Flush(); err != nil {
		return err
	}
	_ = c.Close
	return s.Save(r)
}

//bs:implemented-outside // want `on Config, which is not an interface`
type Config struct{}

//bs:implemented-outside // want `is not in a type doc comment`

type Detached interface{ M() }

type (
	//bs:implemented-outside
	Grouped interface{ G() } // want Grouped:"implemented-outside"
)
