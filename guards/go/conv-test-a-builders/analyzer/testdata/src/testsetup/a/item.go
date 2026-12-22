// want package:"builders\\(ItemBuilder->testsetup/a.Item\\)"

// Package a builds one type at a module's testsetup/a.
package a

type Item struct{}

type ItemBuilder struct{}

func (b *ItemBuilder) EdgeCases() map[string]*ItemBuilder { return nil }

func (b *ItemBuilder) Build() Item { return Item{} }
