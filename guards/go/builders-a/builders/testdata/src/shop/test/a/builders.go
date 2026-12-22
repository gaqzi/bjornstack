package a

type ReviewBuilder struct{ stars int }

// WithStars sets the stars. // want `builder method WithStars has a doc comment; builder methods carry none \(go\.md builders-a\)`
func (b *ReviewBuilder) WithStars(n int) *ReviewBuilder { b.stars = n; return b }

// Build returns the stars. // want "builder method Build has a doc comment"
func (b *ReviewBuilder) Build() int { return b.stars }

type OrderBuilder struct{ total int }

// WithTotal sets the total. // want "builder method WithTotal has a doc comment"
func (b OrderBuilder) WithTotal(n int) OrderBuilder { b.total = n; return b }

// Build returns the total. // want "builder method Build has a doc comment"
func (b OrderBuilder) Build() int { return b.total }

type AuthorBuilder struct{ name string }

// WithName sets the name. // want "builder method WithName has a doc comment"
func (b *AuthorBuilder) WithName(n string) *AuthorBuilder { b.name = n; return b }

// Build returns the name. // want "builder method Build has a doc comment"
func (b *AuthorBuilder) Build(suffix string) string { return b.name + suffix } // want "Build takes parameters"

type TagBuilder struct{ tag string }

// WithTag sets the tag. // want "builder method WithTag has a doc comment"
func (b *TagBuilder) WithTag(s string) *TagBuilder { b.tag = s; return b }

// Build returns the tag. // want "builder method Build has a doc comment"
func (b *TagBuilder) Build() (string, error) { return b.tag, nil } // want "Build returns one value"

type base struct{ id int } // want `^b-builders-a: a builder type's name ends in Builder; rename base \(go\.md builders-a\)$`

func (b *base) Build() int { return b.id }

type EmbeddingBuilder struct{ base }

// WithID sets the id. // want "builder method WithID has a doc comment"
func (b *EmbeddingBuilder) WithID(n int) *EmbeddingBuilder { b.id = n; return b }

type SplitBuilder struct{ n int }

// WithN sets n. // want "builder method WithN has a doc comment"
func (b *SplitBuilder) WithN(n int) *SplitBuilder { b.n = n; return b }

type ListBuilder[T any] struct{ items []T }

// With appends an item. // want "builder method With has a doc comment"
func (b *ListBuilder[T]) With(item T) *ListBuilder[T] { b.items = append(b.items, item); return b }

func (b *ListBuilder[T]) Build() []T { return b.items }
