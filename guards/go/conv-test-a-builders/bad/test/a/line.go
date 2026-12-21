package a

import "github.com/gaqzi/bjornstack/guards/go/conv-test-a-builders/bad/order"

// Rule: languages/go.md builders-states, strategies/test-data-builders.md
// declare-edge-cases; catalog row c-builders-states. LineBuilder
// declares no EdgeCases().
type LineBuilder struct{ l order.Line }

func Line() *LineBuilder { return &LineBuilder{l: order.Line{SKU: "apple", Qty: 1, Cents: 120}} }

func (b *LineBuilder) Build() order.Line { return b.l }
