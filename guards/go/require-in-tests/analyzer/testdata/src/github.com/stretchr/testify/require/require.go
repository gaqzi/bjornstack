// Package require is a stub of testify's require for the analyzer
// tests.
package require

import (
	"time"

	"github.com/stretchr/testify/assert"
)

type TestingT interface {
	Errorf(format string, args ...any)
	FailNow()
}

type Assertions struct{ t TestingT }

func New(t TestingT) *Assertions                                                                 { return &Assertions{t} }
func (a *Assertions) Equal(expected, actual any, _ ...any)                                       {}
func Equal(t TestingT, expected, actual any, _ ...any)                                           {}
func NoError(t TestingT, err error, _ ...any)                                                    {}
func Eventually(t TestingT, cond func() bool, w, tick time.Duration, _ ...any)                   {}
func EventuallyWithT(t TestingT, cond func(c *assert.CollectT), w, tick time.Duration, _ ...any) {}
