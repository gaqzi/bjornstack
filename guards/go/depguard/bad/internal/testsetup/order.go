// Breaks builders-a: a test helper outside a/ imports a production package (depguard rule testsetup-no-production-import).
// Source go.md builders-a.

// Package testsetup builds the inputs black-box tests send to the
// system.
package testsetup

import "github.com/gaqzi/bjornstack/guards/go/depguard/bad"

// Order is an order of one tea.
func Order() bad.Order { return bad.Order{ID: "o-1", Items: []string{"tea"}} }
