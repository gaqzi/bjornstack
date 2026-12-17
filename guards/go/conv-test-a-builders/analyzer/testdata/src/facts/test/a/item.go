// want package:"builders\\(ItemBuilder->shop.Line\\)"

// Package a builds one type.
package a

import "shop"

type ItemBuilder struct{ l shop.Line }

func Item() *ItemBuilder { return &ItemBuilder{} }

func (b *ItemBuilder) EdgeCases() map[string]*ItemBuilder { return nil }

func (b *ItemBuilder) Build() shop.Line { return b.l }
