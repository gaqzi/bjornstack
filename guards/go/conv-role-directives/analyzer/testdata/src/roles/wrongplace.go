// Package roles has directives in the wrong place, the first a const's on
// the package.
//
//bs:flag expires=2027-03-01 // want `^//bs:flag goes on a const: put it in that doc comment, with no blank line before the declaration \(roles\)$`
package roles

//bs:flag expires=2027-03-01 // want `^//bs:flag goes on a const: put it in that doc comment, with no blank line before the declaration \(roles\)$`
var OnVar Flag = "on-var"

//bs:flag expires=2027-03-01 // want `^//bs:flag goes on a const: put it in that doc comment, with no blank line before the declaration \(roles\)$`
const (
	BlockFirst  Flag = "block-first"
	BlockSecond Flag = "block-second"
)

//bs:projector // want `^//bs:projector goes on a package: put it in that doc comment, with no blank line before the declaration \(roles\)$`
type ProjectorType struct{}

//bs:recover // want `^//bs:recover goes on a function or method: put it in that doc comment, with no blank line before the declaration \(roles\)$`
type RecoverType struct{}

//bs:implemented-outside // want `^//bs:implemented-outside goes on a type: put it in that doc comment, with no blank line before the declaration \(roles\)$`
func OutsideFunc() {}

//bs:coordinator // want `^//bs:coordinator goes on a type: put it in that doc comment, with no blank line before the declaration \(roles\)$`
func CoordinatorFunc() {}

//bs:domain // want `^//bs:domain goes on a package: put it in that doc comment, with no blank line before the declaration \(roles\)$`
type DomainType struct{}
