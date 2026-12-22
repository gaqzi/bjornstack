package a

type Reviews struct{ stars int } // want `^b-builders-a: a builder type's name ends in Builder; rename Reviews \(go\.md builders-a\)$`

func (r *Reviews) Build() int { return r.stars }

// Quote only promotes Build.
type Quote struct{ base } // want `^b-builders-a: a builder type's name ends in Builder; rename Quote \(go\.md builders-a\)$`

type Stack[T any] struct{ items []T } // want `^b-builders-a: a builder type's name ends in Builder; rename Stack \(go\.md builders-a\)$`

func (s *Stack[T]) Build() []T { return s.items }

type BuilderSet struct{} // want `^b-builders-a: a builder type's name ends in Builder; rename BuilderSet \(go\.md builders-a\)$`

func (s BuilderSet) Build() int { return 0 }

// Assembly is an interface: it declares no methods of its own to check.
type Assembly interface{ Build() int }

// Critiques is an alias: it declares no type.
type Critiques = ReviewBuilder
