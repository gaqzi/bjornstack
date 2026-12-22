// Package a is not testsetup/a, so its Build methods are not builders.
package a

type Item struct{}

type ItemBuilder struct{}

func (b *ItemBuilder) Build() Item { return Item{} }
