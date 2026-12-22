// Package a is not testsetup/a: its doubles are exported from production code.
package a

type FakeLedger struct{} // want `^FakeLedger is a test double exported from production code`
