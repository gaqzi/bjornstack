// Package user uses sink from the same module.
package user

import "github.com/gaqzi/bjornstack/guards/go/conv-outside-interface/analyzer/testdata/mod/sink"

// Wrap returns another package's unmarked interface.
func Wrap() sink.Store { return sink.NewStore() } // want `Wrap returns interface sink.Store, which is not marked`

// Pick returns another package's marked interface; the mark arrives as
// a fact.
func Pick() sink.Picker { return sink.NewPicker() }

// Retries returns another package's sealed interface.
func Retries() sink.Option { return sink.WithRetries(1) }
