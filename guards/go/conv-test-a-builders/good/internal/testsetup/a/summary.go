package a

import "github.com/gaqzi/bjornstack/guards/go/conv-test-a-builders/good/order"

// SummaryBuilder builds an order.Summary.
type SummaryBuilder struct{ s order.Summary }

// Summary starts from a summary of 1.20.
func Summary() *SummaryBuilder { return &SummaryBuilder{s: order.Summary{ID: "order-1", Cents: 120}} }

func (b *SummaryBuilder) WithCents(cents int) *SummaryBuilder { b.s.Cents = cents; return b }

func (b *SummaryBuilder) Gift() *SummaryBuilder { b.s.Gift = true; return b }

func (b *SummaryBuilder) EdgeCases() map[string]*SummaryBuilder {
	return map[string]*SummaryBuilder{"Free": Summary().WithCents(0)}
}

func (b *SummaryBuilder) Build() order.Summary { return b.s }
