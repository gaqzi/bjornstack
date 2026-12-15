package a

import "example.com/guards/conv-test-a-builders/good/order"

type SummaryBuilder struct{ s order.Summary }

func Summary() *SummaryBuilder { return &SummaryBuilder{s: order.Summary{ID: "order-1", Cents: 120}} }

func (b *SummaryBuilder) WithCents(cents int) *SummaryBuilder { b.s.Cents = cents; return b }

func (b *SummaryBuilder) Gift() *SummaryBuilder { b.s.Gift = true; return b }

func (b *SummaryBuilder) EdgeCases() map[string]*SummaryBuilder {
	return map[string]*SummaryBuilder{"Free": Summary().WithCents(0)}
}

func (b *SummaryBuilder) Build() order.Summary { return b.s }
